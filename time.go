package winestro

import (
	"encoding/xml"
	"strings"
	"sync"
	"time"
)

const timestampLayout = "2006-01-02 15:04:05"

var berlin = sync.OnceValues(func() (*time.Location, error) { return time.LoadLocation("Europe/Berlin") })

// parseLocalTime reads a time in German local time, which WINESTRO sends without a zone.
func parseLocalTime(s string) (time.Time, error) {
	loc, err := berlin()
	if err != nil {
		return time.Time{}, err
	}
	t, err := time.ParseInLocation(timestampLayout, s, loc)
	return t.UTC(), err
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
