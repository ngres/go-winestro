package winestro

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"
)

// Decimal is an exact decimal number as text, with a dot, such as "7.90". The
// digits stay as WINESTRO sent them. The empty Decimal means unknown, and
// marshals to JSON as null. Optional values are *Decimal, with nil for unknown.
//
// There is no arithmetic: use a decimal library or a database for that.
type Decimal string

var decimalPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// ParseDecimal also accepts a comma as the decimal separator. A text without a
// number is an error; the error does not contain the text.
func ParseDecimal(s string) (Decimal, error) {
	s = strings.Replace(strings.TrimSpace(s), ",", ".", 1)
	if !decimalPattern.MatchString(s) {
		return "", fmt.Errorf("winestro: not a decimal number")
	}
	return Decimal(s), nil
}

func (d Decimal) String() string { return string(d) }

func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("null"), nil
	}
	return json.Marshal(string(d))
}

func (d *Decimal) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return d.set(s)
}

func (d *Decimal) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := dec.DecodeElement(&s, &start); err != nil {
		return err
	}
	return d.set(s)
}

func (d *Decimal) set(s string) (err error) {
	if strings.TrimSpace(s) == "" {
		*d = ""
		return nil
	}
	*d, err = ParseDecimal(s)
	return err
}

// isZero reports whether the number is 0, however many digits it has.
func (d Decimal) isZero() bool { return strings.Trim(string(d), "-0.") == "" && d != "" }

// cents returns the number with exactly two decimals. It never rounds.
func (d Decimal) cents() (string, error) {
	if !decimalPattern.MatchString(string(d)) {
		return "", fmt.Errorf("winestro: an amount is not a decimal number")
	}
	whole, fraction, _ := strings.Cut(string(d), ".")
	for len(fraction) < 2 {
		fraction += "0"
	}
	if strings.Trim(fraction[2:], "0") != "" {
		return "", fmt.Errorf("winestro: an amount has more than two decimals")
	}
	return whole + "." + fraction[:2], nil
}
