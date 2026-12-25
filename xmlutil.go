package winestro

import (
	"encoding/xml"
	"errors"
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
func fetchList[T any](c *Client, action string, params map[string]string) ([]T, error) {
	var l list[T]
	err := c.do(action, params, &l)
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

// parseNumber parses decimals leniently: empty is 0 and a comma is accepted
// as decimal separator.
func parseNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	return strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
}

func parseInt(s string) (int, error) {
	f, err := parseNumber(s)
	return int(f), err
}

func parseFlag(s string) bool {
	s = strings.TrimSpace(s)
	f, err := parseNumber(s)
	if err == nil {
		return f != 0
	}
	b, _ := strconv.ParseBool(s)
	return b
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

// params builds request parameters, leaving out zero values.
type params map[string]string

func (p params) str(key, v string) params {
	if v != "" {
		p[key] = v
	}
	return p
}

func (p params) int(key string, v int) params {
	if v != 0 {
		p[key] = strconv.Itoa(v)
	}
	return p
}

// money formats with two decimals and a dot, as the API demands.
func (p params) money(key string, v float64) params {
	if v != 0 {
		p[key] = strconv.FormatFloat(v, 'f', 2, 64)
	}
	return p
}

func (p params) float(key string, v float64) params {
	if v != 0 {
		p[key] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return p
}

// flag sends "1" for true and nothing for false.
func (p params) flag(key string, v bool) params {
	if v {
		p[key] = "1"
	}
	return p
}

// boolString sends "true" for true and nothing for false.
func (p params) boolString(key string, v bool) params {
	if v {
		p[key] = "true"
	}
	return p
}
