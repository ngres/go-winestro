package winestro

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// ErrActionBlocked is returned for an action that AllowActions does not let through.
var ErrActionBlocked = errors.New("winestro: action is not allowed")

const maxRequestBody = 1 << 20

// AllowActions returns a transport that sends only requests with one of the
// given values of apiACTION. Everything else fails before it leaves the
// program. Use it as the transport of Config.HTTPClient to make a client
// read-only, whatever the code calls:
//
//	&http.Client{Transport: winestro.AllowActions(nil, "getArtikel", "getAdrGrp")}
//
// A nil next means http.DefaultTransport.
func AllowActions(next http.RoundTripper, actions ...string) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	return &allowTransport{next: next, actions: slices.Clone(actions)}
}

type allowTransport struct {
	next    http.RoundTripper
	actions []string
}

func (t *allowTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
		_ = r.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	if err := t.check(r, body); err != nil {
		return nil, err
	}
	// Send exactly what was checked.
	r = r.Clone(r.Context())
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	r.GetBody = nil
	return t.next.RoundTrip(r)
}

func (t *allowTransport) check(r *http.Request, body []byte) error {
	// PHP also reads parameters from the URL and understands other body
	// formats and spellings such as apiACTION[], so only one form passes.
	if r.Method != http.MethodPost || r.URL.RawQuery != "" || len(body) > maxRequestBody ||
		r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
		return fmt.Errorf("%w: unexpected form of request", ErrActionBlocked)
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		return fmt.Errorf("%w: unreadable parameters", ErrActionBlocked)
	}
	for key := range form {
		if key != "apiACTION" && strings.Contains(strings.ToLower(key), "apiaction") {
			return fmt.Errorf("%w: ambiguous parameters", ErrActionBlocked)
		}
	}
	action := form["apiACTION"]
	if len(action) != 1 || !slices.Contains(t.actions, action[0]) {
		return fmt.Errorf("%w: %.40q", ErrActionBlocked, form.Get("apiACTION"))
	}
	return nil
}
