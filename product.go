package winestro

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// BundleItem is one product inside a bundle (Sortiment).
type BundleItem struct {
	ProductID int      `json:"product_id"` // artikel_sort_item_id_weine
	SKU       string   `json:"sku"`        // artikel_sort_item_weinnr
	Name      string   `json:"name"`       // artikel_sort_item_name
	Quantity  *Decimal `json:"quantity"`   // artikel_sort_item_anzahl
}

func (b *BundleItem) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	r, err := readRecord(d, nil)
	if err == nil {
		*b = BundleItem{ProductID: r.number("artikel_sort_item_id_weine"), SKU: r.sku("artikel_sort_item_weinnr"),
			Name: r.text("artikel_sort_item_name"), Quantity: r.decimal("artikel_sort_item_anzahl")}
	}
	return err
}

// NamedImage is an aroma (Nuance) or an award (Auszeichnung).
type NamedImage struct {
	Name  string `json:"name"`
	Image string `json:"image"` // file name without a path
}

// ProductImage is a product picture.
type ProductImage struct {
	URL      string `json:"url"`       // artikel_bild, artikel_bild_2 …
	LargeURL string `json:"large_url"` // artikel_bild_big, artikel_bild_big_2 …
}

// Producer is the producer of a product (artikel_erzeuger*).
type Producer struct {
	ID          int    `json:"id"`
	Number      string `json:"number"`
	Name        string `json:"name"`
	Company     string `json:"company"`
	Address     string `json:"address"`
	Street      string `json:"street"`
	HouseNumber string `json:"house_number"`
	PostalCode  string `json:"postal_code"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Text        string `json:"text"`
}

// ProductGroupRef is a product group of a product, see ListProductGroups.
type ProductGroupRef struct {
	ID   int    `json:"id"`   // 0 if WINESTRO sent only the name
	Name string `json:"name"` // empty if WINESTRO sent only the ID
}

// Product is an article (Artikel). Values keep the unit WINESTRO uses, and the
// unit is in the field name: some are per litre, some per 100 ml. Nil and empty
// texts mean that WINESTRO sent nothing.
type Product struct {
	ID                     int                    `json:"id"`                       // artikel_id
	SKU                    string                 `json:"sku"`                      // artikel_nr; percent-decoded
	BaseSKU                string                 `json:"base_sku"`                 // SKU before the "+": the article without the filling
	Name                   string                 `json:"name"`                     // artikel_name
	InternalName           string                 `json:"internal_name"`            // artikel_name_intern
	Description            string                 `json:"description"`              // artikel_beschreibung
	ShopDescriptionHTML    string                 `json:"shop_description_html"`    // artikel_shopnotiz; HTML, not cleaned
	Note                   string                 `json:"note"`                     // artikel_notiz
	CategoryID             *int                   `json:"category_id"`              // artikel_typ_id; Artikelgruppe; nil for none
	CategoryName           string                 `json:"category_name"`            // artikel_typ
	CategoryDescription    string                 `json:"category_description"`     // artikel_typ_beschreibung
	SalesCategory          string                 `json:"sales_category"`           // artikel_kategorie; Verkaufskategorie, free text
	ProductGroups          []ProductGroupRef      `json:"product_groups"`           // artikel_warengruppen, artikel_warengruppen_ids
	ProductGroupCategories []ProductGroupCategory `json:"product_group_categories"` // artikel_warengruppen_kategorien
	BundleItems            []BundleItem           `json:"bundle_items"`             // artikel_sort_items
	IsSoldOut              *bool                  `json:"is_sold_out"`              // artikel_ausgetrunken
	SoldOutUntil           *Date                  `json:"sold_out_until"`           // artikel_ausgetrunken_bis
	SortOrder              *int                   `json:"sort_order"`               // artikel_sortierung
	ModifiedAt             *time.Time             `json:"winestro_modified_at"`     // artikel_last_modified; UTC

	Vintage            string       `json:"vintage"`              // artikel_jahrgang
	GrapeVariety       string       `json:"grape_variety"`        // artikel_sorte
	QualityLevel       string       `json:"quality_level"`        // artikel_qualitaet
	Taste              string       `json:"taste"`                // artikel_geschmack
	Color              string       `json:"color"`                // artikel_farbe
	Vineyard           string       `json:"vineyard"`             // artikel_lage
	Country            string       `json:"country"`              // artikel_land; text, not a code
	Region             string       `json:"region"`               // artikel_region
	Appellation        string       `json:"appellation"`          // artikel_anbaugebiet
	Soil               string       `json:"soil"`                 // artikel_boden
	Aging              string       `json:"aging"`                // artikel_ausbau
	AgingPotential     string       `json:"aging_potential"`      // artikel_lagerfaehigkeit; years, free text
	DrinkingWindow     string       `json:"drinking_window"`      // artikel_trinkreife; free text
	ServingTemperature string       `json:"serving_temperature"`  // artikel_trinktemperatur; free text
	StorageTemperature string       `json:"storage_temperature"`  // artikel_lagertemperatur; free text
	OfficialTestNumber string       `json:"official_test_number"` // artikel_apnr; Amtliche Prüfnummer
	Aromas             []NamedImage `json:"aromas"`               // artikel_nuancen_items
	Awards             []NamedImage `json:"awards"`               // artikel_auszeichnungen_items
	FoodPairings       []string     `json:"food_pairings"`        // artikel_speisen_items

	AlcoholPercent               *Decimal `json:"alcohol_percent"`               // artikel_alkohol; % vol
	ResidualSugarGramsPerLiter   *Decimal `json:"residual_sugar_g_per_l"`        // artikel_zucker
	AcidityGramsPerLiter         *Decimal `json:"acidity_g_per_l"`               // artikel_saeure
	FreeSulfurDioxideMgPerLiter  *Decimal `json:"free_sulfur_dioxide_mg_per_l"`  // artikel_frei_schwefelsaeure
	TotalSulfurDioxideMgPerLiter *Decimal `json:"total_sulfur_dioxide_mg_per_l"` // artikel_gesamt_schwefelsaeure
	HistamineMgPerLiter          *Decimal `json:"histamine_mg_per_l"`            // artikel_histamin
	GlycerolGramsPerLiter        *Decimal `json:"glycerol_g_per_l"`              // artikel_glycerin

	EnergyKJPer100ml           *Decimal `json:"energy_kj_per_100ml"`       // artikel_brennwert_joule; kilojoules, although the tag says joule
	EnergyKcalPer100ml         *Decimal `json:"energy_kcal_per_100ml"`     // artikel_brennwert
	FatGramsPer100ml           *Decimal `json:"fat_g_per_100ml"`           // artikel_fett
	SaturatedFatGramsPer100ml  *Decimal `json:"saturated_fat_g_per_100ml"` // artikel_fetts; the WINESTRO documentation wrongly says unsaturated
	CarbohydratesGramsPerLiter *Decimal `json:"carbohydrates_g_per_l"`     // artikel_kohlenhydrate
	ProteinGramsPer100ml       *Decimal `json:"protein_g_per_100ml"`       // artikel_eiweiss
	SaltGramsPerLiter          *Decimal `json:"salt_g_per_l"`              // artikel_salz
	FiberGramsPer100ml         *Decimal `json:"fiber_g_per_100ml"`         // artikel_ballast
	Vitamins                   string   `json:"vitamins"`                  // artikel_vitamine

	Ingredients       string `json:"ingredients"`         // artikel_zutaten
	Allergens         string `json:"allergens"`           // artikel_allergene
	ContainsSulfites  *bool  `json:"contains_sulfites"`   // artikel_sulfite
	BestBefore        string `json:"best_before"`         // artikel_mhd; free text
	LabelText         string `json:"label_text"`          // artikel_labeltext
	ELabelURL         string `json:"elabel_url"`          // artikel_labellink
	ExternalELabelURL string `json:"external_elabel_url"` // artikel_elabel_extern
	QRCodeURL         string `json:"qr_code_url"`         // artikel_qr

	VolumeLiters    *Decimal `json:"volume_l"`          // artikel_liter
	WeightKg        *Decimal `json:"weight_kg"`         // artikel_gewicht
	FillWeightGrams *Decimal `json:"fill_weight_g"`     // artikel_fuellgewicht; 0 is nil
	BottlesPerUnit  *int     `json:"bottles_per_unit"`  // artikel_versandzahl
	CountsAsBottles *bool    `json:"counts_as_bottles"` // artikel_flaschen_berechnung
	PackageTypeID   int      `json:"package_type_id"`   // artikel_verpackung
	PackageType     string   `json:"package_type"`      // artikel_verpackung_bezeichnung
	UnitsPerPackage *int     `json:"units_per_package"` // artikel_verpackung_inhalt; 0 is nil
	EAN             string   `json:"ean"`               // artikel_ean13
	PackageEAN      string   `json:"package_ean"`       // artikel_ean13_kiste

	Price             *Decimal `json:"price"`                // artikel_preis; EUR
	PreviousPrice     *Decimal `json:"previous_price"`       // artikel_streichpreis; EUR
	PricePerLiter     *Decimal `json:"price_per_l"`          // artikel_literpreis; EUR
	PricePerKg        *Decimal `json:"price_per_kg"`         // artikel_kilopreis; EUR; 0 is nil
	VATPercent        *Decimal `json:"vat_percent"`          // artikel_mwst
	IsUnitPriceHidden *bool    `json:"is_unit_price_hidden"` // artikel_keinliterpreis
	HasFreeShipping   *bool    `json:"has_free_shipping"`    // artikel_versandfrei

	AvailableStock     *Decimal `json:"available_stock"`      // artikel_bestand; only with IncludeStock
	ShopAvailableStock *Decimal `json:"shop_available_stock"` // artikel_bestand_webshop; only with IncludeStock
	LinkedTenantsStock *Decimal `json:"linked_tenants_stock"` // artikel_bestand_firmenverbund; only with IncludeLinkedTenants
	LowStockThreshold  *Decimal `json:"low_stock_threshold"`  // artikel_bestand_warnung_ab

	Images         []ProductImage `json:"images"`          // artikel_bild*
	ExpertiseURL   string         `json:"expertise_url"`   // artikel_expertise
	VideoURL       string         `json:"video_url"`       // artikel_videolink
	Producer       Producer       `json:"producer"`        // artikel_erzeuger*
	IsTicket       *bool          `json:"is_ticket"`       // artikel_isticket
	TicketCapacity *int           `json:"ticket_capacity"` // artikel_ticketcount
	TicketsSold    *int           `json:"tickets_sold"`    // artikel_ticketsold
	IsRoom         *bool          `json:"is_room"`         // artikel_zimmer_typ
	IsVine         *bool          `json:"is_vine"`         // artikel_weinstock

	// Warnings are the XML tags whose content could not be read.
	Warnings []string `json:"-"`
}

// productGroupCategoryRef is how categories are nested in an article:
// note the "warengruppen_" prefix of the number, unlike getWarengruppenKategorien.
type productGroupCategoryRef struct {
	ID          int    `xml:"warengruppen_kategorie_nr"`
	Name        string `xml:"warengruppe_kategorie_name"`
	Description string `xml:"warengruppe_kategorie_beschreibung"`
	Rank        int    `xml:"warengruppe_kategorie_rang"`
}

func (p *Product) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	bundle, foods := list[BundleItem]{}, list[struct {
		Name string `xml:"artikel_speisen_name"`
	}]{}
	var aromas list[struct {
		Name  string `xml:"artikel_nuancen_item_name"`
		Image string `xml:"artikel_nuancen_item_image"`
	}]
	var awards list[struct {
		Name  string `xml:"artikel_auszeichnungen_name"`
		Image string `xml:"artikel_auszeichnungen_image"`
	}]
	var groupNames list[string]
	var categories list[productGroupCategoryRef]
	r, err := readRecord(d, map[string]any{
		"artikel_sort_items":              &bundle,
		"artikel_nuancen_items":           &aromas,
		"artikel_auszeichnungen_items":    &awards,
		"artikel_speisen_items":           &foods,
		"artikel_warengruppen":            &groupNames,
		"artikel_warengruppen_kategorien": &categories,
	})
	if err != nil {
		return err
	}
	*p = Product{
		ID:                           r.number("artikel_id"),
		SKU:                          r.sku("artikel_nr"),
		Name:                         r.text("artikel_name"),
		InternalName:                 r.text("artikel_name_intern"),
		Description:                  r.text("artikel_beschreibung"),
		ShopDescriptionHTML:          strings.TrimSpace(r.m["artikel_shopnotiz"]),
		Note:                         r.text("artikel_notiz"),
		CategoryDescription:          r.text("artikel_typ_beschreibung"),
		SalesCategory:                r.text("artikel_kategorie"),
		IsSoldOut:                    r.flag("artikel_ausgetrunken"),
		SoldOutUntil:                 r.date("artikel_ausgetrunken_bis"),
		SortOrder:                    r.integer("artikel_sortierung"),
		ModifiedAt:                   r.time("artikel_last_modified"),
		Vintage:                      r.text("artikel_jahrgang"),
		GrapeVariety:                 r.text("artikel_sorte"),
		QualityLevel:                 r.text("artikel_qualitaet"),
		Taste:                        r.text("artikel_geschmack"),
		Color:                        r.text("artikel_farbe"),
		Vineyard:                     r.text("artikel_lage"),
		Country:                      r.text("artikel_land"),
		Region:                       r.text("artikel_region"),
		Appellation:                  r.text("artikel_anbaugebiet"),
		Soil:                         r.text("artikel_boden"),
		Aging:                        r.text("artikel_ausbau"),
		AgingPotential:               r.text("artikel_lagerfaehigkeit"),
		DrinkingWindow:               r.text("artikel_trinkreife"),
		ServingTemperature:           r.text("artikel_trinktemperatur"),
		StorageTemperature:           r.text("artikel_lagertemperatur"),
		OfficialTestNumber:           r.text("artikel_apnr"),
		AlcoholPercent:               r.decimal("artikel_alkohol"),
		ResidualSugarGramsPerLiter:   r.decimal("artikel_zucker"),
		AcidityGramsPerLiter:         r.decimal("artikel_saeure"),
		FreeSulfurDioxideMgPerLiter:  r.decimal("artikel_frei_schwefelsaeure"),
		TotalSulfurDioxideMgPerLiter: r.decimal("artikel_gesamt_schwefelsaeure"),
		HistamineMgPerLiter:          r.decimal("artikel_histamin"),
		GlycerolGramsPerLiter:        r.decimal("artikel_glycerin"),
		EnergyKJPer100ml:             r.decimal("artikel_brennwert_joule"),
		EnergyKcalPer100ml:           r.decimal("artikel_brennwert"),
		FatGramsPer100ml:             r.decimal("artikel_fett"),
		SaturatedFatGramsPer100ml:    r.decimal("artikel_fetts"),
		CarbohydratesGramsPerLiter:   r.decimal("artikel_kohlenhydrate"),
		ProteinGramsPer100ml:         r.decimal("artikel_eiweiss"),
		SaltGramsPerLiter:            r.decimal("artikel_salz"),
		FiberGramsPer100ml:           r.decimal("artikel_ballast"),
		Vitamins:                     r.text("artikel_vitamine"),
		Ingredients:                  r.text("artikel_zutaten"),
		Allergens:                    r.text("artikel_allergene"),
		ContainsSulfites:             r.flag("artikel_sulfite"),
		BestBefore:                   r.text("artikel_mhd"),
		LabelText:                    r.text("artikel_labeltext"),
		ELabelURL:                    r.text("artikel_labellink"),
		ExternalELabelURL:            r.text("artikel_elabel_extern"),
		QRCodeURL:                    r.text("artikel_qr"),
		VolumeLiters:                 r.decimal("artikel_liter"),
		WeightKg:                     r.decimal("artikel_gewicht"),
		FillWeightGrams:              r.maintained("artikel_fuellgewicht"),
		BottlesPerUnit:               r.integer("artikel_versandzahl"),
		CountsAsBottles:              r.flag("artikel_flaschen_berechnung"),
		PackageTypeID:                r.number("artikel_verpackung"),
		PackageType:                  r.text("artikel_verpackung_bezeichnung"),
		EAN:                          r.text("artikel_ean13"),
		PackageEAN:                   r.text("artikel_ean13_kiste"),
		Price:                        r.decimal("artikel_preis"),
		PreviousPrice:                r.decimal("artikel_streichpreis"),
		PricePerLiter:                r.decimal("artikel_literpreis"),
		PricePerKg:                   r.maintained("artikel_kilopreis"),
		VATPercent:                   r.decimal("artikel_mwst"),
		IsUnitPriceHidden:            r.flag("artikel_keinliterpreis"),
		HasFreeShipping:              r.flag("artikel_versandfrei"),
		AvailableStock:               r.decimal("artikel_bestand"),
		ShopAvailableStock:           r.decimal("artikel_bestand_webshop"),
		LinkedTenantsStock:           r.decimal("artikel_bestand_firmenverbund"),
		LowStockThreshold:            r.decimal("artikel_bestand_warnung_ab"),
		VideoURL:                     r.text("artikel_videolink"),
		IsTicket:                     r.flag("artikel_isticket"),
		TicketCapacity:               r.integer("artikel_ticketcount"),
		TicketsSold:                  r.integer("artikel_ticketsold"),
		IsRoom:                       r.flag("artikel_zimmer_typ"),
		IsVine:                       r.flag("artikel_weinstock"),
		BundleItems:                  bundle,
		Aromas:                       []NamedImage{},
		Awards:                       []NamedImage{},
		FoodPairings:                 []string{},
		Images:                       []ProductImage{},
		Producer: Producer{
			ID: r.number("artikel_erzeuger"), Number: r.text("artikel_erzeuger_nummer"), Name: r.text("artikel_erzeuger_name"),
			Company: r.text("artikel_erzeuger_firma"), Address: r.text("artikel_erzeuger_adresse"), Street: r.text("artikel_erzeuger_strasse"),
			HouseNumber: r.text("artikel_erzeuger_hnummer"), PostalCode: r.text("artikel_erzeuger_plz"), City: r.text("artikel_erzeuger_ort"),
			Country: r.text("artikel_erzeuger_land"), Text: r.text("artikel_erzeuger_text"),
		},
	}
	p.BaseSKU, _, _ = strings.Cut(p.SKU, "+")
	// WINESTRO sends -1 and the name "Keine Kategorie" for none
	if id := r.integer("artikel_typ_id"); id != nil && *id > 0 {
		p.CategoryID, p.CategoryName = id, r.text("artikel_typ")
	}
	if n := r.integer("artikel_verpackung_inhalt"); n != nil && *n != 0 {
		p.UnitsPerPackage = n
	}
	if e := r.text("artikel_expertise"); e != "0" {
		p.ExpertiseURL = e
	}
	for _, suffix := range []string{"", "_2", "_3", "_4"} {
		if i := (ProductImage{r.text("artikel_bild" + suffix), r.text("artikel_bild_big" + suffix)}); i != (ProductImage{}) {
			p.Images = append(p.Images, i)
		}
	}
	for _, a := range aromas {
		p.Aromas = append(p.Aromas, NamedImage{plain(a.Name), plain(a.Image)})
	}
	for _, a := range awards {
		p.Awards = append(p.Awards, NamedImage{plain(a.Name), plain(a.Image)})
	}
	for _, f := range foods {
		p.FoodPairings = append(p.FoodPairings, plain(f.Name))
	}
	for _, b := range bundle {
		if b.Quantity == nil {
			r.warn("artikel_sort_item_anzahl")
		}
	}
	for _, c := range categories {
		p.ProductGroupCategories = append(p.ProductGroupCategories, ProductGroupCategory(c))
	}
	p.ProductGroups = productGroupRefs(r, groupNames)
	p.Warnings = r.warnings
	return nil
}

// productGroupRefs joins the names and the IDs, which WINESTRO sends as two
// lists in the same order. If their lengths differ, only the IDs are used.
func productGroupRefs(r *record, names []string) []ProductGroupRef {
	refs := []ProductGroupRef{}
	ids := splitCSV(r.text("artikel_warengruppen_ids"))
	if len(ids) == 0 {
		for _, name := range names {
			refs = append(refs, ProductGroupRef{Name: plain(name)})
		}
		return refs
	}
	if len(ids) != len(names) {
		r.warn("artikel_warengruppen")
	}
	for i, s := range ids {
		id, err := strconv.Atoi(s)
		if err != nil {
			r.warn("artikel_warengruppen_ids")
			continue
		}
		ref := ProductGroupRef{ID: id}
		if len(ids) == len(names) {
			ref.Name = plain(names[i])
		}
		refs = append(refs, ref)
	}
	return refs
}

type ListProductsOptions struct {
	CategoryID           int    // Only products of this category (Artikelgruppe, id_grp), see ListProductCategories
	Query                string // Search term for name, description, SKU or taste
	SKU                  string // Exact, case-sensitive SKU
	IncludeStock         bool   // Return the free stock (slower)
	IncludeLinkedTenants bool   // Return the free stock of all linked tenants (slower)
}

// ListProducts returns the products of the shop (getArtikel). The filters narrow the result additively.
func (c *Client) ListProducts(ctx context.Context, opt ListProductsOptions) ([]Product, error) {
	p := newParams().
		int("id_grp", opt.CategoryID).
		str("suchstring", opt.Query).
		str("artikelnr", opt.SKU).
		boolString("bestand", opt.IncludeStock).
		boolString("firmenverbund", opt.IncludeLinkedTenants)
	var products list[Product]
	err := c.do(ctx, "getArtikel", p, &products)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	return products, nil
}

// GetProduct returns the product with the given SKU, or ErrNotFound.
func (c *Client) GetProduct(ctx context.Context, sku string, opt ListProductsOptions) (*Product, error) {
	opt.SKU = sku
	products, err := c.ListProducts(ctx, opt)
	if err != nil {
		return nil, err
	}
	for i := range products {
		if products[i].SKU == sku {
			return &products[i], nil
		}
	}
	return nil, ErrNotFound
}

// ProductCategory is an article group (Artikelgruppe), see Product.CategoryID.
type ProductCategory struct {
	ID          int    `xml:"id_grp" json:"id"`
	Name        string `xml:"grp_name" json:"name"`
	Description string `xml:"grp_beschreibung" json:"description"`
}

// ListProductCategories returns the article groups that contain products of the shop (getArtikelGruppen).
func (c *Client) ListProductCategories(ctx context.Context) ([]ProductCategory, error) {
	return fetchList[ProductCategory](ctx, c, "getArtikelGruppen", nil)
}

// ProductGroup is a merchandise group (Warengruppe), see Product.ProductGroups.
type ProductGroup struct {
	ID           int    `xml:"warengruppe_nr" json:"id"`
	Name         string `xml:"warengruppe_name" json:"name"`
	Rank         int    `xml:"warengruppe_rang" json:"rank"`
	Description  string `xml:"warengruppe_beschreibung" json:"description"`
	CategoryID   int    `xml:"warengruppe_kategorie_nr" json:"category_id"`
	CategoryName string `xml:"warengruppe_kategorie_name" json:"category_name"`
}

// ListProductGroups returns the merchandise groups used by products of the shop (getWarengruppen).
func (c *Client) ListProductGroups(ctx context.Context) ([]ProductGroup, error) {
	return fetchList[ProductGroup](ctx, c, "getWarengruppen", nil)
}

// ProductGroupCategory is a merchandise group category (Warengruppen-Kategorie).
type ProductGroupCategory struct {
	ID          int    `xml:"warengruppe_kategorie_nr" json:"id"`
	Name        string `xml:"warengruppe_kategorie_name" json:"name"`
	Description string `xml:"warengruppe_kategorie_beschreibung" json:"description"`
	Rank        int    `xml:"warengruppe_kategorie_rang" json:"rank"`
}

// ListProductGroupCategories returns the active categories of merchandise groups in use (getWarengruppenKategorien).
func (c *Client) ListProductGroupCategories(ctx context.Context) ([]ProductGroupCategory, error) {
	return fetchList[ProductGroupCategory](ctx, c, "getWarengruppenKategorien", nil)
}

// Stock is the free stock of a product: everything at the winery minus reservations and blocks.
type Stock struct {
	AvailableStock     Decimal `xml:"artikel_bestand" json:"available_stock"`
	LinkedTenantsStock Decimal `xml:"artikel_bestand_firmenverbund" json:"linked_tenants_stock"`
}

type GetStockOptions struct {
	WarehouseID          int  // Only this warehouse (lagernr); 0 for all
	IncludeReservations  bool // Take reservations into account (reservierung)
	IncludeLinkedTenants bool // Also return the stock of all linked tenants (slower)
}

// GetStock returns the stock of a product (getBestand), or ErrNotFound for an unknown SKU.
func (c *Client) GetStock(ctx context.Context, sku string, opt GetStockOptions) (*Stock, error) {
	p := newParams().set("artikelnr", sku).
		int("lagernr", opt.WarehouseID).
		boolString("reservierung", opt.IncludeReservations).
		boolString("firmenverbund", opt.IncludeLinkedTenants)
	var l list[Stock]
	if err := c.do(ctx, "getBestand", p, &l); err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, ErrNotFound
	}
	return &l[0], nil
}

// NewProduct holds the data of a wine to create with CreateProduct.
// Zero values are not sent; the API then applies its defaults (e.g. 19% VAT).
type NewProduct struct {
	SKU                        string  // artikelnr: required, unique, case-sensitive; "+" separates fillings
	Name                       string  // artikelname
	Description                string  // artikelbeschreibung, plain text
	ShopDescriptionHTML        string  // bezeichnung, extended description with HTML
	VolumeLiters               Decimal // liter
	WeightKg                   Decimal // gewicht, total weight in kg
	FillWeightGrams            Decimal // fuellgewicht
	AcidityGramsPerLiter       Decimal // saeure, g/l
	AlcoholPercent             Decimal // alkohol, % vol
	Extract                    Decimal // extrakt
	ProteinGramsPer100ml       Decimal // eiweiss, g/100ml
	EnergyKcalPer100ml         Decimal // brennwert, kcal
	ContainsSulfites           bool    // sulfite
	Allergens                  string  // allergene
	Appellation                string  // anbaugebiet
	ServingTemperature         Decimal // trinktemp, °C
	StorageTemperature         Decimal // lagertemp, °C
	Vitamins                   string  // vitamine
	Aging                      string  // ausbau
	AgingPotential             string  // lagerfaehigkeit
	DrinkingWindow             string  // trinkreife
	Soil                       string  // boden
	InitialStock               int     // bestand, initial stock
	VATPercent                 Decimal // mwst, VAT on documents
	VATRemittancePercent       Decimal // mwst_abfuhr, VAT to remit
	Vintage                    string  // jahrgang
	Vineyard                   string  // lage
	GrapeVariety               string  // sorte
	QualityLevel               string  // lese, e.g. Spätlese
	RelativeDensity            Decimal // rel_dichte
	Taste                      string  // geschmack
	OfficialTestNumber         string  // apnr
	EAN                        string  // ean13
	PackageEAN                 string  // ean13_kiste
	UnitsPerPackage            int     // std_packung, units per package
	Price                      Decimal // bruttopreis, gross price
	PriceCategoryID            int     // id_preiskategorie; defaults to the standard category
	Ingredients                string  // zutaten, comma-separated
	BestBefore                 string  // mhd
	FatGramsPer100ml           Decimal // fett, g/100ml
	SaturatedFatGramsPer100ml  Decimal // fetts, g/100ml
	CarbohydratesGramsPerLiter Decimal // kohlenhydrate, g/l
	ResidualSugarGramsPerLiter Decimal // zucker, g/l
	SaltGramsPerLiter          Decimal // salz, g/l
	FiberGramsPer100ml         Decimal // ballast
	LabelText                  string  // labeltext
}

// CreateProduct creates a wine (addWein) and returns its internal ID.
func (c *Client) CreateProduct(ctx context.Context, np NewProduct) (int, error) {
	if np.SKU == "" {
		return 0, errors.New("winestro: CreateProduct: SKU is required")
	}
	p := newParams().set("artikelnr", np.SKU).
		str("artikelname", np.Name).
		str("artikelbeschreibung", np.Description).
		str("bezeichnung", np.ShopDescriptionHTML).
		decimal("liter", np.VolumeLiters).
		decimal("gewicht", np.WeightKg).
		decimal("fuellgewicht", np.FillWeightGrams).
		decimal("saeure", np.AcidityGramsPerLiter).
		decimal("alkohol", np.AlcoholPercent).
		decimal("extrakt", np.Extract).
		decimal("eiweiss", np.ProteinGramsPer100ml).
		decimal("brennwert", np.EnergyKcalPer100ml).
		flag("sulfite", np.ContainsSulfites).
		str("allergene", np.Allergens).
		str("anbaugebiet", np.Appellation).
		decimal("trinktemp", np.ServingTemperature).
		decimal("lagertemp", np.StorageTemperature).
		str("vitamine", np.Vitamins).
		str("ausbau", np.Aging).
		str("lagerfaehigkeit", np.AgingPotential).
		str("trinkreife", np.DrinkingWindow).
		str("boden", np.Soil).
		int("bestand", np.InitialStock).
		decimal("mwst", np.VATPercent).
		decimal("mwst_abfuhr", np.VATRemittancePercent).
		str("jahrgang", np.Vintage).
		str("lage", np.Vineyard).
		str("sorte", np.GrapeVariety).
		str("lese", np.QualityLevel).
		decimal("rel_dichte", np.RelativeDensity).
		str("geschmack", np.Taste).
		str("apnr", np.OfficialTestNumber).
		str("ean13", np.EAN).
		str("ean13_kiste", np.PackageEAN).
		int("std_packung", np.UnitsPerPackage).
		money("bruttopreis", np.Price).
		int("id_preiskategorie", np.PriceCategoryID).
		str("zutaten", np.Ingredients).
		str("mhd", np.BestBefore).
		decimal("fett", np.FatGramsPer100ml).
		decimal("fetts", np.SaturatedFatGramsPer100ml).
		decimal("kohlenhydrate", np.CarbohydratesGramsPerLiter).
		decimal("zucker", np.ResidualSugarGramsPerLiter).
		decimal("salz", np.SaltGramsPerLiter).
		decimal("ballast", np.FiberGramsPer100ml).
		str("labeltext", np.LabelText)
	var resp struct {
		Status string `xml:"status"`
		ID     int    `xml:"id_weine"`
	}
	if err := c.do(ctx, "addWein", p, &resp); err != nil {
		return 0, err
	}
	if resp.Status != "ok" {
		return 0, fmt.Errorf("winestro: addWein returned status %q", resp.Status)
	}
	return resp.ID, nil
}

// GetExpertise returns the raw content (usually a PDF) of an expertise file (getExpertise).
func (c *Client) GetExpertise(ctx context.Context, id int) ([]byte, error) {
	return c.call(ctx, "getExpertise", newParams().int("id_expertise", id))
}
