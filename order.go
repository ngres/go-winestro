package winestro

import (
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

type OrderItem struct {
	SKU      string // exact, case-sensitive product SKU, or CustomItemSKU
	Quantity int
	// Price overrides the product price when set (artikel_sonderpreis).
	Price *float64
	// Name is the line text of a custom item (artikel_sonderposten).
	Name string
	// TaxRate of a custom item in percent, e.g. 19 (artikel_steuersatz).
	TaxRate *float64
	// Facet is additional JSON data of the item, e.g. for vine articles (facette).
	Facet string
	// Room booking fields
	RoomStart  Date
	RoomEnd    Date
	RoomGuests int
}

// Order is a webshop order to submit with CreateOrder (newOrder).
// It lands in WINESTRO waiting for clearing by the winery.
type Order struct {
	Billing  Address
	Shipping *Address // only if it differs from Billing
	Email    string
	Phone    string
	Fax      string
	Birthday Date

	PaymentType   int    // zahlungsart, see Customer.PaymentType for the values
	AccountHolder string // ktoInh
	IBAN          string
	BIC           string
	BankName      string // bank

	Items            []OrderItem
	ShippingCost     float64 // versandkosten
	TotalDiscount    float64 // gesamtrabatt, applied after all items and surcharges
	Fee              float64 // gebuehr, fee of the payment type
	PaymentCost      float64 // zahlung_kosten
	ShippingMethodID int     // id_lieferart, see Settings.ShippingMethods

	// VoucherCode and VoucherValue let newOrder redeem a voucher. Leave them
	// empty if the voucher was already redeemed with RedeemVoucher, and add a
	// negative custom item instead; otherwise it is reduced twice.
	VoucherCode  string
	VoucherValue float64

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

func (o Order) params() (params, error) {
	if len(o.Items) == 0 {
		return nil, errors.New("winestro: CreateOrder: no items")
	}
	b := o.Billing
	p := params{}.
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
		p["keine_mail"] = "keine_mail"
	}
	if o.RoomBooking {
		p["zimmer_status"] = strconv.Itoa(o.RoomBookingStatus)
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

	p["positionen"] = strconv.Itoa(len(o.Items))
	for i, item := range o.Items {
		if item.SKU == "" {
			return nil, fmt.Errorf("winestro: CreateOrder: item %d has no SKU", i+1)
		}
		n := strconv.Itoa(i + 1)
		p["wein_id"+n] = item.SKU
		p["wein_anzahl"+n] = strconv.Itoa(item.Quantity)
		if item.Price != nil {
			p["artikel_sonderpreis"+n] = strconv.FormatFloat(*item.Price, 'f', 2, 64)
		}
		if item.TaxRate != nil {
			p["artikel_steuersatz"+n] = strconv.FormatFloat(*item.TaxRate, 'f', 2, 64)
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
func (c *Client) CreateOrder(o Order) (int, error) {
	p, err := o.params()
	if err != nil {
		return 0, err
	}
	var resp struct {
		Status string `xml:"status"`
		Number int    `xml:"nr"`
	}
	if err := c.do("newOrder", p, &resp); err != nil {
		return 0, err
	}
	if resp.Status != "ok" {
		return 0, fmt.Errorf("winestro: newOrder returned status %q", resp.Status)
	}
	return resp.Number, nil
}

// Order processing states as returned by GetOrderStatus.
const (
	OrderStatusNew        = "neu"
	OrderStatusProcessing = "bearbeitung"
	OrderStatusDone       = "erledigt"
)

type OrderPosition struct {
	Rank     int     `xml:"artikel_rang" json:"rank"`
	Quantity float64 `xml:"artikel_anzahl" json:"quantity"`
	Name     string  `xml:"artikel_name" json:"name"`
	SKU      string  `xml:"artikel_nr" json:"sku"` // "SP" for custom items
}

type OrderStatus struct {
	Status                 string          `json:"status"` // see OrderStatus* constants
	Date                   string          `json:"date,omitempty"`
	TrackingURL            string          `json:"tracking_url,omitempty"`
	Paid                   bool            `json:"paid"`
	Amount                 float64         `json:"amount"`
	InvoiceAmount          float64         `json:"invoice_amount,omitempty"` // documented as unreliable
	InvoiceNumber          string          `json:"invoice_number,omitempty"`
	CustomerFirstName      string          `json:"customer_first_name,omitempty"`
	CustomerLastName       string          `json:"customer_last_name,omitempty"`
	CustomerCompany        string          `json:"customer_company,omitempty"`
	Withdrawn              bool            `json:"withdrawn"`
	WithinWithdrawalPeriod bool            `json:"within_withdrawal_period"`
	Positions              []OrderPosition `json:"positions,omitempty"`
}

func (s *OrderStatus) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var positions list[OrderPosition]
	m, err := fields(d, func(d *xml.Decoder, se xml.StartElement) (bool, error) {
		if se.Name.Local != "auftrag_positionen" {
			return false, nil
		}
		return true, d.DecodeElement(&positions, &se)
	})
	if err != nil {
		return err
	}
	*s = OrderStatus{
		Status:                 m["auftrag_status"],
		Date:                   m["auftrag_datum"],
		TrackingURL:            m["auftrag_versandlink"],
		Paid:                   m["auftrag_bezahlt"] == "bezahlt",
		InvoiceNumber:          m["auftrag_rechnungsnummer"],
		CustomerFirstName:      m["auftrag_kunde_name"],
		CustomerLastName:       m["auftrag_kunde_nachname"],
		CustomerCompany:        m["auftrag_kunde_firma"],
		Withdrawn:              parseFlag(m["auftrag_widerruf_status"]),
		WithinWithdrawalPeriod: parseFlag(m["auftrag_widerruf_in_frist"]),
		Positions:              positions,
	}
	if s.Amount, err = parseNumber(m["auftrag_betrag"]); err != nil {
		return fmt.Errorf("auftrag_betrag: %w", err)
	}
	// Documented as not reliable, so a bad value is ignored.
	s.InvoiceAmount, _ = parseNumber(m["auftrag_rechnung_betrag"])
	return nil
}

// GetOrderStatus returns the status of an order (getAuftragStatus), or ErrNotFound.
// The e-mail address of the customer is optional, but required by EU directive
// 2023/2673 to match an order for a withdrawal.
func (c *Client) GetOrderStatus(orderNumber int, email string) (*OrderStatus, error) {
	p := params{"auftragnummer": strconv.Itoa(orderNumber)}.str("email", strings.TrimSpace(email))
	var l list[OrderStatus]
	if err := c.do("getAuftragStatus", p, &l); err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	return &l[0], nil
}

// OrderProcessingStatus is the processing state set by UpdateOrderStatus.
type OrderProcessingStatus int

const (
	OrderUnprocessed OrderProcessingStatus = 0
	OrderInProgress  OrderProcessingStatus = 1
	OrderCompleted   OrderProcessingStatus = 2
)

// UpdateOrderStatus sets the processing state of an order (setAuftragStatus), or returns ErrNotFound.
func (c *Client) UpdateOrderStatus(orderNumber int, status OrderProcessingStatus) error {
	p := params{
		"auftragnummer":      strconv.Itoa(orderNumber),
		"auftrag_status_art": "0",
		"auftrag_status":     strconv.Itoa(int(status)),
	}
	return c.doStatus("setAuftragStatus", p, "ok")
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
func (c *Client) UpdateOrderWithdrawal(orderNumber int, w OrderWithdrawal) error {
	p := params{
		"auftragnummer":      strconv.Itoa(orderNumber),
		"auftrag_status_art": "1",
		"auftrag_status":     "0",
	}.
		str("widerruf_info", w.Info).
		str("widerruf_ip", w.IP)
	if w.Withdrawn {
		p["auftrag_status"] = "1"
		p.flag("send_widerruf_mail", w.SendMail)
	}
	return c.doStatus("setAuftragStatus", p, "ok")
}
