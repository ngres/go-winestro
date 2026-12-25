package winestro_test

import (
	"os"
	"testing"

	"github.com/nico0302/go-winestro/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readProduct(t *testing.T, file string) winestro.Product {
	t.Helper()
	data, err := os.ReadFile("testdata/" + file)
	require.NoError(t, err)
	c, _ := fakeAPI(t, 200, string(data))
	products, err := c.ListProducts(ctx, winestro.ListProductsOptions{})
	require.NoError(t, err)
	require.Len(t, products, 1)
	assert.Empty(t, products[0].Warnings)
	return products[0]
}

func TestParseSingleProduct(t *testing.T) {
	p := readProduct(t, "single_product.xml")
	d := func(s string) *winestro.Decimal { return ptr(winestro.Decimal(s)) }

	assert.Equal(t, "6+2025", p.SKU)
	assert.Equal(t, "6", p.BaseSKU)
	assert.Equal(t, "2025er Rosé trocken", p.Name)
	assert.Equal(t, []winestro.ProductGroupRef{{ID: 1, Name: "Webshop"}, {ID: 2, Name: "Flaschenwein"}}, p.ProductGroups)
	assert.Len(t, p.FoodPairings, 2)
	assert.NotEmpty(t, p.Aromas)
	assert.NotEmpty(t, p.Awards)
	// Per litre and per 100 ml, exactly as sent; checked against the public e-label.
	assert.Equal(t, d("16"), p.CarbohydratesGramsPerLiter)
	assert.Equal(t, d("7"), p.ResidualSugarGramsPerLiter)
	assert.Equal(t, d("318"), p.EnergyKJPer100ml)
	assert.Equal(t, d("76"), p.EnergyKcalPer100ml)
	assert.Nil(t, p.FatGramsPer100ml)
	assert.Nil(t, p.SaturatedFatGramsPer100ml)
	assert.Equal(t, d("0"), p.ProteinGramsPer100ml)
	assert.Equal(t, d("10.533333333333"), p.PricePerLiter)
	assert.Equal(t, d("19.00"), p.VATPercent)
	assert.Nil(t, p.PreviousPrice)
	assert.Nil(t, p.AvailableStock)
}

func TestParseBundle(t *testing.T) {
	p := readProduct(t, "bundle_product.xml")

	assert.Equal(t, "PR-FT+2025", p.SKU)
	assert.Equal(t, "Festtagspaket", p.Name)
	assert.Nil(t, p.CategoryID)
	assert.Equal(t, ptr(12), p.BottlesPerUnit)
	require.Len(t, p.BundleItems, 12)
	assert.Equal(t, winestro.BundleItem{ProductID: 829, SKU: "11+2024", Name: "2024er Weißer Burgunder", Quantity: ptr(winestro.Decimal("1.000"))}, p.BundleItems[0])
	assert.Equal(t, `2024er Riesling "von der Kreide"`, p.BundleItems[1].Name)
}
