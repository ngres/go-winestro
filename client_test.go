package winestro_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nico0302/go-winestro/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecimal(t *testing.T) {
	for in, want := range map[string]string{"7.90": "7.90", " 8,1 ": "8.1", "-5": "-5", "0": "0", "10.533333333333": "10.533333333333"} {
		d, err := winestro.ParseDecimal(in)
		assert.NoError(t, err, in)
		assert.Equal(t, winestro.Decimal(want), d)
	}
	for _, in := range []string{"", "<1", "1.234,50", "1e5", "NaN", "geheim", ".5", "5."} {
		_, err := winestro.ParseDecimal(in)
		if assert.Error(t, err, in) && len(in) > 2 {
			assert.NotContains(t, err.Error(), in)
		}
	}
	var v struct{ A, B winestro.Decimal }
	require.NoError(t, json.Unmarshal([]byte(`{"A":"1.50","B":null}`), &v))
	j, err := json.Marshal(v)
	require.NoError(t, err)
	assert.Equal(t, `{"A":"1.50","B":null}`, string(j))
	assert.Error(t, json.Unmarshal([]byte(`{"A":"x"}`), &v))
}

func TestMoneyIsNeverRounded(t *testing.T) {
	c, form := fakeAPI(t, 200, `<wein><status>ok</status></wein>`)
	_, err := c.CreateProduct(ctx, winestro.NewProduct{SKU: "1", Price: "9.905"})
	assert.ErrorContains(t, err, "bruttopreis")
	assert.Empty(t, *form)
	_, err = c.CreateProduct(ctx, winestro.NewProduct{SKU: "1", Price: "9.900"})
	require.NoError(t, err)
	assert.Equal(t, "9.90", form.Get("bruttopreis"))
}

// An answer that is not understood could hold customer data.
func TestErrorsDoNotContainTheBody(t *testing.T) {
	for _, body := range []string{"Erika Geheim", "<b>Fatal error</b>: Erika Geheim", "<items><item><adr_nachname>Geheim</adr_plz>"} {
		c, _ := fakeAPI(t, 500, body)
		_, err := c.ListCustomers(ctx, winestro.ListCustomersOptions{})
		if assert.Error(t, err) {
			assert.NotContains(t, err.Error(), "Geheim")
		}
	}
}

func TestContextStopsTheCall(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	c := winestro.NewClientFromConfig(&winestro.Config{Endpoint: srv.URL, MinInterval: time.Hour})
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	_, err := c.ListCustomerGroups(short)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	// This one would have to wait an hour for its turn.
	_, err = c.ListCustomerGroups(short)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestMinInterval(t *testing.T) {
	var starts []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		starts = append(starts, time.Now())
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	c := winestro.NewClientFromConfig(&winestro.Config{Endpoint: srv.URL, MinInterval: 50 * time.Millisecond})
	begin := time.Now()
	for range 4 {
		_, err := c.ListRooms(ctx)
		require.NoError(t, err)
	}
	require.Len(t, starts, 4)
	assert.GreaterOrEqual(t, starts[3].Sub(begin), 150*time.Millisecond)
}

func TestAllowActions(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, "getAdrGrp", r.FormValue("apiACTION"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	hc := &http.Client{Transport: winestro.AllowActions(nil, "getAdrGrp")}
	c := winestro.NewClientFromConfig(&winestro.Config{Endpoint: srv.URL, HTTPClient: hc})
	_, err := c.ListCustomerGroups(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, calls)

	_, err = c.CreateOrder(ctx, winestro.NewOrder{Items: []winestro.NewOrderItem{{SKU: "1", Quantity: 1}}})
	assert.ErrorIs(t, err, winestro.ErrActionBlocked)
	assert.ErrorIs(t, c.UpdateOrderStatus(ctx, 1, winestro.OrderNew), winestro.ErrActionBlocked)
	assert.ErrorIs(t, c.SendDoubleOptIn(ctx, winestro.DoubleOptInRequest{Email: "a@example.com"}), winestro.ErrActionBlocked)

	// Forms that PHP could read as another action.
	for _, r := range []struct{ query, contentType, body string }{
		{"?apiACTION=newOrder", "application/x-www-form-urlencoded", "apiACTION=getAdrGrp"},
		{"", "application/x-www-form-urlencoded", "apiACTION=getAdrGrp&apiACTION=newOrder"},
		{"", "application/x-www-form-urlencoded", "apiACTION=getAdrGrp&+apiACTION=newOrder"},
		{"", "application/x-www-form-urlencoded", "apiACTION=getAdrGrp&apiACTION%00=newOrder"},
		{"", "multipart/form-data; boundary=x", "apiACTION=getAdrGrp"},
		{"", "application/x-www-form-urlencoded", ""},
	} {
		_, err := hc.Post(srv.URL+r.query, r.contentType, strings.NewReader(r.body))
		assert.ErrorIs(t, err, winestro.ErrActionBlocked, r)
	}
	_, err = hc.Get(srv.URL + "?" + url.Values{"apiACTION": {"getAdrGrp"}}.Encode())
	assert.ErrorIs(t, err, winestro.ErrActionBlocked)
	assert.Equal(t, 1, calls)
}
