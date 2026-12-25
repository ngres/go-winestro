package winestro

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// list decodes every child element of a container (<items><item>…,
// <gutscheine><gutschein>…) into T, whatever the child's name is.
// The record counter <anzahl> that some actions send is skipped.
type list[T any] []T

func (l *list[T]) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for {
		tok, err := d.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "anzahl" {
				if err := d.Skip(); err != nil {
					return err
				}
				continue
			}
			var v T
			if err := d.DecodeElement(&v, &t); err != nil {
				return err
			}
			*l = append(*l, v)
		case xml.EndElement:
			return nil
		}
	}
}

// fetchList calls an action whose response is a list container.
// A 204 response yields an empty list.
func fetchList[T any](ctx context.Context, c *Client, action string, p *params) ([]T, error) {
	var l list[T]
	err := c.do(ctx, action, p, &l)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return l, err
}

// fields collects the text of all leaf children of an element by name.
// Nested elements are handed to the nested callback, if given, or skipped.
func fields(d *xml.Decoder, nested func(*xml.Decoder, xml.StartElement) (bool, error)) (map[string]string, error) {
	m := map[string]string{}
	for {
		tok, err := d.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if nested != nil {
				handled, err := nested(d, t)
				if err != nil {
					return nil, err
				}
				if handled {
					continue
				}
			}
			var s struct {
				Text string `xml:",chardata"`
			}
			if err := d.DecodeElement(&s, &t); err != nil {
				return nil, err
			}
			m[t.Name.Local] = strings.TrimSpace(s.Text)
		case xml.EndElement:
			return m, nil
		}
	}
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitIntCSV(s string) ([]int, error) {
	var out []int
	for _, p := range splitCSV(s) {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// params builds request parameters, leaving out empty values. It keeps the
// first error, which stops the request.
type params struct {
	m   map[string]string
	err error
}

func newParams() *params { return &params{m: map[string]string{}} }

// set also sends an empty value.
func (p *params) set(key, v string) *params {
	p.m[key] = v
	return p
}

func (p *params) str(key, v string) *params {
	if v != "" {
		p.m[key] = v
	}
	return p
}

func (p *params) int(key string, v int) *params {
	if v != 0 {
		p.m[key] = strconv.Itoa(v)
	}
	return p
}

// money sends two decimals and a dot, as the API demands.
func (p *params) money(key string, v Decimal) *params {
	if v == "" {
		return p
	}
	s, err := v.cents()
	if err != nil {
		return p.fail(key, err)
	}
	p.m[key] = s
	return p
}

func (p *params) decimal(key string, v Decimal) *params {
	if v == "" {
		return p
	}
	d, err := ParseDecimal(string(v))
	if err != nil {
		return p.fail(key, err)
	}
	p.m[key] = string(d)
	return p
}

func (p *params) fail(key string, err error) *params {
	if p.err == nil {
		p.err = fmt.Errorf("%s: %w", key, err)
	}
	return p
}

// flag sends "1" for true and nothing for false.
func (p *params) flag(key string, v bool) *params {
	if v {
		p.m[key] = "1"
	}
	return p
}

// boolString sends "true" for true and nothing for false.
func (p *params) boolString(key string, v bool) *params {
	if v {
		p.m[key] = "true"
	}
	return p
}
