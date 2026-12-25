package winestro

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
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
}

type Client struct {
	httpClient *http.Client
	config     *Config
}

func NewClientFromConfig(config *Config) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		config: config,
	}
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

// call sends an action as a form-encoded POST request and returns the raw body.
// It maps 204 to ErrNotFound and API error documents to *APIError.
func (c *Client) call(action string, params map[string]string) ([]byte, error) {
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
	for key, value := range params {
		form.Set(key, value)
	}

	req, err := http.NewRequest(http.MethodPost, c.endpoint(), strings.NewReader(form.Encode()))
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
func (c *Client) do(action string, params map[string]string, v interface{}) error {
	body, err := c.call(action, params)
	if err != nil {
		return err
	}
	return decode(bytes.NewReader(body), v)
}

func decode(r io.Reader, v interface{}) error {
	return xml.NewDecoder(r).Decode(v)
}

// checkError detects error documents (<fehler>, <error>), PHP errors and
// HTTP error codes in a response.
func checkError(status int, body []byte) error {
	trimmed := bytes.TrimSpace(body)
	if bytes.Contains(trimmed[:min(len(trimmed), 64)], []byte("<b>Fatal error</b>")) {
		return &APIError{StatusCode: status, Message: string(stripTags(trimmed))}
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
		msg := string(trimmed)
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return &APIError{StatusCode: status, Message: msg}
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

func stripTags(b []byte) []byte {
	var out []byte
	in := false
	for _, c := range b {
		switch {
		case c == '<':
			in = true
		case c == '>':
			in = false
		case !in:
			out = append(out, c)
		}
	}
	return bytes.Join(bytes.Fields(out), []byte(" "))
}

// doStatus calls an action that answers with a <status> element and checks its value.
func (c *Client) doStatus(action string, params map[string]string, want string) error {
	var resp struct {
		Status string `xml:"status"`
	}
	if err := c.do(action, params, &resp); err != nil {
		return err
	}
	if resp.Status != want {
		return fmt.Errorf("winestro: %s returned status %q", action, resp.Status)
	}
	return nil
}
