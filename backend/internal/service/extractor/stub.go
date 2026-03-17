package extractor

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

// StubExtractor returns hard-coded sample product data for development and testing.
type StubExtractor struct{}

func NewStubExtractor() *StubExtractor {
	return &StubExtractor{}
}

func (s *StubExtractor) Extract(_ context.Context, sourceURL string) (*model.ProductData, error) {
	desc := `Experience unparalleled sound quality with our premium wireless headphones. 
Featuring industry-leading noise cancellation technology, 30-hour battery life, and 
ultra-comfortable over-ear design. Perfect for music lovers, remote workers, and travelers.`

	return &model.ProductData{
		ID:          uuid.New().String(),
		SourceURL:   sourceURL,
		SourceType:  "stub",
		Name:        "Wireless Noise-Cancelling Headphones Pro",
		Description: desc,
		Price:       "199.99",
		Currency:    "USD",
		Images: []string{
			"https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=800",
			"https://images.unsplash.com/photo-1484704849700-f032a568e944?w=800",
			"https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800",
		},
		Attributes: map[string]string{
			"Battery Life":       "30 hours",
			"Connectivity":       "Bluetooth 5.0",
			"Noise Cancellation": "Active",
			"Driver Size":        "40mm",
			"Weight":             "250g",
			"Charging":           "USB-C",
			"Foldable":           "Yes",
			"Microphone":         "Built-in",
			"Warranty":           "2 years",
		},
		Category:    "Electronics / Audio",
		Brand:       "SoundPro",
		Rating:      4.7,
		ReviewCount: 2348,
		Tags:        []string{"wireless", "noise-cancelling", "headphones"},
		Options: []model.ProductOption{
			{Name: "Color", Values: []string{"Black", "Silver", "Midnight Blue"}},
		},
		Variants: []model.ProductVariant{
			{
				ID:             uuid.New().String(),
				SKU:            "HP-BLK",
				Price:          "199.99",
				InventoryCount: 50,
				OptionValues:   map[string]string{"Color": "Black"},
				MediaURL:       "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=800",
			},
			{
				ID:             uuid.New().String(),
				SKU:            "HP-SLV",
				Price:          "199.99",
				InventoryCount: 30,
				OptionValues:   map[string]string{"Color": "Silver"},
				MediaURL:       "https://images.unsplash.com/photo-1484704849700-f032a568e944?w=800",
			},
			{
				ID:             uuid.New().String(),
				SKU:            "HP-MBL",
				Price:          "219.99",
				InventoryCount: 20,
				OptionValues:   map[string]string{"Color": "Midnight Blue"},
				MediaURL:       "https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800",
			},
		},
		CreatedAt: time.Now(),
	}, nil
}
