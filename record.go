package winestro

import (
	"encoding/xml"
	"html"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// record holds the text of the leaf children of one element by tag. Its readers
// turn empty text into nil. A text that cannot be read becomes nil as well and
// adds the tag to warnings, so that one bad field does not cost the whole answer.
type record struct {
	m        map[string]string
	warnings []string
}

func (r *record) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	read, err := readRecord(d, nil)
	if err == nil {
		*r = *read
	}
	return err
}

func readRecord(d *xml.Decoder, nested map[string]any) (*record, error) {
	m, err := fields(d, func(d *xml.Decoder, se xml.StartElement) (bool, error) {
		if v, ok := nested[se.Name.Local]; ok {
			return true, d.DecodeElement(v, &se)
		}
		return false, nil
	})
	return &record{m: m}, err
}

func (r *record) warn(tag string) {
	if !slices.Contains(r.warnings, tag) {
		r.warnings = append(r.warnings, tag)
	}
}

// text decodes HTML entities, which WINESTRO encodes twice in many fields.
func (r *record) text(tag string) string { return plain(r.m[tag]) }

func plain(s string) string { return strings.TrimSpace(html.UnescapeString(s)) }

func (r *record) decimal(tag string) *Decimal {
	s := r.text(tag)
	if s == "" {
		return nil
	}
	d, err := ParseDecimal(s)
	if err != nil {
		r.warn(tag)
		return nil
	}
	return &d
}

// maintained is decimal for fields where WINESTRO uses 0 for "not maintained".
func (r *record) maintained(tag string) *Decimal {
	d := r.decimal(tag)
	if d != nil && d.isZero() {
		return nil
	}
	return d
}

// integer accepts "2.00", but no real fraction.
func (r *record) integer(tag string) *int {
	d := r.decimal(tag)
	if d == nil {
		return nil
	}
	whole, fraction, _ := strings.Cut(string(*d), ".")
	n, err := strconv.Atoi(whole)
	if err != nil || strings.Trim(fraction, "0") != "" {
		r.warn(tag)
		return nil
	}
	return &n
}

// number is integer for fields where 0 means "none".
func (r *record) number(tag string) int {
	if n := r.integer(tag); n != nil {
		return *n
	}
	return 0
}

func (r *record) flag(tag string) *bool {
	s := r.text(tag)
	if s == "" {
		return nil
	}
	b, err := strconv.ParseBool(strings.ToLower(s))
	if err != nil {
		n := r.integer(tag)
		if n == nil {
			r.warn(tag)
			return nil
		}
		b = *n != 0
	}
	return &b
}

func (r *record) date(tag string) *Date {
	var d Date
	if err := d.parse(r.text(tag)); err != nil {
		r.warn(tag)
		return nil
	}
	if d.IsZero() {
		return nil
	}
	return &d
}

func (r *record) time(tag string) *time.Time {
	s := r.text(tag)
	if s == "" || strings.HasPrefix(s, "0000-00-00") {
		return nil
	}
	t, err := parseLocalTime(s)
	if err != nil {
		r.warn(tag)
		return nil
	}
	return &t
}

// sku decodes "6%2B2025". A plain "+" stays, because WINESTRO sends both forms.
func (r *record) sku(tag string) string { return decodeSKU(r.m[tag]) }

func decodeSKU(s string) string {
	s = strings.TrimSpace(s)
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s // a real percent sign
}
