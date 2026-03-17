package extractor

import (
	"fmt"
	"strconv"
)

// anyVal converts an any-typed JSON field to a string.
func anyVal(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', 0, 64)
	case int:
		return strconv.Itoa(t)
	case bool:
		return strconv.FormatBool(t)
	default:
		if t == nil {
			return ""
		}
		return fmt.Sprintf("%v", t)
	}
}

// ── Amazon ──────────────────────────────────────────────────────────────────

type amazonResponse struct {
	Data struct {
		Product amazonProduct `json:"product"`
	} `json:"data"`
}

type amazonProduct struct {
	SourceProductID    any                  `json:"source_product_id"`
	Name               string               `json:"name"`
	Description        string               `json:"description"`
	Images             []string             `json:"images"`
	PriceRange         []float64            `json:"price_range"`
	SourceCategoryName string               `json:"source_category_name"`
	StoreInfo          amazonStoreInfo      `json:"store_info"`
	Variants           []amazonVariant      `json:"variants"`
	ItemSpecifics      []amazonSpecificBlock `json:"item_specifics"`
}

type amazonStoreInfo struct {
	StoreName string `json:"store_name"`
}

type amazonVariant struct {
	SKUID       string          `json:"sku_id"`
	PriceUSD    float64         `json:"price_usd"`
	Quantity    int             `json:"quantity"`
	SKUProperty []amazonSKUProp `json:"sku_property"`
}

type amazonSKUProp struct {
	SKUPropertyName  string `json:"sku_property_name"`
	SKUPropertyValue any    `json:"sku_property_value"`
	SKUImage         string `json:"sku_image"`
}

type amazonSpecificBlock struct {
	BlockTitle   string               `json:"blockTitle"`
	BlockContent []amazonSpecificEntry `json:"blockContent"`
}

type amazonSpecificEntry struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// ── AliExpress ───────────────────────────────────────────────────────────────

type aliExpressResponse struct {
	Data struct {
		Product aliProduct `json:"product"`
	} `json:"data"`
}

type aliProduct struct {
	SourceProductID    any               `json:"source_product_id"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	Images             []string          `json:"images"`
	PriceRange         []float64         `json:"price_range"`
	SourceCategoryName string            `json:"source_category_name"`
	StoreInfo          aliStoreInfo      `json:"store_info"`
	Variants           []aliVariant      `json:"variants"`
	ItemSpecifics      []aliSpecificBlock `json:"item_specifics"`
}

type aliStoreInfo struct {
	StoreName string `json:"store_name"`
}

type aliVariant struct {
	AliExpressSkuID string       `json:"aliexpress_sku_id"`
	Quantity        int          `json:"quantity"`
	PriceUSD        string       `json:"price_usd"`
	SKUProperty     []aliSKUProp `json:"sku_property"`
}

type aliSKUProp struct {
	SKUPropertyName             string `json:"sku_property_name"`
	SKUPropertyValue            any    `json:"sku_property_value"`
	SKUImage                    string `json:"sku_image"`
	PropertyValueDefinitionName any    `json:"property_value_definition_name"`
}

type aliSpecificBlock struct {
	BlockTitle   string            `json:"blockTitle"`
	BlockContent []aliSpecificEntry `json:"blockContent"`
}

type aliSpecificEntry struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ── eBay ─────────────────────────────────────────────────────────────────────

type ebayResponse struct {
	Data struct {
		Product ebayProduct `json:"product"`
	} `json:"data"`
}

type ebayProduct struct {
	SourceProductID    any                `json:"source_product_id"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	Images             []string           `json:"images"`
	PriceRange         []float64          `json:"price_range"`
	SourceCategoryName string             `json:"source_category_name"`
	StoreInfo          ebayStoreInfo      `json:"store_info"`
	Variants           []ebayVariant      `json:"variants"`
	ItemSpecifics      []ebaySpecificBlock `json:"item_specifics"`
}

type ebayStoreInfo struct {
	StoreName string `json:"store_name"`
}

type ebayVariant struct {
	SKUID       string         `json:"sku_id"`
	PriceUSD    float64        `json:"price_usd"`
	Quantity    int            `json:"quantity"`
	SKUProperty []ebaySKUProp  `json:"sku_property"`
}

type ebaySKUProp struct {
	SKUPropertyName  string `json:"sku_property_name"`
	SKUPropertyValue any    `json:"sku_property_value"`
	SKUImage         string `json:"sku_image"`
}

type ebaySpecificBlock struct {
	BlockTitle   string             `json:"blockTitle"`
	BlockContent []ebaySpecificEntry `json:"blockContent"`
}

type ebaySpecificEntry struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
