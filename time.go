package winestro

import (
	"encoding/xml"
	"strings"
	"time"
)

type timestamp time.Time

const timestampLayout = "2006-01-02 15:04:05"

func (t *timestamp) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	parsedTime, err := time.Parse(timestampLayout, s)
	if err != nil {
		return err
	}
	*t = timestamp(parsedTime)
	return nil
}

func (t timestamp) MarshalJSON() ([]byte, error) {
	tt := time.Time(t)
	return tt.MarshalJSON() // default RFC3339Nano behavior
}

func (t *timestamp) UnmarshalJSON(data []byte) error {
	var tt time.Time
	if err := tt.UnmarshalJSON(data); err != nil {
		return err
	}
	*t = timestamp(tt)
	return nil
}

// DateLayout is the date format the API uses (Y-m-d).
const DateLayout = "2006-01-02"

// Date is a calendar date as sent by the API. Empty and 0000-00-00 values
// decode to the zero Date. It marshals to JSON as "2006-01-02", or null when zero.
type Date struct {
	time.Time
}

// NewDate returns the Date of the given day.
func NewDate(year int, month time.Month, day int) Date {
	return Date{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Format(DateLayout)
}

func (d *Date) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := dec.DecodeElement(&s, &start); err != nil {
		return err
	}
	return d.parse(s)
}

func (d *Date) parse(s string) error {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "0000-00-00") {
		*d = Date{}
		return nil
	}
	if len(s) > len(DateLayout) {
		s = s[:len(DateLayout)] // tolerate a trailing time
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return err
	}
	*d = Date{t}
	return nil
}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format(DateLayout) + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "null" {
		*d = Date{}
		return nil
	}
	return d.parse(s)
}
