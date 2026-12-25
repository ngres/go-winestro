package winestro_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/nico0302/go-winestro/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAPI answers every request with status and body and records the last form.
func fakeAPI(t *testing.T, status int, body string) (*winestro.Client, *url.Values) {
	t.Helper()
	form := &url.Values{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		require.NoError(t, r.ParseForm())
		*form = r.PostForm
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return winestro.NewClientFromConfig(&winestro.Config{
		UID: 1000, User: "apiuser-1000", Code: "secret", ShopID: 1, Endpoint: srv.URL,
	}), form
}

var ctx = context.Background()

func ptr[T any](v T) *T { return &v }

const xmlHeader = `<?xml version="1.0" encoding="UTF-8"?>`

func TestRequestParams(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<items></items>`)
	products, err := c.ListProducts(ctx, winestro.ListProductsOptions{CategoryID: 5, SKU: "6+2025", IncludeStock: true})
	require.NoError(t, err)
	assert.Empty(t, products)

	assert.Equal(t, "1000", form.Get("UID"))
	assert.Equal(t, "apiuser-1000", form.Get("apiUSER"))
	assert.Equal(t, "secret", form.Get("apiCODE"))
	assert.Equal(t, "1", form.Get("apiShopID"))
	assert.Equal(t, "getArtikel", form.Get("apiACTION"))
	assert.Equal(t, "none", form.Get("encoding"))
	assert.Equal(t, "5", form.Get("id_grp"))
	assert.Equal(t, "6+2025", form.Get("artikelnr"))
	assert.Equal(t, "true", form.Get("bestand"))
	assert.False(t, form.Has("suchstring"))
	assert.False(t, form.Has("firmenverbund"))
}

func TestAPIError(t *testing.T) {
	c, _ := fakeAPI(t, 409, xmlHeader+`<fehler><id>11</id><text>Fehler: Fehlender Parameter: artikelnr. </text></fehler>`)
	_, err := c.GetStock(ctx, "", winestro.GetStockOptions{})
	var apiErr *winestro.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, 409, apiErr.StatusCode)
	assert.Equal(t, 11, apiErr.Code)
	assert.Equal(t, "Fehler: Fehlender Parameter: artikelnr.", apiErr.Message)
}

func TestErrorRoot(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<error>Keine news_id uebergeben</error>`)
	_, err := c.GetNews(ctx, 0)
	var apiErr *winestro.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "Keine news_id uebergeben", apiErr.Message)
}

func TestPHPFatalError(t *testing.T) {
	c, _ := fakeAPI(t, 200, "<br />\n<b>Fatal error</b>:  Uncaught ValueError: Path must not be empty")
	_, err := c.GetExpertise(ctx, 0)
	var apiErr *winestro.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.NotContains(t, apiErr.Error(), "Path must not be empty")
}

func TestNoContent(t *testing.T) {
	c, _ := fakeAPI(t, 204, "")
	_, err := c.GetStock(ctx, "nope", winestro.GetStockOptions{})
	assert.ErrorIs(t, err, winestro.ErrNotFound)
	_, err = c.GetOrder(ctx, 1, "")
	assert.ErrorIs(t, err, winestro.ErrNotFound)
	rooms, err := c.ListRooms(ctx)
	assert.NoError(t, err)
	assert.Empty(t, rooms)
}

func TestGetStock(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<items><item><artikel_bestand>3350</artikel_bestand><artikel_bestand_firmenverbund>3400.5</artikel_bestand_firmenverbund></item></items>`)
	s, err := c.GetStock(ctx, "6+2025", winestro.GetStockOptions{IncludeLinkedTenants: true, WarehouseID: 2})
	require.NoError(t, err)
	assert.Equal(t, winestro.Decimal("3350"), s.AvailableStock)
	assert.Equal(t, winestro.Decimal("3400.5"), s.LinkedTenantsStock)
	assert.Equal(t, "true", form.Get("firmenverbund"))
	assert.Equal(t, "2", form.Get("lagernr"))
}

func TestProductV25Fields(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<items><item>
		<artikel_id>870</artikel_id>
		<artikel_nr>6%2B2025</artikel_nr>
		<artikel_name>2025er Ros&amp;eacute; trocken</artikel_name>
		<artikel_streichpreis></artikel_streichpreis>
		<artikel_versandzahl>1</artikel_versandzahl>
		<artikel_videolink>https://example.com/v</artikel_videolink>
		<artikel_erzeuger_nummer>42</artikel_erzeuger_nummer>
		<artikel_verpackung_bezeichnung>Flasche</artikel_verpackung_bezeichnung>
		<artikel_ausgetrunken>false</artikel_ausgetrunken>
		<artikel_ausgetrunken_bis></artikel_ausgetrunken_bis>
		<artikel_brennwert_joule>318</artikel_brennwert_joule>
		<artikel_isticket>0</artikel_isticket>
		<artikel_flaschen_berechnung>1</artikel_flaschen_berechnung>
		<artikel_warengruppen><warengruppe>Webshop</warengruppe><warengruppe>Flaschenwein</warengruppe></artikel_warengruppen>
		<artikel_warengruppen_ids>1,2</artikel_warengruppen_ids>
		<artikel_warengruppen_kategorien><warengruppe_kategorie><warengruppen_kategorie_nr>1</warengruppen_kategorie_nr><warengruppe_kategorie_name>Standard</warengruppe_kategorie_name><warengruppe_kategorie_beschreibung>Default-Gruppe</warengruppe_kategorie_beschreibung><warengruppe_kategorie_rang>1</warengruppe_kategorie_rang></warengruppe_kategorie></artikel_warengruppen_kategorien>
		<artikel_last_modified>2026-12-06 11:37:52</artikel_last_modified>
	</item></items>`)
	p, err := c.GetProduct(ctx, "6+2025", winestro.ListProductsOptions{})
	require.NoError(t, err)
	assert.Equal(t, 870, p.ID)
	assert.Equal(t, "6+2025", p.SKU)
	assert.Equal(t, "2025er Rosé trocken", p.Name)
	assert.Equal(t, ptr(1), p.BottlesPerUnit)
	assert.Equal(t, "6", p.BaseSKU)
	assert.Nil(t, p.PreviousPrice)
	assert.Nil(t, p.Price)
	assert.Equal(t, ptr(false), p.IsSoldOut)
	assert.Empty(t, p.Warnings)
	assert.Equal(t, "https://example.com/v", p.VideoURL)
	assert.Equal(t, "42", p.Producer.Number)
	assert.Equal(t, "Flasche", p.PackageType)
	assert.Nil(t, p.SoldOutUntil)
	assert.Equal(t, ptr(true), p.CountsAsBottles)
	assert.Equal(t, []winestro.ProductGroupRef{{ID: 1, Name: "Webshop"}, {ID: 2, Name: "Flaschenwein"}}, p.ProductGroups)
	assert.Equal(t, []winestro.ProductGroupCategory{{ID: 1, Name: "Standard", Description: "Default-Gruppe", Rank: 1}}, p.ProductGroupCategories)
	assert.Equal(t, ptr(time.Date(2026, 12, 6, 10, 37, 52, 0, time.UTC)), p.ModifiedAt)

	_, err = c.GetProduct(ctx, "6", winestro.ListProductsOptions{})
	assert.ErrorIs(t, err, winestro.ErrNotFound)
}

func TestCatalogLists(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<items><item>
		<warengruppe_nr>2</warengruppe_nr><warengruppe_name>Flaschenwein</warengruppe_name><warengruppe_rang>3</warengruppe_rang>
		<warengruppe_beschreibung></warengruppe_beschreibung><warengruppe_kategorie_nr>1</warengruppe_kategorie_nr><warengruppe_kategorie_name>Standard</warengruppe_kategorie_name>
	</item></items>`)
	groups, err := c.ListProductGroups(ctx)
	require.NoError(t, err)
	assert.Equal(t, []winestro.ProductGroup{{ID: 2, Name: "Flaschenwein", Rank: 3, CategoryID: 1, CategoryName: "Standard"}}, groups)

	c, _ = fakeAPI(t, 200, xmlHeader+`<items><item><id_grp>1</id_grp><grp_name>Gutsweine wei&#223; und trocken</grp_name><grp_beschreibung></grp_beschreibung></item></items>`)
	types, err := c.ListProductCategories(ctx)
	require.NoError(t, err)
	assert.Equal(t, []winestro.ProductCategory{{ID: 1, Name: "Gutsweine weiß und trocken"}}, types)

	c, _ = fakeAPI(t, 200, xmlHeader+`<items><anzahl>1</anzahl><item><grp_nr>4</grp_nr><grp_name>Tour</grp_name><grp_beschreibung>x</grp_beschreibung></item></items>`)
	cgroups, err := c.ListCustomerGroups(ctx)
	require.NoError(t, err)
	assert.Equal(t, []winestro.CustomerGroup{{ID: 4, Name: "Tour", Description: "x"}}, cgroups)
}

func TestGetSettings(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<einstellungen><name>main</name><passwort>pw</passwort><bar>1</bar><rechnung>1</rechnung>
		<nachnahme_betrag>4.50</nachnahme_betrag><versandkosten>0</versandkosten><freiab>99.00</freiab><min_inland>6</min_inland>
		<lieferarten></lieferarten><firma>Weingut Test</firma>
		<lieferarten_items><lieferarten_item><lieferarten_item_id></lieferarten_item_id>></lieferarten_item></lieferarten_items>
		<alle_lieferarten>a:1:{i:3;s:14:"Selbstabholung";}</alle_lieferarten>
		<alle_lieferarten_items><alle_lieferarten_item><alle_lieferarten_item_id>3</alle_lieferarten_item_id><alle_lieferarten_item_name>Selbstabholung</alle_lieferarten_item_name></alle_lieferarten_item></alle_lieferarten_items>
		<paypal_aktiv>1</paypal_aktiv><paypal_pass>topsecret</paypal_pass>
		<aktiv6>1</aktiv6><sechs>5.90</sechs><zwoelf>8.90</zwoelf><vk_eu>1</vk_eu><sechs_eu>19.00</sechs_eu><aktiv6_eu>1</aktiv6_eu>
		<pauschal_vk_ww>0.00</pauschal_vk_ww><vk_ww>0</vk_ww>
		<bestandsgenau>2.00</bestandsgenau><land>DE</land>
		<allegruppen>-1,1,2</allegruppen><unique_warengruppen>Webshop,Sekt</unique_warengruppen></einstellungen>`)
	s, err := c.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Weingut Test", s.Company)
	assert.True(t, s.Cash)
	assert.True(t, s.Invoice)
	assert.False(t, s.Prepayment)
	assert.Equal(t, ptr(winestro.Decimal("4.50")), s.CashOnDeliveryFee)
	assert.Equal(t, ptr(winestro.Decimal("99.00")), s.FreeShippingFrom)
	assert.Equal(t, 6, s.MinQuantityDomestic)
	assert.Empty(t, s.AllowedShippingMethods)
	assert.Equal(t, []winestro.ShippingMethod{{ID: 3, Name: "Selbstabholung"}}, s.ShippingMethods)
	assert.Equal(t, winestro.PackageRate{Cost: ptr(winestro.Decimal("5.90")), Active: true}, s.Domestic.Packages[6])
	assert.Equal(t, winestro.PackageRate{Cost: ptr(winestro.Decimal("8.90"))}, s.Domestic.Packages[12])
	assert.True(t, s.EU.Enabled)
	assert.Equal(t, ptr(winestro.Decimal("19.00")), s.EU.Packages[6].Cost)
	assert.False(t, s.Worldwide.Enabled)
	assert.Equal(t, winestro.StockCheckOnPurchaseWarn, s.StockCheckMode)
	assert.Equal(t, []int{-1, 1, 2}, s.ProductCategoryIDs)
	assert.Equal(t, []string{"Webshop", "Sekt"}, s.ProductGroupNames)
	assert.Equal(t, "topsecret", s.PayPalPassword)

	j, err := json.Marshal(s)
	require.NoError(t, err)
	assert.NotContains(t, string(j), "topsecret")
	assert.NotContains(t, string(j), `"pw"`)
}

func TestCreateOrder(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<auftrag><status>ok</status><nr>4711</nr></auftrag>`)
	discount, tax := winestro.Decimal("-10"), winestro.Decimal("19")
	nr, err := c.CreateOrder(ctx, winestro.NewOrder{
		Billing: winestro.Address{Salutation: winestro.SalutationMrs, FirstName: "Erika", LastName: "Muster",
			Street: "Weg", HouseNumber: "1", ZIP: "12345", City: "Stadt", Country: "DE"},
		Shipping:     &winestro.Address{FirstName: "Max", LastName: "Muster", Country: "AT"},
		Email:        "erika@example.com",
		Birthday:     winestro.NewDate(1980, time.March, 4),
		PaymentType:  4,
		ShippingCost: "5.9",
		SuppressMail: true,
		Items: []winestro.NewOrderItem{
			{SKU: "6+2025", Quantity: 6},
			{SKU: winestro.CustomItemSKU, Quantity: 1, Name: "Gutschein ABC", Price: &discount, TaxRate: &tax},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(4711), nr)

	want := map[string]string{
		"apiACTION": "newOrder", "anrede": "1", "name": "Erika", "nname": "Muster", "land": "DE",
		"l_vorname": "Max", "l_land": "AT", "email": "erika@example.com", "geburtstag": "1980-03-04",
		"zahlungsart": "4", "versandkosten": "5.90", "keine_mail": "keine_mail", "positionen": "2",
		"wein_id1": "6+2025", "wein_anzahl1": "6",
		"wein_id2": "-2", "wein_anzahl2": "1", "artikel_sonderposten2": "Gutschein ABC",
		"artikel_sonderpreis2": "-10.00", "artikel_steuersatz2": "19.00",
	}
	for k, v := range want {
		assert.Equal(t, v, form.Get(k), k)
	}
	for _, k := range []string{"gutscheincode", "sendDoi", "zimmer_auftrag", "artikel_sonderpreis1", "l_firma"} {
		assert.False(t, form.Has(k), k)
	}

	_, err = c.CreateOrder(ctx, winestro.NewOrder{})
	assert.Error(t, err)
}

func TestGetOrder(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<items><item>
		<auftrag_status>bearbeitung</auftrag_status><auftrag_datum>2026-12-01 08:15:00</auftrag_datum>
		<auftrag_versandlink>https://track.example/1</auftrag_versandlink><auftrag_bezahlt>unbezahlt</auftrag_bezahlt>
		<auftrag_betrag>59.40</auftrag_betrag><auftrag_rechnung_betrag></auftrag_rechnung_betrag>
		<auftrag_kunde_name>Erika</auftrag_kunde_name><auftrag_kunde_firma>Muster &amp;amp; Co</auftrag_kunde_firma><auftrag_widerruf_status>0</auftrag_widerruf_status>
		<auftrag_widerruf_in_frist></auftrag_widerruf_in_frist><auftrag_rechnungsnummer>0</auftrag_rechnungsnummer>
		<auftrag_positionen>
			<item><artikel_rang>1</artikel_rang><artikel_anzahl>6</artikel_anzahl><artikel_name>Rosé</artikel_name><artikel_nr>6%2B2025</artikel_nr></item>
			<item><artikel_rang>2</artikel_rang><artikel_anzahl>1.5</artikel_anzahl><artikel_name>Fass</artikel_name><artikel_nr>7+2025</artikel_nr></item>
			<item><artikel_rang>9</artikel_rang><artikel_anzahl>1</artikel_anzahl><artikel_name>Rabatt</artikel_name><artikel_nr>SP</artikel_nr></item>
		</auftrag_positionen>
	</item></items>`)
	o, err := c.GetOrder(ctx, 4711, "erika@example.com")
	require.NoError(t, err)
	assert.Equal(t, "4711", form.Get("auftragnummer"))
	assert.Equal(t, "erika@example.com", form.Get("email"))
	assert.Equal(t, winestro.Order{
		OrderNumber: 4711, ProcessingStatus: winestro.OrderInProgress, OrderDate: ptr(winestro.NewDate(2026, 12, 1)),
		TrackingURL: "https://track.example/1", IsPaid: ptr(false), OrderAmount: ptr(winestro.Decimal("59.40")),
		FirstName: "Erika", Company: "Muster & Co", IsWithdrawn: ptr(false),
		Items: []winestro.OrderItem{
			{Rank: 1, SKU: "6+2025", Name: "Rosé", Quantity: ptr(winestro.Decimal("6"))},
			{Rank: 2, SKU: "7+2025", Name: "Fass", Quantity: ptr(winestro.Decimal("1.5"))},
			{Rank: 9, IsCustom: true, Name: "Rabatt", Quantity: ptr(winestro.Decimal("1"))},
		},
	}, *o)
}

// A bad field becomes nil and a warning, never 0 and never an error.
func TestUnreadableFields(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<items><item><auftrag_status>geheim</auftrag_status><auftrag_datum>gestern</auftrag_datum>
		<auftrag_bezahlt>vielleicht</auftrag_bezahlt><auftrag_betrag>1.234,50</auftrag_betrag></item></items>`)
	o, err := c.GetOrder(ctx, 1, "")
	require.NoError(t, err)
	assert.Equal(t, winestro.Order{OrderNumber: 1, ProcessingStatus: winestro.OrderUnknown, Items: []winestro.OrderItem{},
		Warnings: []string{"auftrag_datum", "auftrag_betrag", "auftrag_status", "auftrag_bezahlt"}}, *o)

	c, _ = fakeAPI(t, 200, xmlHeader+`<items><item><artikel_nr>1</artikel_nr><artikel_fett>&lt;1</artikel_fett><artikel_typ_id>-1</artikel_typ_id>
		<artikel_typ>Keine Kategorie</artikel_typ><artikel_last_modified></artikel_last_modified><artikel_sulfite></artikel_sulfite>
		<artikel_kilopreis>0.00</artikel_kilopreis><artikel_eiweiss>0</artikel_eiweiss><artikel_versandzahl></artikel_versandzahl></item></items>`)
	ps, err := c.ListProducts(ctx, winestro.ListProductsOptions{})
	require.NoError(t, err)
	require.Len(t, ps, 1)
	p := ps[0]
	assert.Equal(t, []string{"artikel_fett"}, p.Warnings)
	assert.Nil(t, p.FatGramsPer100ml)
	assert.Nil(t, p.CategoryID)
	assert.Empty(t, p.CategoryName)
	assert.Nil(t, p.ModifiedAt)
	assert.Nil(t, p.ContainsSulfites)
	assert.Nil(t, p.PricePerKg)
	assert.Nil(t, p.BottlesPerUnit)
	assert.Equal(t, ptr(winestro.Decimal("0")), p.ProteinGramsPer100ml)
	j, err := json.Marshal(p)
	require.NoError(t, err)
	assert.Contains(t, string(j), `"protein_g_per_100ml":"0"`)
	assert.Contains(t, string(j), `"price":null`)
	assert.Contains(t, string(j), `"awards":[]`)
}

func TestListCustomers(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<items><item><adr_id>12</adr_id><adr_nr>90417</adr_nr><adr_vorname>Erika</adr_vorname><adr_nachname>Muster</adr_nachname>
		<adr_plz>01234</adr_plz><adr_anrede>Liebe Frau,</adr_anrede><adr_anredenart>1</adr_anredenart><adr_kunden_mwst>1</adr_kunden_mwst>
		<adr_rabatt>5.00</adr_rabatt><adr_newsletter_aktiv>0</adr_newsletter_aktiv><adr_id_preiskategorie></adr_id_preiskategorie></item>
		<item><adr_id>13</adr_id><adr_nr>K-1</adr_nr><adr_kunden_mwst>9</adr_kunden_mwst></item></items>`)
	cs, err := c.ListCustomers(ctx, winestro.ListCustomersOptions{GroupID: 4})
	require.NoError(t, err)
	assert.Equal(t, "4", form.Get("id_grp"))
	require.Len(t, cs, 2)
	assert.Equal(t, int64(90417), cs[0].CustomerNumber)
	assert.Equal(t, "01234", cs[0].PostalCode)
	assert.Equal(t, ptr(winestro.TaxPrivate), cs[0].TaxType)
	assert.Equal(t, ptr(false), cs[0].NewsletterFlag)
	assert.Nil(t, cs[0].PriceCategoryID)
	assert.Equal(t, "Liebe Frau Muster", cs[0].FullSalutation())
	assert.Empty(t, cs[0].Warnings)
	assert.Equal(t, int64(0), cs[1].CustomerNumber)
	assert.Nil(t, cs[1].TaxType)
	assert.Equal(t, []string{"adr_nr", "adr_kunden_mwst"}, cs[1].Warnings)
}

func TestUpdateOrder(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<auftrag><status>ok</status></auftrag>`)
	require.NoError(t, c.UpdateOrderStatus(ctx, 4711, winestro.OrderCompleted))
	assert.Equal(t, "0", form.Get("auftrag_status_art"))
	assert.Equal(t, "2", form.Get("auftrag_status"))

	require.NoError(t, c.UpdateOrderWithdrawal(ctx, 4711, winestro.OrderWithdrawal{Withdrawn: true, SendMail: true, IP: "192.0.2.1"}))
	assert.Equal(t, "1", form.Get("auftrag_status_art"))
	assert.Equal(t, "1", form.Get("auftrag_status"))
	assert.Equal(t, "1", form.Get("send_widerruf_mail"))
	assert.Equal(t, "192.0.2.1", form.Get("widerruf_ip"))
}

func TestVouchers(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<gutscheine><gutschein><id_shop_gutschein>7</id_shop_gutschein><id_shop>-2</id_shop>
		<name>Test</name><gueltig_bis>2027-12-31</gueltig_bis><wert>10.00</wert><startwert></startwert><prozent>0</prozent>
		<code>ABC</code><ab_wert>50</ab_wert><nutzbar>3</nutzbar><wertgutschein>0</wertgutschein><versandkosten>0</versandkosten><verfall>1</verfall>
	</gutschein></gutscheine>`)
	vs, err := c.ListVouchers(ctx)
	require.NoError(t, err)
	require.Len(t, vs, 1)
	assert.Equal(t, winestro.AllShops, vs[0].ShopID)
	assert.Equal(t, ptr(winestro.NewDate(2027, time.December, 31)), vs[0].ValidUntil)
	assert.Equal(t, ptr(winestro.Decimal("10.00")), vs[0].Value)
	assert.Nil(t, vs[0].InitialValue)
	assert.Equal(t, ptr(3), vs[0].RemainingUses)
	assert.Equal(t, ptr(true), vs[0].ExpireOnUse)

	c, form := fakeAPI(t, 200, xmlHeader+`<gutschein_pruefung><status>mindestwert_nicht_erreicht</status><ab_wert>50.00</ab_wert></gutschein_pruefung>`)
	v, err := c.ValidateVoucher(ctx, "ABC", "20")
	require.NoError(t, err)
	assert.Equal(t, "20.00", form.Get("warenwert"))
	assert.Equal(t, winestro.VoucherMinValueNotReached, v.Status)
	assert.Equal(t, ptr(winestro.Decimal("50.00")), v.MinOrderValue)
	assert.Nil(t, v.Voucher)

	c, _ = fakeAPI(t, 200, xmlHeader+`<gutschein_pruefung><status>gueltig</status><id_shop_gutschein>7</id_shop_gutschein><code>ABC</code><wert>10.00</wert><ab_wert>0</ab_wert></gutschein_pruefung>`)
	v, err = c.ValidateVoucher(ctx, "ABC", "60")
	require.NoError(t, err)
	assert.Equal(t, winestro.VoucherValid, v.Status)
	require.NotNil(t, v.Voucher)
	assert.Equal(t, 7, v.Voucher.ID)

	c, form = fakeAPI(t, 200, xmlHeader+`<gutschein_einloesung><status>eingeloest</status><id_shop_gutschein>7</id_shop_gutschein><id_shop>1</id_shop>
		<code>ABC</code><eingeloester_wert>10.00</eingeloester_wert><wert>15.00</wert><nutzbar>1</nutzbar><gutschein_status>1</gutschein_status></gutschein_einloesung>`)
	r, err := c.RedeemVoucher(ctx, "ABC", "10")
	require.NoError(t, err)
	assert.Equal(t, "10.00", form.Get("gutscheinwert"))
	assert.Equal(t, winestro.VoucherRedemption{VoucherID: 7, ShopID: 1, Code: "ABC", RedeemedValue: ptr(winestro.Decimal("10.00")), RemainingValue: ptr(winestro.Decimal("15.00")), RemainingUses: ptr(1), Active: ptr(true)}, *r)

	c, form = fakeAPI(t, 200, xmlHeader+`<gutschein_anlage><status>angelegt</status><id_shop_gutschein>8</id_shop_gutschein><code>X7Y8Z9AB</code><art>rabatt_euro</art><wert>10.00</wert></gutschein_anlage>`)
	nv, err := c.CreateVoucher(ctx, winestro.NewVoucher{Name: "Test", Type: winestro.VoucherFixedDiscount, Amount: "10", ValidUntil: winestro.NewDate(2027, time.December, 31)})
	require.NoError(t, err)
	assert.Equal(t, "X7Y8Z9AB", nv.Code)
	assert.Equal(t, winestro.VoucherFixedDiscount, nv.Type)
	assert.Equal(t, "rabatt_euro", form.Get("gutschein_art"))
	assert.Equal(t, "10.00", form.Get("gutschein_betrag"))
	assert.Equal(t, "2027-12-31", form.Get("gutschein_gueltig_bis"))
	assert.Equal(t, "1", form.Get("gutschein_nutzbar"))
	assert.Equal(t, "0", form.Get("gutschein_verfall"))
	assert.False(t, form.Has("gutscheincode"))

	c, _ = fakeAPI(t, 409, xmlHeader+`<fehler><id>21</id><text>Code existiert bereits</text></fehler>`)
	_, err = c.CreateVoucher(ctx, winestro.NewVoucher{Name: "Test", Code: "ABC"})
	var apiErr *winestro.APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 21, apiErr.Code)
}

func TestRoomsAndNews(t *testing.T) {
	c, _ := fakeAPI(t, 200, xmlHeader+`<items><item><zimmer_nr>Z1</zimmer_nr><zimmer_id>3</zimmer_id><zimmer_betten>2</zimmer_betten>
		<zimmer_personen>3</zimmer_personen><zimmer_bezeichnung>Doppelzimmer</zimmer_bezeichnung><zimmer_beschreibung></zimmer_beschreibung>
		<preise><preis><preis_name>Nacht</preis_name><preis_wert>89.5</preis_wert></preis></preise></item></items>`)
	rooms, err := c.ListRooms(ctx)
	require.NoError(t, err)
	assert.Equal(t, []winestro.Room{{Number: "Z1", ID: 3, Beds: 2, MaxGuests: 3, Name: "Doppelzimmer",
		Prices: []winestro.RoomPrice{{Name: "Nacht", Value: "89.5"}}}}, rooms)

	c, _ = fakeAPI(t, 200, xmlHeader+`<items><item><buchung_nummer>4711</buchung_nummer><buchung_status>2</buchung_status><buchung_start>2027-01-01</buchung_start><buchung_ende>2027-01-03</buchung_ende></item></items>`)
	bookings, err := c.ListRoomBookings(ctx, "Z1")
	require.NoError(t, err)
	assert.Equal(t, []winestro.RoomBooking{{OrderNumber: 4711, Status: winestro.BookingConfirmed,
		Start: winestro.NewDate(2027, 1, 1), End: winestro.NewDate(2027, 1, 3)}}, bookings)

	c, form := fakeAPI(t, 200, xmlHeader+`<items><item><news_id>5</news_id><titel>Hoffest</titel><datum>2027-06-01</datum><inhalt>&lt;p&gt;Hi&lt;/p&gt;</inhalt></item></items>`)
	news, err := c.ListNews(ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, "10", form.Get("news_count"))
	assert.Equal(t, "<p>Hi</p>", news[0].Content)
	n, err := c.GetNews(ctx, 5)
	require.NoError(t, err)
	assert.Equal(t, "Hoffest", n.Title)

	c, _ = fakeAPI(t, 200, xmlHeader+`<news><news_id>6</news_id><titel>Direkt</titel></news>`)
	n, err = c.GetNews(ctx, 6)
	require.NoError(t, err)
	assert.Equal(t, 6, n.ID)
}

func TestCreateProduct(t *testing.T) {
	c, form := fakeAPI(t, 200, xmlHeader+`<wein><status>ok</status><id_weine>901</id_weine></wein>`)
	id, err := c.CreateProduct(ctx, winestro.NewProduct{SKU: "7+2026", Name: "Riesling", AlcoholPercent: "12.5", Price: "9.9", SaturatedFatGramsPer100ml: "0.1", ContainsSulfites: true})
	require.NoError(t, err)
	assert.Equal(t, 901, id)
	assert.Equal(t, "7+2026", form.Get("artikelnr"))
	assert.Equal(t, "12.5", form.Get("alkohol"))
	assert.Equal(t, "0.1", form.Get("fetts"))
	assert.Equal(t, "9.90", form.Get("bruttopreis"))
	assert.Equal(t, "1", form.Get("sulfite"))
	assert.False(t, form.Has("mwst"))
}
