package winestro

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"net/url"
	"time"
)

type BundleItem struct {
	ProductID int     `xml:"artikel_sort_item_id_weine" json:"product_id,omitempty"`
	SKU       string  `xml:"artikel_sort_item_weinnr" json:"sku"`
	Name      string  `xml:"artikel_sort_item_name" json:"name,omitempty"`
	Quantity  float32 `xml:"artikel_sort_item_anzahl" json:"quantity"`
}

type ProductNuance struct {
	Name  string `xml:"artikel_nuancen_item_name" json:"name"`
	Image string `xml:"artikel_nuancen_item_image" json:"image,omitempty"`
}

type ProductAward struct {
	Name  string `xml:"artikel_auszeichnungen_name" json:"name"`
	Image string `xml:"artikel_auszeichnungen_image" json:"image,omitempty"`
}

type ProductFoodPairing struct {
	Name string `xml:"artikel_speisen_name" json:"name"`
}

type Product struct {
	ID                     int                    `xml:"artikel_id" json:"id,omitempty"`
	SKU                    string                 `xml:"artikel_nr" json:"sku"`
	Name                   string                 `xml:"artikel_name" json:"name"`
	InternalName           string                 `xml:"artikel_name_intern" json:"internal_name,omitempty"`
	Description            string                 `xml:"artikel_beschreibung" json:"description,omitempty"`
	ShopNote               string                 `xml:"artikel_shopnotiz" json:"shop_note,omitempty"`
	Note                   string                 `xml:"artikel_notiz" json:"note,omitempty"`
	Vintage                string                 `xml:"artikel_jahrgang" json:"vintage,omitempty"`
	Variety                string                 `xml:"artikel_sorte" json:"variety,omitempty"`
	Quality                string                 `xml:"artikel_qualitaet" json:"quality,omitempty"`
	Taste                  string                 `xml:"artikel_geschmack" json:"taste,omitempty"`
	Sugar                  string                 `xml:"artikel_zucker" json:"sugar,omitempty"`
	Alcohol                string                 `xml:"artikel_alkohol" json:"alcohol,omitempty"`
	Acid                   string                 `xml:"artikel_saeure" json:"acid,omitempty"`
	VolumeLiter            float32                `xml:"artikel_liter" json:"volume_liter,omitempty"`
	WeightKg               float32                `xml:"artikel_gewicht" json:"weight,omitempty"`
	Sulfites               bool                   `xml:"artikel_sulfite" json:"sulfites,omitempty"`
	Allergens              string                 `xml:"artikel_allergene" json:"allergens,omitempty"`
	Image                  string                 `xml:"artikel_bild" json:"image,omitempty"`
	ImageLarge             string                 `xml:"artikel_bild_big" json:"image_large,omitempty"`
	Image2                 string                 `xml:"artikel_bild_2" json:"image_2,omitempty"`
	Image2Large            string                 `xml:"artikel_bild_big_2" json:"image_2_large,omitempty"`
	Image3                 string                 `xml:"artikel_bild_3" json:"image_3,omitempty"`
	Image3Large            string                 `xml:"artikel_bild_big_3" json:"image_3_large,omitempty"`
	Image4                 string                 `xml:"artikel_bild_4" json:"image_4,omitempty"`
	Image4Large            string                 `xml:"artikel_bild_big_4" json:"image_4_large,omitempty"`
	ShippingQuantity       int                    `xml:"artikel_versandzahl" json:"shipping_quantity,omitempty"`
	BundleItems            []BundleItem           `xml:"artikel_sort_items>artikel_sort_item" json:"bundle_items,omitempty"`
	Price                  float32                `xml:"artikel_preis" json:"price,omitempty"`
	StrikePrice            float32                `xml:"artikel_streichpreis" json:"strike_price,omitempty"`
	PriceLiter             float32                `xml:"artikel_literpreis" json:"price_liter,omitempty"`
	VAT                    float32                `xml:"artikel_mwst" json:"vat,omitempty"`
	Calories               string                 `xml:"artikel_brennwert" json:"calories,omitempty"`
	CaloriesJoule          string                 `xml:"artikel_brennwert_joule" json:"calories_joule,omitempty"`
	Protein                string                 `xml:"artikel_eiweiss" json:"protein,omitempty"`
	FreeShipping           bool                   `xml:"artikel_versandfrei" json:"free_shipping,omitempty"`
	HidePriceLiter         bool                   `xml:"artikel_keinliterpreis" json:"hide_price_liter,omitempty"`
	FillWeightGram         int                    `xml:"artikel_fuellgewicht" json:"fill_weight_gram,omitempty"`
	PriceKg                float32                `xml:"artikel_kilopreis" json:"price_kg,omitempty"`
	OutOfStock             bool                   `xml:"artikel_ausgetrunken" json:"out_of_stock,omitempty"`
	OutOfStockUntil        Date                   `xml:"artikel_ausgetrunken_bis" json:"out_of_stock_until"`
	APNR                   string                 `xml:"artikel_apnr" json:"apnr,omitempty"`
	Vineyard               string                 `xml:"artikel_lage" json:"vineyard,omitempty"`
	Expertise              string                 `xml:"artikel_expertise" json:"expertise,omitempty"`
	TypeName               string                 `xml:"artikel_typ" json:"type_name,omitempty"`
	TypeID                 int                    `xml:"artikel_typ_id" json:"type_id,omitempty"`
	TypeDescription        string                 `xml:"artikel_typ_beschreibung" json:"type_description,omitempty"`
	Color                  string                 `xml:"artikel_farbe" json:"color,omitempty"`
	DrinkTemperature       string                 `xml:"artikel_trinktemperatur" json:"drink_temperature,omitempty"`
	StorageTemperature     string                 `xml:"artikel_lagertemperatur" json:"storage_temperature,omitempty"`
	Elaboration            string                 `xml:"artikel_ausbau" json:"elaboration,omitempty"`
	Soil                   string                 `xml:"artikel_boden" json:"soil,omitempty"`
	StorableYears          string                 `xml:"artikel_lagerfaehigkeit" json:"storable_years,omitempty"`
	DrinkingMaturity       string                 `xml:"artikel_trinkreife" json:"drinking_maturity,omitempty"`
	VideoURL               string                 `xml:"artikel_videolink" json:"video_url,omitempty"`
	Country                string                 `xml:"artikel_land" json:"country,omitempty"`
	Region                 string                 `xml:"artikel_region" json:"region,omitempty"`
	Appellation            string                 `xml:"artikel_anbaugebiet" json:"appellation,omitempty"`
	StockWarningLevel      int                    `xml:"artikel_bestand_warnung_ab" json:"stock_warning_level,omitempty"`
	ProducerID             int                    `xml:"artikel_erzeuger" json:"producer_id,omitempty"`
	ProducerName           string                 `xml:"artikel_erzeuger_name" json:"producer_name,omitempty"`
	ProducerNumber         string                 `xml:"artikel_erzeuger_nummer" json:"producer_number,omitempty"`
	ProducerText           string                 `xml:"artikel_erzeuger_text" json:"producer_text,omitempty"`
	ProducerCompany        string                 `xml:"artikel_erzeuger_firma" json:"producer_company,omitempty"`
	ProducerAddress        string                 `xml:"artikel_erzeuger_adresse" json:"producer_address,omitempty"`
	ProducerStreet         string                 `xml:"artikel_erzeuger_strasse" json:"producer_street,omitempty"`
	ProducerHouseNumber    string                 `xml:"artikel_erzeuger_hnummer" json:"producer_house_number,omitempty"`
	ProducerZIP            string                 `xml:"artikel_erzeuger_plz" json:"producer_zip,omitempty"`
	ProducerCity           string                 `xml:"artikel_erzeuger_ort" json:"producer_city,omitempty"`
	ProducerCountry        string                 `xml:"artikel_erzeuger_land" json:"producer_country,omitempty"`
	Category               string                 `xml:"artikel_kategorie" json:"category,omitempty"`
	PackagingID            int                    `xml:"artikel_verpackung" json:"packaging_id,omitempty"`
	PackagingName          string                 `xml:"artikel_verpackung_bezeichnung" json:"packaging_name,omitempty"`
	PackagingQuantity      int                    `xml:"artikel_verpackung_inhalt" json:"packaging_quantity,omitempty"`
	EAN13                  string                 `xml:"artikel_ean13" json:"ean13,omitempty"`
	EAN13Packaging         string                 `xml:"artikel_ean13_kiste" json:"ean13_packaging,omitempty"`
	Ingredients            string                 `xml:"artikel_zutaten" json:"ingredients,omitempty"`
	BestByDate             string                 `xml:"artikel_mhd" json:"best_by_date,omitempty"`
	Fat                    string                 `xml:"artikel_fett" json:"fat,omitempty"`
	UnsaturatedFat         string                 `xml:"artikel_fetts" json:"unsaturated_fat,omitempty"`
	Carbohydrates          string                 `xml:"artikel_kohlenhydrate" json:"carbohydrates,omitempty"`
	Salt                   string                 `xml:"artikel_salz" json:"salt,omitempty"`
	Fibre                  string                 `xml:"artikel_ballast" json:"fibre,omitempty"`
	Vitamins               string                 `xml:"artikel_vitamine" json:"vitamins,omitempty"`
	SulfuricAcids          string                 `xml:"artikel_gesamt_schwefelsaeure" json:"sulfuric_acids,omitempty"`
	FreeSulfuricAcids      string                 `xml:"artikel_frei_schwefelsaeure" json:"free_sulfuric_acids,omitempty"`
	Histamine              string                 `xml:"artikel_histamin" json:"histamine,omitempty"`
	Glycerin               string                 `xml:"artikel_glycerin" json:"glycerin,omitempty"`
	ELabelText             string                 `xml:"artikel_labeltext" json:"elabel_text,omitempty"`
	ELabelURL              string                 `xml:"artikel_labellink" json:"elabel_url,omitempty"`
	ELabelExternalURL      string                 `xml:"artikel_elabel_extern" json:"elabel_external_url,omitempty"`
	QRCodeURL              string                 `xml:"artikel_qr" json:"qr_code_url,omitempty"`
	ProductGroups          []string               `xml:"artikel_warengruppen>warengruppe" json:"product_groups,omitempty"`
	ProductGroupIDs        []int                  `xml:"-" json:"product_group_ids,omitempty"`
	ProductGroupCategories []ProductGroupCategory `xml:"-" json:"product_group_categories,omitempty"`
	Stock                  float32                `xml:"artikel_bestand" json:"stock,omitempty"`
	CompanyStock           float32                `xml:"artikel_bestand_firmenverbund" json:"company_stock,omitempty"`
	WebshopStock           float32                `xml:"artikel_bestand_webshop" json:"webshop_stock,omitempty"`
	CountBottles           bool                   `xml:"artikel_flaschen_berechnung" json:"count_bottles,omitempty"`
	IsTicket               bool                   `xml:"artikel_isticket" json:"is_ticket,omitempty"`
	TicketCount            int                    `xml:"artikel_ticketcount" json:"ticket_count,omitempty"`
	TicketsSold            int                    `xml:"artikel_ticketsold" json:"tickets_sold,omitempty"`
	IsRoom                 bool                   `xml:"artikel_zimmer_typ" json:"is_room,omitempty"`
	IsVine                 bool                   `xml:"artikel_weinstock" json:"is_vine,omitempty"`
	SortOrder              int                    `xml:"artikel_sortierung" json:"sort_order,omitempty"`
	LastModifiedDate       time.Time              `xml:"-" json:"last_modified_date,omitempty"`
	NuanceItems            []ProductNuance        `xml:"artikel_nuancen_items>artikel_nuancen_item" json:"nuance_items,omitempty"`
	AwardItems             []ProductAward         `xml:"artikel_auszeichnungen_items>artikel_auszeichnungen_item" json:"award_items,omitempty"`
	FoodPairingItems       []ProductFoodPairing   `xml:"artikel_speisen_items>artikel_speisen_item" json:"food_pairing_items,omitempty"`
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
	type productAlias Product
	var v struct {
		productAlias
		LastModifiedDate       timestamp                 `xml:"artikel_last_modified"`
		ProductGroupIDs        string                    `xml:"artikel_warengruppen_ids"`
		ProductGroupCategories []productGroupCategoryRef `xml:"artikel_warengruppen_kategorien>warengruppe_kategorie"`
	}
	err := d.DecodeElement(&v, &start)
	if err != nil {
		return err
	}

	v.productAlias.SKU, err = url.QueryUnescape(v.productAlias.SKU)
	if err != nil {
		return err
	}

	for _, s := range []*string{
		&v.productAlias.Name,
		&v.productAlias.InternalName,
		&v.productAlias.Fat,
		&v.productAlias.UnsaturatedFat,
		&v.productAlias.Carbohydrates,
		&v.productAlias.Salt,
		&v.productAlias.Fibre,
		&v.productAlias.Vitamins,
		&v.productAlias.SulfuricAcids,
		&v.productAlias.FreeSulfuricAcids,
		&v.productAlias.Histamine,
		&v.productAlias.Glycerin,
		&v.productAlias.Protein,
		&v.productAlias.Calories,
		&v.productAlias.CaloriesJoule,
	} {
		*s = html.UnescapeString(*s)
	}
	for i := range v.productAlias.BundleItems {
		v.productAlias.BundleItems[i].Name = html.UnescapeString(v.productAlias.BundleItems[i].Name)
	}

	*p = Product(v.productAlias)
	p.LastModifiedDate = time.Time(v.LastModifiedDate)
	if p.ProductGroupIDs, err = splitIntCSV(v.ProductGroupIDs); err != nil {
		return fmt.Errorf("artikel_warengruppen_ids: %w", err)
	}
	for _, c := range v.ProductGroupCategories {
		p.ProductGroupCategories = append(p.ProductGroupCategories, ProductGroupCategory(c))
	}
	return nil
}

type ProductResp struct {
	XMLName  xml.Name  `xml:"items"`
	Products []Product `xml:"item"`
}

type ListProductsOptions struct {
	TypeID              int    // Only products of this type (Artikelgruppe, id_grp), see ListProductTypes
	Query               string // Search term for name, description, SKU or taste
	SKU                 string // Exact, case-sensitive SKU
	IncludeStock        bool   // Return the free stock (slower)
	IncludeCompanyStock bool   // Return the free stock of all linked tenants (slower)
}

// ListProducts returns the products of the shop (getArtikel). The filters narrow the result additively.
func (c *Client) ListProducts(opt ListProductsOptions) ([]Product, error) {
	p := params{}.
		int("id_grp", opt.TypeID).
		str("suchstring", opt.Query).
		str("artikelnr", opt.SKU).
		boolString("bestand", opt.IncludeStock).
		boolString("firmenverbund", opt.IncludeCompanyStock)
	var products ProductResp
	err := c.do("getArtikel", p, &products)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	return products.Products, nil
}

// GetProduct returns the product with the given SKU, or ErrNotFound.
func (c *Client) GetProduct(sku string, opt ListProductsOptions) (*Product, error) {
	opt.SKU = sku
	products, err := c.ListProducts(opt)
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

// ProductType is an article group (Artikelgruppe), see Product.TypeID.
type ProductType struct {
	ID          int    `xml:"id_grp" json:"id"`
	Name        string `xml:"grp_name" json:"name"`
	Description string `xml:"grp_beschreibung" json:"description,omitempty"`
}

// ListProductTypes returns the article groups that contain products of the shop (getArtikelGruppen).
func (c *Client) ListProductTypes() ([]ProductType, error) {
	return fetchList[ProductType](c, "getArtikelGruppen", nil)
}

// ProductGroup is a merchandise group (Warengruppe), see Product.ProductGroups.
type ProductGroup struct {
	ID           int    `xml:"warengruppe_nr" json:"id"`
	Name         string `xml:"warengruppe_name" json:"name"`
	Rank         int    `xml:"warengruppe_rang" json:"rank"`
	Description  string `xml:"warengruppe_beschreibung" json:"description,omitempty"`
	CategoryID   int    `xml:"warengruppe_kategorie_nr" json:"category_id,omitempty"`
	CategoryName string `xml:"warengruppe_kategorie_name" json:"category_name,omitempty"`
}

// ListProductGroups returns the merchandise groups used by products of the shop (getWarengruppen).
func (c *Client) ListProductGroups() ([]ProductGroup, error) {
	return fetchList[ProductGroup](c, "getWarengruppen", nil)
}

// ProductGroupCategory is a merchandise group category (Warengruppen-Kategorie).
type ProductGroupCategory struct {
	ID          int    `xml:"warengruppe_kategorie_nr" json:"id"`
	Name        string `xml:"warengruppe_kategorie_name" json:"name"`
	Description string `xml:"warengruppe_kategorie_beschreibung" json:"description,omitempty"`
	Rank        int    `xml:"warengruppe_kategorie_rang" json:"rank"`
}

// ListProductGroupCategories returns the active categories of merchandise groups in use (getWarengruppenKategorien).
func (c *Client) ListProductGroupCategories() ([]ProductGroupCategory, error) {
	return fetchList[ProductGroupCategory](c, "getWarengruppenKategorien", nil)
}

// Stock is the free stock of a product: everything at the winery minus reservations and blocks.
type Stock struct {
	Stock        float32 `xml:"artikel_bestand" json:"stock"`
	CompanyStock float32 `xml:"artikel_bestand_firmenverbund" json:"company_stock,omitempty"`
}

type GetStockOptions struct {
	WarehouseID         int  // Only this warehouse (lagernr); 0 for all
	IncludeReservations bool // Take reservations into account (reservierung)
	IncludeCompanyStock bool // Also return the stock of all linked tenants (slower)
}

// GetStock returns the stock of a product (getBestand), or ErrNotFound for an unknown SKU.
func (c *Client) GetStock(sku string, opt GetStockOptions) (*Stock, error) {
	p := params{"artikelnr": sku}.
		int("lagernr", opt.WarehouseID).
		boolString("reservierung", opt.IncludeReservations).
		boolString("firmenverbund", opt.IncludeCompanyStock)
	var l list[Stock]
	if err := c.do("getBestand", p, &l); err != nil {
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
	SKU                string  // artikelnr: required, unique, case-sensitive; "+" separates fillings
	Name               string  // artikelname
	Description        string  // artikelbeschreibung, plain text
	DescriptionHTML    string  // bezeichnung, extended description with HTML
	VolumeLiter        float64 // liter
	WeightKg           float64 // gewicht, total weight in kg
	FillWeightGram     float64 // fuellgewicht
	Acid               float64 // saeure, g/l
	Alcohol            float64 // alkohol, % vol
	Extract            float64 // extrakt
	Protein            float64 // eiweiss, g/100ml
	Calories           float64 // brennwert, kcal
	Sulfites           bool    // sulfite
	Allergens          string  // allergene
	Appellation        string  // anbaugebiet
	DrinkTemperature   float64 // trinktemp, °C
	StorageTemperature float64 // lagertemp, °C
	Vitamins           string  // vitamine
	Elaboration        string  // ausbau
	StorableYears      string  // lagerfaehigkeit
	DrinkingMaturity   string  // trinkreife
	Soil               string  // boden
	Stock              int     // bestand, initial stock
	VAT                float64 // mwst, VAT on documents
	VATRemittance      float64 // mwst_abfuhr, VAT to remit
	Vintage            string  // jahrgang
	Vineyard           string  // lage
	Variety            string  // sorte
	Quality            string  // lese, e.g. Spätlese
	RelativeDensity    float64 // rel_dichte
	Taste              string  // geschmack
	APNR               string  // apnr
	EAN13              string  // ean13
	EAN13Packaging     string  // ean13_kiste
	PackagingQuantity  int     // std_packung, units per package
	Price              float64 // bruttopreis, gross price
	PriceCategoryID    int     // id_preiskategorie; defaults to the standard category
	Ingredients        string  // zutaten, comma-separated
	BestByDate         string  // mhd
	Fat                float64 // fett, g/100ml
	UnsaturatedFat     float64 // fetts, g/100ml
	Carbohydrates      float64 // kohlenhydrate, g/l
	Sugar              float64 // zucker, g/l
	Salt               float64 // salz, g/l
	Fibre              float64 // ballast
	ELabelText         string  // labeltext
}

// CreateProduct creates a wine (addWein) and returns its internal ID.
func (c *Client) CreateProduct(np NewProduct) (int, error) {
	if np.SKU == "" {
		return 0, errors.New("winestro: CreateProduct: SKU is required")
	}
	p := params{"artikelnr": np.SKU}.
		str("artikelname", np.Name).
		str("artikelbeschreibung", np.Description).
		str("bezeichnung", np.DescriptionHTML).
		float("liter", np.VolumeLiter).
		float("gewicht", np.WeightKg).
		float("fuellgewicht", np.FillWeightGram).
		float("saeure", np.Acid).
		float("alkohol", np.Alcohol).
		float("extrakt", np.Extract).
		float("eiweiss", np.Protein).
		float("brennwert", np.Calories).
		flag("sulfite", np.Sulfites).
		str("allergene", np.Allergens).
		str("anbaugebiet", np.Appellation).
		float("trinktemp", np.DrinkTemperature).
		float("lagertemp", np.StorageTemperature).
		str("vitamine", np.Vitamins).
		str("ausbau", np.Elaboration).
		str("lagerfaehigkeit", np.StorableYears).
		str("trinkreife", np.DrinkingMaturity).
		str("boden", np.Soil).
		int("bestand", np.Stock).
		float("mwst", np.VAT).
		float("mwst_abfuhr", np.VATRemittance).
		str("jahrgang", np.Vintage).
		str("lage", np.Vineyard).
		str("sorte", np.Variety).
		str("lese", np.Quality).
		float("rel_dichte", np.RelativeDensity).
		str("geschmack", np.Taste).
		str("apnr", np.APNR).
		str("ean13", np.EAN13).
		str("ean13_kiste", np.EAN13Packaging).
		int("std_packung", np.PackagingQuantity).
		money("bruttopreis", np.Price).
		int("id_preiskategorie", np.PriceCategoryID).
		str("zutaten", np.Ingredients).
		str("mhd", np.BestByDate).
		float("fett", np.Fat).
		float("fetts", np.UnsaturatedFat).
		float("kohlenhydrate", np.Carbohydrates).
		float("zucker", np.Sugar).
		float("salz", np.Salt).
		float("ballast", np.Fibre).
		str("labeltext", np.ELabelText)
	var resp struct {
		Status string `xml:"status"`
		ID     int    `xml:"id_weine"`
	}
	if err := c.do("addWein", p, &resp); err != nil {
		return 0, err
	}
	if resp.Status != "ok" {
		return 0, fmt.Errorf("winestro: addWein returned status %q", resp.Status)
	}
	return resp.ID, nil
}

// GetExpertise returns the raw content (usually a PDF) of an expertise file (getExpertise).
func (c *Client) GetExpertise(id int) ([]byte, error) {
	return c.call("getExpertise", params{}.int("id_expertise", id))
}
