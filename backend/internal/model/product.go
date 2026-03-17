package model

import "time"

type ProductOption struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

type ProductVariant struct {
	ID             string            `json:"id"`
	SKU            string            `json:"sku,omitempty"`
	Price          string            `json:"price"`
	CompareAtPrice string            `json:"compare_at_price,omitempty"`
	OptionValues   map[string]string `json:"option_values,omitempty"`
	InventoryCount int               `json:"inventory_count,omitempty"`
	MediaURL       string            `json:"media_url,omitempty"`
}

type ProductData struct {
	ID          string            `json:"id"`
	SourceURL   string            `json:"source_url"`
	SourceType  string            `json:"source_type,omitempty"` // amazon | aliexpress | ebay
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Price       string            `json:"price"`
	Currency    string            `json:"currency"`
	Images      []string          `json:"images"`
	Attributes  map[string]string `json:"attributes"`
	Category    string            `json:"category"`
	Brand       string            `json:"brand"`
	Rating      float64           `json:"rating"`
	ReviewCount int               `json:"review_count"`
	Options     []ProductOption   `json:"options,omitempty"`
	Variants    []ProductVariant  `json:"variants,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}
