package winestro

import (
	"encoding/xml"
	"errors"
	"fmt"
)

// Shipping cost modes (Settings.ShippingCostMode).
const (
	ShippingFreeFromAmount  = 0 // free from Settings.FreeShippingFrom euro
	ShippingFreeFromBottles = 1 // free from a number of bottles
	ShippingNeverFree       = 2
)

// Stock check modes (Settings.StockCheckMode).
const (
	StockCheckNone           = 0 // stock is not relevant
	StockCheckOnPurchase     = 1 // check stock on purchase
	StockCheckOnPurchaseWarn = 2 // check stock on purchase and warn below Product.StockWarningLevel
)

type ShippingMethod struct {
	ID   int    `xml:"alle_lieferarten_item_id" json:"id"`
	Name string `xml:"alle_lieferarten_item_name" json:"name"`
}

// PackageRate is the shipping cost of a package size.
type PackageRate struct {
	Cost   float64 `json:"cost"`
	Active bool    `json:"active"`
}

// ShippingRates are the shipping costs to a region, by package size (6, 12, 15, 16, 18, 21 bottles).
type ShippingRates struct {
	Enabled  bool                `json:"enabled"` // always true for domestic
	FlatRate float64             `json:"flat_rate,omitempty"`
	Packages map[int]PackageRate `json:"packages"`
}

// Settings are the shop settings (getEinstellungen). Credentials of payment
// providers are left out of JSON.
type Settings struct {
	Name     string `json:"name"`
	Password string `json:"-"` // access protection of the shop
	Company  string `json:"company,omitempty"`
	Country  string `json:"country,omitempty"` // of the sender, ISO 3166-1 alpha-2

	Cash                    bool    `json:"cash"`
	Prepayment              bool    `json:"prepayment"`
	DirectDebit             bool    `json:"direct_debit"`
	CashOnDelivery          bool    `json:"cash_on_delivery"`
	CashOnDeliveryFee       float64 `json:"cash_on_delivery_fee,omitempty"`
	Invoice                 bool    `json:"invoice"`
	InvoiceRegularCustomers bool    `json:"invoice_regular_customers"`

	PayPalActive    bool   `json:"paypal_active"`
	PayPalInvoice   bool   `json:"paypal_invoice"`
	PayPalUser      string `json:"-"`
	PayPalPassword  string `json:"-"`
	PayPalSignature string `json:"-"`
	SofortActive    bool   `json:"sofort_active"`
	SofortSignature string `json:"-"`
	SumUpActive     bool   `json:"sumup_active"`
	SumUpID         string `json:"-"`
	SumUpSecret     string `json:"-"`
	SumUpUser       string `json:"-"`
	SumUpPassword   string `json:"-"`
	StripeActive    bool   `json:"stripe_active"`
	StripePayPal    bool   `json:"stripe_paypal"`
	StripeKey       string `json:"-"`

	ShippingCostMode       int              `json:"shipping_cost_mode"` // see Shipping* constants
	FreeShippingFrom       float64          `json:"free_shipping_from,omitempty"`
	FreeShippingAbroad     float64          `json:"free_shipping_abroad,omitempty"`
	FreeShippingFromAbroad float64          `json:"free_shipping_from_abroad,omitempty"`
	MinQuantityDomestic    int              `json:"min_quantity_domestic,omitempty"`
	MinQuantityAbroad      int              `json:"min_quantity_abroad,omitempty"`
	Domestic               ShippingRates    `json:"domestic"`
	EU                     ShippingRates    `json:"eu"`
	Worldwide              ShippingRates    `json:"worldwide"`
	AllowedShippingMethods []int            `json:"allowed_shipping_methods,omitempty"` // IDs from ShippingMethods
	ShippingMethods        []ShippingMethod `json:"shipping_methods,omitempty"`
	DoubleOptInActive      bool             `json:"double_opt_in_active"`
	StockCheckMode         int              `json:"stock_check_mode"` // see StockCheck* constants
	StockAllTenants        bool             `json:"stock_all_tenants"`
	ProductTypeIDs         []int            `json:"product_type_ids,omitempty"`    // see ListProductTypes
	ProductGroupNames      []string         `json:"product_group_names,omitempty"` // see ListProductGroups
}

var packageSizes = []struct {
	size int
	cost string
}{{6, "sechs"}, {12, "zwoelf"}, {15, "fuenfzehn"}, {16, "sechtzehn"}, {18, "achtzehn"}, {21, "einundzwanzig"}}

func (s *Settings) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var all list[ShippingMethod]
	var allowedIDs list[struct {
		ID string `xml:"lieferarten_item_id"`
	}]
	m, err := fields(d, func(d *xml.Decoder, se xml.StartElement) (bool, error) {
		switch se.Name.Local {
		case "lieferarten_items":
			return true, d.DecodeElement(&allowedIDs, &se)
		case "alle_lieferarten_items":
			return true, d.DecodeElement(&all, &se)
		}
		return false, nil
	})
	if err != nil {
		return err
	}

	var errs []error
	num := func(key string) float64 {
		f, err := parseNumber(m[key])
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", key, err))
		}
		return f
	}
	integer := func(key string) int { return int(num(key)) }
	flag := func(key string) bool { return parseFlag(m[key]) }
	rates := func(suffix string, enabled bool) ShippingRates {
		r := ShippingRates{Enabled: enabled, FlatRate: num("pauschal_vk" + suffix), Packages: map[int]PackageRate{}}
		for _, p := range packageSizes {
			r.Packages[p.size] = PackageRate{
				Cost:   num(p.cost + suffix),
				Active: flag(fmt.Sprintf("aktiv%d%s", p.size, suffix)),
			}
		}
		return r
	}

	*s = Settings{
		Name:     m["name"],
		Password: m["passwort"],
		Company:  m["firma"],
		Country:  m["land"],

		Cash:                    flag("bar"),
		Prepayment:              flag("vorkasse"),
		DirectDebit:             flag("bankeinzug"),
		CashOnDelivery:          flag("nachnahme"),
		CashOnDeliveryFee:       num("nachnahme_betrag"),
		Invoice:                 flag("rechnung"),
		InvoiceRegularCustomers: flag("rechnung_stammkunde"),

		PayPalActive:    flag("paypal_aktiv"),
		PayPalInvoice:   flag("paypal_re"),
		PayPalUser:      m["paypal_user"],
		PayPalPassword:  m["paypal_pass"],
		PayPalSignature: m["paypal_sig"],
		SofortActive:    flag("sofort_aktiv"),
		SofortSignature: m["sofort_signatur"],
		SumUpActive:     flag("sumup_aktiv"),
		SumUpID:         m["sumup_id"],
		SumUpSecret:     m["sumup_secret"],
		SumUpUser:       m["sumup_user"],
		SumUpPassword:   m["sumup_pass"],
		StripeActive:    flag("stripe_aktiv"),
		StripePayPal:    flag("stripe_paypal"),
		StripeKey:       m["stripe_key"],

		ShippingCostMode:       integer("versandkosten"),
		FreeShippingFrom:       num("freiab"),
		FreeShippingAbroad:     num("versandfrei_ausland"),
		FreeShippingFromAbroad: num("freiab_ausland"),
		MinQuantityDomestic:    integer("min_inland"),
		MinQuantityAbroad:      integer("min_ausland"),
		Domestic:               rates("", true),
		EU:                     rates("_eu", flag("vk_eu")),
		Worldwide:              rates("_ww", flag("vk_ww")),
		ShippingMethods:        all,
		DoubleOptInActive:      flag("doi_aktiv"),
		StockCheckMode:         integer("bestandsgenau"),
		StockAllTenants:        flag("bestand_alle_mandanten"),
		ProductGroupNames:      splitCSV(m["unique_warengruppen"]),
	}
	for _, a := range allowedIDs {
		// The API sends an empty item when no shipping method is restricted.
		if a.ID == "" {
			continue
		}
		id, err := parseInt(a.ID)
		if err != nil {
			errs = append(errs, fmt.Errorf("lieferarten_item_id: %w", err))
		}
		s.AllowedShippingMethods = append(s.AllowedShippingMethods, id)
	}
	if s.ProductTypeIDs, err = splitIntCSV(m["allegruppen"]); err != nil {
		errs = append(errs, fmt.Errorf("allegruppen: %w", err))
	}
	if len(errs) > 0 {
		return fmt.Errorf("winestro: decoding settings: %w", errors.Join(errs...))
	}
	return nil
}

// GetSettings returns the shop settings, e.g. payment types and shipping costs (getEinstellungen).
func (c *Client) GetSettings() (*Settings, error) {
	var s Settings
	if err := c.do("getEinstellungen", nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}
