package winestro

import (
	"errors"
	"fmt"
	"strconv"
)

// AllShops as a voucher's shop ID makes it valid in orders, the POS and all
// webshops sharing the voucher database.
const AllShops = -2

// VoucherType is the kind of voucher (gutschein_art).
type VoucherType string

const (
	VoucherFixedDiscount   VoucherType = "rabatt_euro"    // fixed discount in euro
	VoucherPercentDiscount VoucherType = "rabatt_prozent" // percentage discount
	VoucherGiftCard        VoucherType = "wertgutschein"  // stored value, reduced on each redemption
	VoucherFreeShipping    VoucherType = "versandkosten"  // free shipping
)

type Voucher struct {
	ID            int         `xml:"id_shop_gutschein" json:"id"`
	ShopID        int         `xml:"id_shop" json:"shop_id"` // AllShops or the shop's ID
	Code          string      `xml:"code" json:"code"`
	Name          string      `xml:"name" json:"name"`
	Type          VoucherType `xml:"art" json:"type,omitempty"` // only returned by CreateVoucher
	ValidUntil    Date        `xml:"gueltig_bis" json:"valid_until"`
	Value         float64     `xml:"wert" json:"value"`              // discount in euro, or remaining value of a gift card
	InitialValue  float64     `xml:"startwert" json:"initial_value"` // empty for older vouchers
	Percent       float64     `xml:"prozent" json:"percent,omitempty"`
	MinOrderValue float64     `xml:"ab_wert" json:"min_order_value,omitempty"`
	RemainingUses int         `xml:"nutzbar" json:"remaining_uses"`
	GiftCard      bool        `xml:"wertgutschein" json:"gift_card"`
	FreeShipping  bool        `xml:"versandkosten" json:"free_shipping"`
	ExpireOnUse   bool        `xml:"verfall" json:"expire_on_use"` // remaining value expires on redemption
}

// ListVouchers returns the active vouchers with uses left that are valid
// for the shop or all shops (getGutscheine).
func (c *Client) ListVouchers() ([]Voucher, error) {
	return fetchList[Voucher](c, "getGutscheine", nil)
}

// VoucherStatus is the result of ValidateVoucher.
type VoucherStatus string

const (
	VoucherValid              VoucherStatus = "gueltig"
	VoucherNotFound           VoucherStatus = "nicht_gefunden"
	VoucherInactive           VoucherStatus = "inaktiv"
	VoucherExpired            VoucherStatus = "abgelaufen"
	VoucherUsedUp             VoucherStatus = "aufgebraucht"
	VoucherMinValueNotReached VoucherStatus = "mindestwert_nicht_erreicht"
)

type VoucherValidation struct {
	Status VoucherStatus `json:"status"`
	// MinOrderValue is set for VoucherValid and VoucherMinValueNotReached.
	MinOrderValue float64 `json:"min_order_value,omitempty"`
	// Voucher is only set for VoucherValid.
	Voucher *Voucher `json:"voucher,omitempty"`
}

// ValidateVoucher checks a voucher code against an order value (validateGutschein).
// It does not reserve or redeem the voucher.
func (c *Client) ValidateVoucher(code string, orderValue float64) (*VoucherValidation, error) {
	if code == "" {
		return nil, errors.New("winestro: ValidateVoucher: code is required")
	}
	p := params{
		"gutscheincode": code,
		"warenwert":     strconv.FormatFloat(orderValue, 'f', 2, 64),
	}
	var resp struct {
		Status VoucherStatus `xml:"status"`
		Voucher
	}
	if err := c.do("validateGutschein", p, &resp); err != nil {
		return nil, err
	}
	v := &VoucherValidation{Status: resp.Status, MinOrderValue: resp.Voucher.MinOrderValue}
	if resp.Status == VoucherValid {
		v.Voucher = &resp.Voucher
	}
	return v, nil
}

type VoucherRedemption struct {
	VoucherID      int     `xml:"id_shop_gutschein" json:"voucher_id"`
	ShopID         int     `xml:"id_shop" json:"shop_id"`
	Code           string  `xml:"code" json:"code"`
	RedeemedValue  float64 `xml:"eingeloester_wert" json:"redeemed_value"`
	RemainingValue float64 `xml:"wert" json:"remaining_value"`
	RemainingUses  int     `xml:"nutzbar" json:"remaining_uses"`
	Active         bool    `xml:"gutschein_status" json:"active"`
}

// RedeemVoucher redeems a voucher (gutscheinEinloesen). value is the granted
// discount in euro: required for gift cards, optional (0) for other types.
//
// The API does not check expiry or minimum order value; use ValidateVoucher first.
// Every call redeems again, so do not retry blindly. Do not also pass the code
// to CreateOrder; add the discount as a negative CustomItemSKU item instead.
func (c *Client) RedeemVoucher(code string, value float64) (*VoucherRedemption, error) {
	if code == "" {
		return nil, errors.New("winestro: RedeemVoucher: code is required")
	}
	p := params{"gutscheincode": code}.money("gutscheinwert", value)
	var resp struct {
		Status string `xml:"status"`
		VoucherRedemption
	}
	if err := c.do("gutscheinEinloesen", p, &resp); err != nil {
		return nil, err
	}
	if resp.Status != "eingeloest" {
		return nil, fmt.Errorf("winestro: gutscheinEinloesen returned status %q", resp.Status)
	}
	return &resp.VoucherRedemption, nil
}

type NewVoucher struct {
	Name       string      // required, 1–255 characters
	Type       VoucherType // required
	Code       string      // optional, 1–20 letters or digits; generated if empty
	ValidUntil Date        // required, today or later
	ShopID     int         // the API shop (default) or AllShops
	Amount     float64     // euro, for VoucherFixedDiscount and VoucherGiftCard
	Percent    float64     // 1–100, for VoucherPercentDiscount
	// MinOrderValue must be 0 for gift cards.
	MinOrderValue float64
	// Uses defaults to 1 and must be 1 for gift cards.
	Uses int
	// ExpireOnUse must be set when Uses > 1.
	ExpireOnUse bool
}

// CreateVoucher creates an active voucher (setGutschein). An existing code yields an
// *APIError with code 21 (HTTP 409), invalid fields code 20 (HTTP 400).
//
// Every call creates a voucher. If Code is empty and the response is lost, a
// retry creates a second one, so store the returned code and ID.
func (c *Client) CreateVoucher(nv NewVoucher) (*Voucher, error) {
	if nv.Uses == 0 {
		nv.Uses = 1
	}
	p := params{
		"gutschein_name":        nv.Name,
		"gutschein_art":         string(nv.Type),
		"gutschein_gueltig_bis": nv.ValidUntil.String(),
		"gutschein_nutzbar":     strconv.Itoa(nv.Uses),
		"gutschein_verfall":     "0",
	}.
		str("gutscheincode", nv.Code).
		int("gutschein_id_shop", nv.ShopID).
		money("gutschein_betrag", nv.Amount).
		float("gutschein_prozent", nv.Percent).
		money("gutschein_ab_wert", nv.MinOrderValue)
	if nv.ExpireOnUse {
		p["gutschein_verfall"] = "1"
	}
	var resp struct {
		Status string `xml:"status"`
		Voucher
	}
	if err := c.do("setGutschein", p, &resp); err != nil {
		return nil, err
	}
	if resp.Status != "angelegt" {
		return nil, fmt.Errorf("winestro: setGutschein returned status %q", resp.Status)
	}
	return &resp.Voucher, nil
}
