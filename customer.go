package winestro

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"
)

// SalutationFormat says what follows Customer.Salutation in a letter.
type SalutationFormat string

const (
	SalutationWithFirstName SalutationFormat = "with_first_name" // 0
	SalutationWithLastName  SalutationFormat = "with_last_name"  // 1
	SalutationOnly          SalutationFormat = "salutation_only" // 2
)

// TaxType is the VAT setting of a customer.
type TaxType string

const (
	TaxExempt   TaxType = "vat_exempt" // 0
	TaxPrivate  TaxType = "private"    // 1
	TaxBusiness TaxType = "business"   // 2
	TaxFlatRate TaxType = "flat_rate"  // 3
)

var (
	salutationFormats = []SalutationFormat{SalutationWithFirstName, SalutationWithLastName, SalutationOnly}
	taxTypes          = []TaxType{TaxExempt, TaxPrivate, TaxBusiness, TaxFlatRate}
)

// Customer is an address in WINESTRO. Empty texts and nil mean that WINESTRO sent nothing.
type Customer struct {
	ID               int64             `json:"winestro_id"`               // adr_id
	CustomerNumber   string            `json:"customer_number"`           // adr_nr; can contain letters, such as 123/x; empty for none
	Salutation       string            `json:"salutation"`                // adr_anrede
	SalutationFormat *SalutationFormat `json:"salutation_format"`         // adr_anredenart
	FirstName        string            `json:"first_name"`                // adr_vorname
	LastName         string            `json:"last_name"`                 // adr_nachname
	Company          string            `json:"company"`                   // adr_firma
	Street           string            `json:"street"`                    // adr_str
	HouseNumber      string            `json:"house_number"`              // adr_str_nr
	PostalCode       string            `json:"postal_code"`               // adr_plz
	City             string            `json:"city"`                      // adr_ort
	Country          string            `json:"country"`                   // adr_land, ISO 3166-1 alpha-2
	Email            string            `json:"email"`                     // adr_email
	Phone            string            `json:"phone"`                     // adr_festnetz
	Mobile           string            `json:"mobile"`                    // adr_mobil
	Fax              string            `json:"fax"`                       // adr_fax
	Website          string            `json:"website"`                   // adr_www
	Note1            string            `json:"winestro_note_1"`           // adr_note1
	Note2            string            `json:"winestro_note_2"`           // adr_note2
	Note3            string            `json:"winestro_note_3"`           // adr_note3
	Note4            string            `json:"winestro_note_4"`           // adr_note4
	DiscountPercent  *Decimal          `json:"discount_percent"`          // adr_rabatt
	PriceCategoryID  *int              `json:"price_category_id"`         // adr_id_preiskategorie
	TaxType          *TaxType          `json:"tax_type"`                  // adr_kunden_mwst
	PaymentMethodID  *int              `json:"default_payment_method_id"` // adr_id_zahlungsart
	NewsletterFlag   *bool             `json:"winestro_newsletter_flag"`  // adr_newsletter_aktiv; not a consent

	// Warnings are the XML tags whose content could not be read.
	Warnings []string `json:"-"`
}

func (c *Customer) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	r, err := readRecord(d, nil)
	if err != nil {
		return err
	}
	*c = Customer{
		ID:              int64(r.number("adr_id")),
		CustomerNumber:  r.text("adr_nr"),
		Salutation:      r.text("adr_anrede"),
		FirstName:       r.text("adr_vorname"),
		LastName:        r.text("adr_nachname"),
		Company:         r.text("adr_firma"),
		Street:          r.text("adr_str"),
		HouseNumber:     r.text("adr_str_nr"),
		PostalCode:      r.text("adr_plz"),
		City:            r.text("adr_ort"),
		Country:         r.text("adr_land"),
		Email:           r.text("adr_email"),
		Phone:           r.text("adr_festnetz"),
		Mobile:          r.text("adr_mobil"),
		Fax:             r.text("adr_fax"),
		Website:         r.text("adr_www"),
		Note1:           r.text("adr_note1"),
		Note2:           r.text("adr_note2"),
		Note3:           r.text("adr_note3"),
		Note4:           r.text("adr_note4"),
		DiscountPercent: r.decimal("adr_rabatt"),
		PriceCategoryID: r.integer("adr_id_preiskategorie"),
		PaymentMethodID: r.integer("adr_id_zahlungsart"),
		NewsletterFlag:  r.flag("adr_newsletter_aktiv"),
	}
	if c.CustomerNumber == "0" {
		c.CustomerNumber = ""
	}
	c.SalutationFormat = codeWord(r, "adr_anredenart", salutationFormats)
	c.TaxType = codeWord(r, "adr_kunden_mwst", taxTypes)
	c.Warnings = r.warnings
	return nil
}

// codeWord translates a numeric code into a word, or nil if it is unknown.
func codeWord[T any](r *record, tag string, words []T) *T {
	n := r.integer(tag)
	if n == nil {
		return nil
	}
	if *n < 0 || *n >= len(words) {
		r.warn(tag)
		return nil
	}
	return &words[*n]
}

func (c Customer) FullName() string {
	if c.FirstName == "" && c.LastName == "" {
		return c.Company
	}
	return strings.TrimSpace(c.FirstName + " " + c.LastName)
}

func (c Customer) FullSalutation() string {
	salutation := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(c.Salutation), ","))
	if c.SalutationFormat != nil {
		switch *c.SalutationFormat {
		case SalutationWithFirstName:
			return strings.TrimSpace(salutation + " " + c.FirstName)
		case SalutationWithLastName:
			return strings.TrimSpace(salutation + " " + c.LastName)
		}
	}
	return salutation
}

// ListCustomersOptions needs a GroupID: without one, the API returned no
// customers at all in a test with real data, also with a Query.
type ListCustomersOptions struct {
	GroupID int    // Customer group (id_grp), see ListCustomerGroups
	Query   string // Search term for the most important customer fields
}

// ListCustomers returns the customers of a customer group (getKundenGruppe).
func (c *Client) ListCustomers(ctx context.Context, opt ListCustomersOptions) ([]Customer, error) {
	return fetchList[Customer](ctx, c, "getKundenGruppe", newParams().
		int("id_grp", opt.GroupID).
		str("suchstring", opt.Query))
}

type CustomerGroup struct {
	ID          int    `xml:"grp_nr" json:"id"`
	Name        string `xml:"grp_name" json:"name"`
	Description string `xml:"grp_beschreibung" json:"description"`
}

// ListCustomerGroups returns all customer groups (getAdrGrp).
func (c *Client) ListCustomerGroups(ctx context.Context) ([]CustomerGroup, error) {
	return fetchList[CustomerGroup](ctx, c, "getAdrGrp", nil)
}

type DoubleOptInRequest struct {
	Email      string // required
	Salutation string // defaults to "Guten Tag,"
	FirstName  string
	LastName   string
}

// SendDoubleOptIn sends a double opt-in mail and starts the DOI process (sendDoi).
func (c *Client) SendDoubleOptIn(ctx context.Context, r DoubleOptInRequest) error {
	if r.Email == "" {
		return errors.New("winestro: SendDoubleOptIn: email is required")
	}
	p := newParams().set("email", r.Email).
		str("anrede", r.Salutation).
		str("vorname", r.FirstName).
		str("nachname", r.LastName)
	return c.doStatus(ctx, "sendDoi", p, "ok")
}
