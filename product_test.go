package winestro_test

import (
	"encoding/json"
	"testing"

	"github.com/nico0302/go-winestro"
	"github.com/stretchr/testify/assert"
)

func TestParseSingleProduct(t *testing.T) {
	resp := winestro.ProductResp{}
	decodeXMLFile(t, "single_product.xml", &resp)
	p := resp.Products[0]

	assert.Equal(t, "6+2025", p.SKU)
	assert.Equal(t, "2025er Rosé trocken", p.Name)
	assert.NotEmpty(t, p.ProductGroups)
	assert.Equal(t, 2, len(p.FoodPairingItems))

	jsonBytes, err := json.MarshalIndent(p, "", "  ")
	assert.NoError(t, err)

	t.Logf("product JSON:\n%s", string(jsonBytes))
}

func TestParseBundle(t *testing.T) {
	resp := winestro.ProductResp{}
	decodeXMLFile(t, "bundle_product.xml", &resp)
	p := resp.Products[0]

	assert.Equal(t, "PR-FT+2025", p.SKU)
	assert.Equal(t, "Festtagspaket", p.Name)
	assert.NotEmpty(t, p.BundleItems)

	assert.Equal(t, "11+2024", p.BundleItems[0].SKU)
	assert.Equal(t, 829, p.BundleItems[0].ProductID)
	assert.Equal(t, "2024er Weißer Burgunder", p.BundleItems[0].Name)
	assert.Equal(t, float32(1), p.BundleItems[0].Quantity)
}
