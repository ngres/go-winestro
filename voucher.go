package winestro

import (
	"context"
	"encoding/xml"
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
	ID            int         `json:"id"`              // id_shop_gutschein
	ShopID        int         `json:"shop_id"`         // id_shop: AllShops or the shop's ID
	Code          string      `json:"code"`            // code
	Name          string      `json:"name"`            // name
	Type          VoucherType `json:"type"`            // art, only returned by CreateVoucher
	ValidUntil    *Date       `json:"valid_until"`     // gueltig_bis
	Value         *Decimal    `json:"value"`           // wert: discount in euro, or remaining value of a gift card
	InitialValue  *Decimal    `json:"initial_value"`   // startwert, empty for older vouchers
	Percent       *Decimal    `json:"percent"`         // prozent
	MinOrderValue *Decimal    `json:"min_order_value"` // ab_wert
	RemainingUses *int        `json:"remaining_uses"`  // nutzbar
	GiftCard      *bool       `json:"gift_card"`       // wertgutschein
	FreeShipping  *bool       `json:"free_shipping"`   // versandkosten
	ExpireOnUse   *bool       `json:"expire_on_use"`   // verfall: remaining value expires on redemption
}

func (v *Voucher) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	r, err := readRecord(d, nil)
	if err == nil {
		*v = voucher(r)
	}
	return err
}

func voucher(r *record) Voucher {
	return Voucher{
		ID:            r.number("id_shop_gutschein"),
		ShopID:        r.number("id_shop"),
		Code:          r.text("code"),
		Name:          r.text("name"),
		Type:          VoucherType(r.text("art")),
		ValidUntil:    r.date("gueltig_bis"),
		Value:         r.decimal("wert"),
		InitialValue:  r.decimal("startwert"),
		Percent:       r.decimal("prozent"),
		MinOrderValue: r.decimal("ab_wert"),
		RemainingUses: r.integer("nutzbar"),
		GiftCard:      r.flag("wertgutschein"),
		FreeShipping:  r.flag("versandkosten"),
		ExpireOnUse:   r.flag("verfall"),
	}
}

// ListVouchers returns the active vouchers with uses left that are valid
// for the shop or all shops (getGutscheine).
func (c *Client) ListVouchers(ctx context.Context) ([]Voucher, error) {
	return fetchList[Voucher](ctx, c, "getGutscheine", nil)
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
	MinOrderValue *Decimal `json:"min_order_value"`
	// Voucher is only set for VoucherValid.
	Voucher *Voucher `json:"voucher,omitempty"`
}

// ValidateVoucher checks a voucher code against an order value (validateGutschein).
// It does not reserve or redeem the voucher.
func (c *Client) ValidateVoucher(ctx context.Context, code string, orderValue Decimal) (*VoucherValidation, error) {
	if code == "" {
		return nil, errors.New("winestro: ValidateVoucher: code is required")
	}
	if orderValue == "" {
		return nil, errors.New("winestro: ValidateVoucher: order value is required")
	}
	var r record
	if err := c.do(ctx, "validateGutschein", newParams().set("gutscheincode", code).money("warenwert", orderValue), &r); err != nil {
		return nil, err
	}
	parsed := voucher(&r)
	v := &VoucherValidation{Status: VoucherStatus(r.text("status")), MinOrderValue: parsed.MinOrderValue}
	if v.Status == VoucherValid {
		v.Voucher = &parsed
	}
	return v, nil
}

type VoucherRedemption struct {
	VoucherID      int      `json:"voucher_id"`      // id_shop_gutschein
	ShopID         int      `json:"shop_id"`         // id_shop
	Code           string   `json:"code"`            // code
	RedeemedValue  *Decimal `json:"redeemed_value"`  // eingeloester_wert
	RemainingValue *Decimal `json:"remaining_value"` // wert
	RemainingUses  *int     `json:"remaining_uses"`  // nutzbar
	Active         *bool    `json:"active"`          // gutschein_status
}

// RedeemVoucher redeems a voucher (gutscheinEinloesen). value is the granted
// discount in euro: required for gift cards, optional ("") for other types.
//
// The API does not check expiry or minimum order value; use ValidateVoucher first.
// Every call redeems again, so do not retry blindly. Do not also pass the code
// to CreateOrder; add the discount as a negative CustomItemSKU item instead.
func (c *Client) RedeemVoucher(ctx context.Context, code string, value Decimal) (*VoucherRedemption, error) {
	if code == "" {
		return nil, errors.New("winestro: RedeemVoucher: code is required")
	}
	var r record
	if err := c.do(ctx, "gutscheinEinloesen", newParams().set("gutscheincode", code).money("gutscheinwert", value), &r); err != nil {
		return nil, err
	}
	if status := r.text("status"); status != "eingeloest" {
		return nil, fmt.Errorf("winestro: gutscheinEinloesen returned status %q", status)
	}
	return &VoucherRedemption{
		VoucherID:      r.number("id_shop_gutschein"),
		ShopID:         r.number("id_shop"),
		Code:           r.text("code"),
		RedeemedValue:  r.decimal("eingeloester_wert"),
		RemainingValue: r.decimal("wert"),
		RemainingUses:  r.integer("nutzbar"),
		Active:         r.flag("gutschein_status"),
	}, nil
}

type NewVoucher struct {
	Name       string      // required, 1–255 characters
	Type       VoucherType // required
	Code       string      // optional, 1–20 letters or digits; generated if empty
	ValidUntil Date        // required, today or later
	ShopID     int         // the API shop (default) or AllShops
	Amount     Decimal     // euro, for VoucherFixedDiscount and VoucherGiftCard
	Percent    Decimal     // 1–100, for VoucherPercentDiscount
	// MinOrderValue must be empty for gift cards.
	MinOrderValue Decimal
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
func (c *Client) CreateVoucher(ctx context.Context, nv NewVoucher) (*Voucher, error) {
	if nv.Uses == 0 {
		nv.Uses = 1
	}
	p := newParams().
		set("gutschein_name", nv.Name).
		set("gutschein_art", string(nv.Type)).
		set("gutschein_gueltig_bis", nv.ValidUntil.String()).
		set("gutschein_nutzbar", strconv.Itoa(nv.Uses)).
		set("gutschein_verfall", "0").
		str("gutscheincode", nv.Code).
		int("gutschein_id_shop", nv.ShopID).
		money("gutschein_betrag", nv.Amount).
		decimal("gutschein_prozent", nv.Percent).
		money("gutschein_ab_wert", nv.MinOrderValue)
	if nv.ExpireOnUse {
		p.set("gutschein_verfall", "1")
	}
	var r record
	if err := c.do(ctx, "setGutschein", p, &r); err != nil {
		return nil, err
	}
	if status := r.text("status"); status != "angelegt" {
		return nil, fmt.Errorf("winestro: setGutschein returned status %q", status)
	}
	v := voucher(&r)
	return &v, nil
}
