package winestro

import (
	"context"
	"encoding/xml"
	"fmt"
	"strconv"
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
	StockCheckOnPurchaseWarn = 2 // check stock on purchase and warn below Product.LowStockThreshold
)

type ShippingMethod struct {
	ID   int    `xml:"alle_lieferarten_item_id" json:"id"`
	Name string `xml:"alle_lieferarten_item_name" json:"name"`
}

// PackageRate is the shipping cost of a package size.
type PackageRate struct {
	Cost   *Decimal `json:"cost"`
	Active bool     `json:"active"`
}

// ShippingRates are the shipping costs to a region, by package size (6, 12, 15, 16, 18, 21 bottles).
type ShippingRates struct {
	Enabled  bool                `json:"enabled"` // always true for domestic
	FlatRate *Decimal            `json:"flat_rate"`
	Packages map[int]PackageRate `json:"packages"`
}

// Settings are the shop settings (getEinstellungen). Credentials of payment
// providers are left out of JSON.
type Settings struct {
	Name     string `json:"name"`
	Password string `json:"-"` // access protection of the shop
	Company  string `json:"company"`
	Country  string `json:"country"` // of the sender, ISO 3166-1 alpha-2

	Cash                    bool     `json:"cash"`
	Prepayment              bool     `json:"prepayment"`
	DirectDebit             bool     `json:"direct_debit"`
	CashOnDelivery          bool     `json:"cash_on_delivery"`
	CashOnDeliveryFee       *Decimal `json:"cash_on_delivery_fee"`
	Invoice                 bool     `json:"invoice"`
	InvoiceRegularCustomers bool     `json:"invoice_regular_customers"`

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
	FreeShippingFrom       *Decimal         `json:"free_shipping_from"`
	FreeShippingAbroad     *Decimal         `json:"free_shipping_abroad"`
	FreeShippingFromAbroad *Decimal         `json:"free_shipping_from_abroad"`
	MinQuantityDomestic    int              `json:"min_quantity_domestic"`
	MinQuantityAbroad      int              `json:"min_quantity_abroad"`
	Domestic               ShippingRates    `json:"domestic"`
	EU                     ShippingRates    `json:"eu"`
	Worldwide              ShippingRates    `json:"worldwide"`
	AllowedShippingMethods []int            `json:"allowed_shipping_methods"` // IDs from ShippingMethods
	ShippingMethods        []ShippingMethod `json:"shipping_methods"`
	DoubleOptInActive      bool             `json:"double_opt_in_active"`
	StockCheckMode         int              `json:"stock_check_mode"` // see StockCheck* constants
	StockAllTenants        bool             `json:"stock_all_tenants"`
	ProductCategoryIDs     []int            `json:"product_category_ids"` // see ListProductCategories
	ProductGroupNames      []string         `json:"product_group_names"`  // see ListProductGroups

	// Warnings are the XML tags whose content could not be read.
	Warnings []string `json:"-"`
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
	r, err := readRecord(d, map[string]any{"lieferarten_items": &allowedIDs, "alle_lieferarten_items": &all})
	if err != nil {
		return err
	}
	num, integer := r.decimal, r.number
	flag := func(key string) bool { v := r.flag(key); return v != nil && *v }
	rates := func(suffix string, enabled bool) ShippingRates {
		rates := ShippingRates{Enabled: enabled, FlatRate: num("pauschal_vk" + suffix), Packages: map[int]PackageRate{}}
		for _, p := range packageSizes {
			rates.Packages[p.size] = PackageRate{
				Cost:   num(p.cost + suffix),
				Active: flag(fmt.Sprintf("aktiv%d%s", p.size, suffix)),
			}
		}
		return rates
	}

	*s = Settings{
		Name:     r.text("name"),
		Password: r.m["passwort"],
		Company:  r.text("firma"),
		Country:  r.text("land"),

		Cash:                    flag("bar"),
		Prepayment:              flag("vorkasse"),
		DirectDebit:             flag("bankeinzug"),
		CashOnDelivery:          flag("nachnahme"),
		CashOnDeliveryFee:       num("nachnahme_betrag"),
		Invoice:                 flag("rechnung"),
		InvoiceRegularCustomers: flag("rechnung_stammkunde"),

		PayPalActive:    flag("paypal_aktiv"),
		PayPalInvoice:   flag("paypal_re"),
		PayPalUser:      r.m["paypal_user"],
		PayPalPassword:  r.m["paypal_pass"],
		PayPalSignature: r.m["paypal_sig"],
		SofortActive:    flag("sofort_aktiv"),
		SofortSignature: r.m["sofort_signatur"],
		SumUpActive:     flag("sumup_aktiv"),
		SumUpID:         r.m["sumup_id"],
		SumUpSecret:     r.m["sumup_secret"],
		SumUpUser:       r.m["sumup_user"],
		SumUpPassword:   r.m["sumup_pass"],
		StripeActive:    flag("stripe_aktiv"),
		StripePayPal:    flag("stripe_paypal"),
		StripeKey:       r.m["stripe_key"],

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
		ProductGroupNames:      splitCSV(r.text("unique_warengruppen")),
	}
	for _, a := range allowedIDs {
		// The API sends an empty item when no shipping method is restricted.
		if a.ID == "" {
			continue
		}
		id, err := strconv.Atoi(a.ID)
		if err != nil {
			r.warn("lieferarten_item_id")
			continue
		}
		s.AllowedShippingMethods = append(s.AllowedShippingMethods, id)
	}
	if s.ProductCategoryIDs, err = splitIntCSV(r.text("allegruppen")); err != nil {
		r.warn("allegruppen")
	}
	s.Warnings = r.warnings
	return nil
}

// GetSettings returns the shop settings, e.g. payment types and shipping costs (getEinstellungen).
func (c *Client) GetSettings(ctx context.Context) (*Settings, error) {
	var s Settings
	if err := c.do(ctx, "getEinstellungen", nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}
