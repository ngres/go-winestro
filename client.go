package winestro

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultEndpoint is the WINESTRO XML API endpoint this package is written against.
const DefaultEndpoint = "https://weinstore.net/xml/v25.0/wbo-API.php"

// ErrNotFound is returned when the API answers with 204 No Content,
// which it does when a lookup (order, stock, …) has no match.
var ErrNotFound = errors.New("winestro: not found")

// APIError is an error reported by the API, usually as a <fehler> document.
type APIError struct {
	StatusCode int    // HTTP status code
	Code       int    // WINESTRO error ID, 0 if none was given
	Message    string // error text as returned by the API
}

func (e *APIError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("winestro: error %d (HTTP %d): %s", e.Code, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("winestro: HTTP %d: %s", e.StatusCode, e.Message)
}

type Config struct {
	UID    int    `mapstructure:"uid" structs:"uid" json:"uid" jsonschema:"title=User ID,description=Identifies the Winestro tenant.,example=1000" env:"WBO_UID"`
	User   string `mapstructure:"api_user" structs:"api_user" json:"user" jsonschema:"title=API user,description=The API user name.,example=apiuser-1000" env:"WBO_API_USER"`
	Code   string `mapstructure:"api_code" structs:"api_code" json:"code" jsonschema:"title=API code,description=The API user secret." env:"WBO_API_CODE"`
	ShopID int    `mapstructure:"shop_id" structs:"shop_id" json:"shop_id" jsonschema:"title=Shop ID,description=Identifies the shop.,example=1" env:"WBO_SHOP_ID"`
	// Endpoint overrides DefaultEndpoint when set.
	Endpoint string `mapstructure:"endpoint" structs:"endpoint" json:"endpoint,omitempty" jsonschema:"title=Endpoint,description=Overrides the API endpoint URL." env:"WBO_ENDPOINT"`
	// MinInterval is the least time between the starts of two requests. All
	// calls of one client share it. 0 means no limit.
	MinInterval time.Duration `mapstructure:"min_interval" structs:"min_interval" json:"-"`
	// HTTPClient replaces the default client with its timeout of 10 seconds.
	// AllowActions returns a transport for it that blocks all other actions.
	HTTPClient *http.Client `mapstructure:"-" structs:"-" json:"-"`
}

// Client is safe for concurrent use.
type Client struct {
	httpClient *http.Client
	config     Config

	mu   sync.Mutex
	next time.Time // earliest start of the next request
}

func NewClientFromConfig(config *Config) *Client {
	c := &Client{httpClient: config.HTTPClient, config: *config}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return c
}

func NewClient(uid int, user string, code string, shopID int) *Client {
	return NewClientFromConfig(&Config{
		UID:    uid,
		User:   user,
		Code:   code,
		ShopID: shopID,
	})
}

func NewClientFromEnv() *Client {
	uid, err := strconv.Atoi(os.Getenv("WBO_UID"))
	if err != nil {
		return nil
	}
	shopID, err := strconv.Atoi(os.Getenv("WBO_SHOP_ID"))
	if err != nil {
		return nil
	}
	c := NewClient(uid, os.Getenv("WBO_API_USER"), os.Getenv("WBO_API_CODE"), shopID)
	c.config.Endpoint = os.Getenv("WBO_ENDPOINT")
	return c
}

func (c *Client) endpoint() string {
	if c.config.Endpoint != "" {
		return c.config.Endpoint
	}
	return DefaultEndpoint
}

// wait keeps MinInterval between requests.
func (c *Client) wait(ctx context.Context) error {
	if c.config.MinInterval <= 0 {
		return ctx.Err()
	}
	c.mu.Lock()
	now := time.Now()
	start := c.next
	if start.Before(now) {
		start = now
	}
	c.next = start.Add(c.config.MinInterval)
	c.mu.Unlock()

	t := time.NewTimer(start.Sub(now))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return ctx.Err()
	}
}

// call sends an action as a form-encoded POST request and returns the raw body.
// It maps 204 to ErrNotFound and API error documents to *APIError.
func (c *Client) call(ctx context.Context, action string, p *params) ([]byte, error) {
	if p == nil {
		p = newParams()
	}
	if p.err != nil {
		return nil, p.err
	}
	form := url.Values{}
	form.Set("UID", strconv.Itoa(c.config.UID))
	form.Set("apiUSER", c.config.User)
	form.Set("apiCODE", c.config.Code)
	form.Set("apiShopID", strconv.Itoa(c.config.ShopID))
	form.Set("apiACTION", action)
	form.Set("output", "xml")
	// Without this the API runs utf8_encode over already UTF-8 text,
	// which garbles umlauts in error messages.
	form.Set("encoding", "none")
	for key, value := range p.m {
		form.Set(key, value)
	}

	if err := c.wait(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNoContent {
		return nil, ErrNotFound
	}
	if err := checkError(resp.StatusCode, body); err != nil {
		return nil, err
	}
	return body, nil
}

// do calls an action and decodes the XML response into v.
func (c *Client) do(ctx context.Context, action string, p *params, v any) error {
	body, err := c.call(ctx, action, p)
	if err != nil {
		return err
	}
	return decode(bytes.NewReader(body), v)
}

func decode(r io.Reader, v any) error {
	return xml.NewDecoder(r).Decode(v)
}

// checkError detects error documents (<fehler>, <error>), PHP errors and
// HTTP error codes in a response.
func checkError(status int, body []byte) error {
	trimmed := bytes.TrimSpace(body)
	if bytes.Contains(trimmed[:min(len(trimmed), 64)], []byte("<b>Fatal error</b>")) {
		// Its text can contain the arguments of the call, so it is not passed on.
		return &APIError{StatusCode: status, Message: "PHP error in the answer"}
	}

	if root, ok := rootElement(trimmed); ok {
		switch root {
		case "fehler":
			var e struct {
				ID   int    `xml:"id"`
				Text string `xml:"text"`
			}
			if err := xml.Unmarshal(trimmed, &e); err == nil {
				return &APIError{StatusCode: status, Code: e.ID, Message: strings.TrimSpace(e.Text)}
			}
		case "error":
			var e struct {
				Text string `xml:",chardata"`
			}
			if err := xml.Unmarshal(trimmed, &e); err == nil {
				return &APIError{StatusCode: status, Message: strings.TrimSpace(e.Text)}
			}
		}
	}

	if status >= http.StatusBadRequest {
		// The body is not passed on: it could hold customer data.
		return &APIError{StatusCode: status, Message: http.StatusText(status)}
	}
	return nil
}

// rootElement returns the local name of the first element of an XML document.
func rootElement(body []byte) (string, bool) {
	d := xml.NewDecoder(bytes.NewReader(body))
	for {
		tok, err := d.Token()
		if err != nil {
			return "", false
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local, true
		}
	}
}

// doStatus calls an action that answers with a <status> element and checks its value.
func (c *Client) doStatus(ctx context.Context, action string, p *params, want string) error {
	var resp struct {
		Status string `xml:"status"`
	}
	if err := c.do(ctx, action, p, &resp); err != nil {
		return err
	}
	if resp.Status != want {
		return fmt.Errorf("winestro: %s returned status %q", action, resp.Status)
	}
	return nil
}
