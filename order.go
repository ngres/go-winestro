package winestro

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Salutation values accepted by CreateOrder. The API also accepts the exact
// strings "Sehr geehrter Herr", "Sehr geehrte Frau", "Lieber Herr" and "Liebe Frau".
const (
	SalutationMr      = "0" // Sehr geehrter Herr
	SalutationMrs     = "1" // Sehr geehrte Frau
	SalutationCompany = "2" // Sehr geehrtes Team von Firma
	SalutationDiverse = "3" // Guten Tag Vorname Nachname
)

// CustomItemSKU marks an order item that is not a product (Sonderposten),
// e.g. a discount line. Set Name, Price and TaxRate on such items.
const CustomItemSKU = "-2"

// Room booking states (zimmer_status / buchung_status).
const (
	BookingInquiry     = 0
	BookingReservation = 1
	BookingConfirmed   = 2
	BookingCheckedIn   = 3
	BookingCheckedOut  = 4
	BookingCancelled   = 5
)

type Address struct {
	Salutation  string // anrede, see Salutation* constants
	Title       string // titel (billing address only)
	Company     string
	FirstName   string
	LastName    string
	Street      string
	HouseNumber string
	ZIP         string
	City        string
	Country     string // ISO 3166-1 alpha-2, e.g. DE
}

type NewOrderItem struct {
	SKU      string // exact, case-sensitive product SKU, or CustomItemSKU
	Quantity int
	// Price overrides the product price when set (artikel_sonderpreis).
	Price *Decimal
	// Name is the line text of a custom item (artikel_sonderposten).
	Name string
	// TaxRate of a custom item in percent, e.g. 19 (artikel_steuersatz).
	TaxRate *Decimal
	// Facet is additional JSON data of the item, e.g. for vine articles (facette).
	Facet string
	// Room booking fields
	RoomStart  Date
	RoomEnd    Date
	RoomGuests int
}

// NewOrder is a webshop order to submit with CreateOrder (newOrder).
// It lands in WINESTRO waiting for clearing by the winery.
type NewOrder struct {
	Billing  Address
	Shipping *Address // only if it differs from Billing
	Email    string
	Phone    string
	Fax      string
	Birthday Date

	PaymentType   int    // zahlungsart, see Customer.PaymentMethodID for the values
	AccountHolder string // ktoInh
	IBAN          string
	BIC           string
	BankName      string // bank

	Items            []NewOrderItem
	ShippingCost     Decimal // versandkosten
	TotalDiscount    Decimal // gesamtrabatt, applied after all items and surcharges
	Fee              Decimal // gebuehr, fee of the payment type
	PaymentCost      Decimal // zahlung_kosten
	ShippingMethodID int     // id_lieferart, see Settings.ShippingMethods

	// VoucherCode and VoucherValue let newOrder redeem a voucher. Leave them
	// empty if the voucher was already redeemed with RedeemVoucher, and add a
	// negative custom item instead; otherwise it is reduced twice.
	VoucherCode  string
	VoucherValue Decimal

	Note            string // referenz, customer's remarks, max. 255 characters
	ExternalID      string // ref_nummer, ID of the order in the shop
	TransactionCode string // woo_transaktions_code, e.g. a PayPal transaction
	Source          string // quelle
	Device          string // device

	SuppressMail    bool // keine_mail: don't send the automatic e-mail
	SendDoubleOptIn bool // sendDoi: start the DOI process after the order; requires Email

	RoomBooking       bool // zimmer_auftrag
	RoomBookingStatus int  // zimmer_status, see Booking* constants
}

func (o NewOrder) params() (*params, error) {
	if len(o.Items) == 0 {
		return nil, errors.New("winestro: CreateOrder: no items")
	}
	b := o.Billing
	p := newParams().
		str("anrede", b.Salutation).
		str("titel", b.Title).
		str("firma", b.Company).
		str("name", b.FirstName).
		str("nname", b.LastName).
		str("strasse", b.Street).
		str("hnummer", b.HouseNumber).
		str("plz", b.ZIP).
		str("ort", b.City).
		str("land", b.Country).
		str("email", o.Email).
		str("telefon", o.Phone).
		str("fax", o.Fax).
		str("geburtstag", o.Birthday.String()).
		int("zahlungsart", o.PaymentType).
		str("ktoInh", o.AccountHolder).
		str("iban", o.IBAN).
		str("bic", o.BIC).
		str("bank", o.BankName).
		money("versandkosten", o.ShippingCost).
		money("gesamtrabatt", o.TotalDiscount).
		money("gebuehr", o.Fee).
		money("zahlung_kosten", o.PaymentCost).
		int("id_lieferart", o.ShippingMethodID).
		str("gutscheincode", o.VoucherCode).
		money("gutscheinwert", o.VoucherValue).
		str("referenz", o.Note).
		str("ref_nummer", o.ExternalID).
		str("woo_transaktions_code", o.TransactionCode).
		str("quelle", o.Source).
		str("device", o.Device).
		flag("sendDoi", o.SendDoubleOptIn).
		flag("zimmer_auftrag", o.RoomBooking)
	if o.SuppressMail {
		p.set("keine_mail", "keine_mail")
	}
	if o.RoomBooking {
		p.set("zimmer_status", strconv.Itoa(o.RoomBookingStatus))
	}
	if s := o.Shipping; s != nil {
		p.str("l_anrede", s.Salutation).
			str("l_firma", s.Company).
			str("l_vorname", s.FirstName).
			str("l_nachname", s.LastName).
			str("l_strasse", s.Street).
			str("l_hnummer", s.HouseNumber).
			str("l_plz", s.ZIP).
			str("l_ort", s.City).
			str("l_land", s.Country)
	}

	p.set("positionen", strconv.Itoa(len(o.Items)))
	for i, item := range o.Items {
		if item.SKU == "" {
			return nil, fmt.Errorf("winestro: CreateOrder: item %d has no SKU", i+1)
		}
		n := strconv.Itoa(i + 1)
		p.set("wein_id"+n, item.SKU).set("wein_anzahl"+n, strconv.Itoa(item.Quantity))
		if item.Price != nil {
			p.money("artikel_sonderpreis"+n, *item.Price)
		}
		if item.TaxRate != nil {
			p.money("artikel_steuersatz"+n, *item.TaxRate)
		}
		p.str("artikel_sonderposten"+n, item.Name).
			str("facette"+n, item.Facet).
			str("zimmer_start"+n, item.RoomStart.String()).
			str("zimmer_ende"+n, item.RoomEnd.String()).
			int("zimmer_personen"+n, item.RoomGuests)
	}
	return p, nil
}

// CreateOrder submits an order (newOrder) and returns its order number.
func (c *Client) CreateOrder(ctx context.Context, o NewOrder) (int64, error) {
	p, err := o.params()
	if err != nil {
		return 0, err
	}
	var resp struct {
		Status string `xml:"status"`
		Number int64  `xml:"nr"`
	}
	if err := c.do(ctx, "newOrder", p, &resp); err != nil {
		return 0, err
	}
	if resp.Status != "ok" {
		return 0, fmt.Errorf("winestro: newOrder returned status %q", resp.Status)
	}
	return resp.Number, nil
}

// ProcessingStatus is the processing state of an order.
type ProcessingStatus string

const (
	OrderNew        ProcessingStatus = "new"         // neu
	OrderInProgress ProcessingStatus = "in_progress" // bearbeitung
	OrderCompleted  ProcessingStatus = "completed"   // erledigt; in practice invoiced, not delivered
	OrderUnknown    ProcessingStatus = "unknown"     // a state this package does not know
)

var processingStatuses = map[string]ProcessingStatus{
	"": "", "neu": OrderNew, "bearbeitung": OrderInProgress, "erledigt": OrderCompleted,
}

// OrderItem is one line of an order. The API sends no price per line.
type OrderItem struct {
	Rank     int      `json:"rank"`      // artikel_rang
	SKU      string   `json:"sku"`       // artikel_nr; empty for a custom line
	IsCustom bool     `json:"is_custom"` // artikel_nr is "SP" (Sonderposten), such as a discount
	Name     string   `json:"name"`      // artikel_name
	Quantity *Decimal `json:"quantity"`  // artikel_anzahl
}

func (i *OrderItem) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	r, err := readRecord(d, nil)
	if err != nil {
		return err
	}
	*i = OrderItem{Rank: r.number("artikel_rang"), SKU: r.sku("artikel_nr"), Name: r.text("artikel_name"), Quantity: r.decimal("artikel_anzahl")}
	if i.SKU == "SP" {
		i.SKU, i.IsCustom = "", true
	}
	return nil
}

// Order is an existing order. Empty texts and nil mean that WINESTRO sent nothing.
type Order struct {
	OrderNumber              int64            `json:"order_number"`                // the number that was asked for
	ProcessingStatus         ProcessingStatus `json:"processing_status"`           // auftrag_status
	OrderDate                *Date            `json:"order_date"`                  // auftrag_datum
	TrackingURL              string           `json:"tracking_url"`                // auftrag_versandlink
	IsPaid                   *bool            `json:"is_paid"`                     // auftrag_bezahlt
	OrderAmount              *Decimal         `json:"order_amount"`                // auftrag_betrag, EUR
	InvoiceNumber            string           `json:"invoice_number"`              // auftrag_rechnungsnummer
	FirstName                string           `json:"first_name"`                  // auftrag_kunde_name
	LastName                 string           `json:"last_name"`                   // auftrag_kunde_nachname
	Company                  string           `json:"company"`                     // auftrag_kunde_firma
	IsWithdrawn              *bool            `json:"is_withdrawn"`                // auftrag_widerruf_status
	IsWithinWithdrawalPeriod *bool            `json:"is_within_withdrawal_period"` // auftrag_widerruf_in_frist
	Items                    []OrderItem      `json:"items"`                       // auftrag_positionen

	// Warnings are the XML tags whose content could not be read.
	Warnings []string `json:"-"`
}

func (o *Order) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	items := list[OrderItem]{}
	r, err := readRecord(d, map[string]any{"auftrag_positionen": &items})
	if err != nil {
		return err
	}
	*o = Order{
		OrderDate:                r.date("auftrag_datum"),
		TrackingURL:              r.text("auftrag_versandlink"),
		OrderAmount:              r.decimal("auftrag_betrag"),
		InvoiceNumber:            r.text("auftrag_rechnungsnummer"),
		FirstName:                r.text("auftrag_kunde_name"),
		LastName:                 r.text("auftrag_kunde_nachname"),
		Company:                  r.text("auftrag_kunde_firma"),
		IsWithdrawn:              r.flag("auftrag_widerruf_status"),
		IsWithinWithdrawalPeriod: r.flag("auftrag_widerruf_in_frist"),
		Items:                    items,
	}
	if o.InvoiceNumber == "0" {
		o.InvoiceNumber = ""
	}
	var ok bool
	if o.ProcessingStatus, ok = processingStatuses[r.text("auftrag_status")]; !ok {
		o.ProcessingStatus = OrderUnknown
		r.warn("auftrag_status")
	}
	switch paid := r.text("auftrag_bezahlt"); paid {
	case "bezahlt", "unbezahlt":
		b := paid == "bezahlt"
		o.IsPaid = &b
	case "":
	default:
		r.warn("auftrag_bezahlt")
	}
	for _, i := range items {
		if i.Quantity == nil {
			r.warn("artikel_anzahl")
		}
	}
	o.Warnings = r.warnings
	return nil
}

// GetOrder returns an order (getAuftragStatus), or ErrNotFound.
// The e-mail address of the customer is optional, but required by EU directive
// 2023/2673 to match an order for a withdrawal.
func (c *Client) GetOrder(ctx context.Context, orderNumber int64, email string) (*Order, error) {
	p := newParams().set("auftragnummer", strconv.FormatInt(orderNumber, 10)).str("email", strings.TrimSpace(email))
	var l list[Order]
	if err := c.do(ctx, "getAuftragStatus", p, &l); err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	l[0].OrderNumber = orderNumber
	return &l[0], nil
}

// UpdateOrderStatus sets the processing state of an order (setAuftragStatus), or returns ErrNotFound.
func (c *Client) UpdateOrderStatus(ctx context.Context, orderNumber int64, status ProcessingStatus) error {
	code, ok := map[ProcessingStatus]string{OrderNew: "0", OrderInProgress: "1", OrderCompleted: "2"}[status]
	if !ok {
		return fmt.Errorf("winestro: UpdateOrderStatus: invalid status %q", status)
	}
	p := newParams().
		set("auftragnummer", strconv.FormatInt(orderNumber, 10)).
		set("auftrag_status_art", "0").
		set("auftrag_status", code)
	return c.doStatus(ctx, "setAuftragStatus", p, "ok")
}

type OrderWithdrawal struct {
	Withdrawn bool   // true withdraws the order, false resets the withdrawal
	SendMail  bool   // send confirmation mails to the winery and end customer; only with Withdrawn
	Info      string // free text
	IP        string // IP address of the withdrawing person, for logging
}

// UpdateOrderWithdrawal sets the withdrawal state of an order (setAuftragStatus) under
// EU directive 2023/2673, or returns ErrNotFound. If SendMail is set but no e-mail address
// is known for the end customer, the state is still changed and an *APIError with
// status 409 is returned.
func (c *Client) UpdateOrderWithdrawal(ctx context.Context, orderNumber int64, w OrderWithdrawal) error {
	p := newParams().
		set("auftragnummer", strconv.FormatInt(orderNumber, 10)).
		set("auftrag_status_art", "1").
		set("auftrag_status", "0").
		str("widerruf_info", w.Info).
		str("widerruf_ip", w.IP)
	if w.Withdrawn {
		p.set("auftrag_status", "1").flag("send_widerruf_mail", w.SendMail)
	}
	return c.doStatus(ctx, "setAuftragStatus", p, "ok")
}
