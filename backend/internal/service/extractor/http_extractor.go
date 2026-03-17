package extractor

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

// HTTPExtractor fetches product data from Amazon, AliExpress, and eBay
// via the external source API (same API used by mini-apps-v2 importer).
type HTTPExtractor struct {
	source *sourceClient
}

func NewHTTPExtractor(baseURL string) *HTTPExtractor {
	return &HTTPExtractor{source: newSourceClient(baseURL)}
}

func (e *HTTPExtractor) Extract(ctx context.Context, rawURL string) (*model.ProductData, error) {
	resolvedURL, err := resolveAmazonURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("resolve url: %w", err)
	}
	if resolvedURL != rawURL {
		log.Printf("extractor: resolved %s -> %s", rawURL, resolvedURL)
	}

	sourceType := detectSourceType(resolvedURL)
	if sourceType == "unknown" {
		return nil, fmt.Errorf("unsupported source URL (must be amazon, aliexpress, or ebay): %s", rawURL)
	}

	sourceID, ok := extractSourceID(resolvedURL, sourceType)
	if !ok {
		return nil, fmt.Errorf("could not extract product ID from URL: %s", rawURL)
	}

	domain := extractDomain(resolvedURL)

	log.Printf("extractor: source=%s id=%s domain=%s", sourceType, sourceID, domain)

	switch sourceType {
	case "amazon":
		return e.fromAmazon(sourceID, domain, resolvedURL)
	case "aliexpress":
		return e.fromAliExpress(sourceID, detectAliExpressCountry(domain), resolvedURL)
	case "ebay":
		return e.fromEbay(sourceID, resolvedURL)
	default:
		return nil, fmt.Errorf("unsupported source: %s", sourceType)
	}
}

// ── Amazon ────────────────────────────────────────────────────────────────────

func (e *HTTPExtractor) fromAmazon(sourceID, domain, sourceURL string) (*model.ProductData, error) {
	p, err := e.source.getAmazonDetail(sourceID, domain)
	if err != nil {
		return nil, fmt.Errorf("amazon api: %w", err)
	}

	optionMap := make(map[string]map[string]struct{})
	variants := make([]model.ProductVariant, 0, len(p.Variants))

	for _, v := range p.Variants {
		optionValues := make(map[string]string)
		mediaURL := firstOf(p.Images)

		for _, prop := range v.SKUProperty {
			name := prop.SKUPropertyName
			val := fmt.Sprintf("%v", prop.SKUPropertyValue)
			addOptionValue(optionMap, name, val)
			optionValues[name] = val
			if prop.SKUImage != "" {
				mediaURL = prop.SKUImage
			}
		}

		variants = append(variants, model.ProductVariant{
			ID:             v.SKUID,
			SKU:            v.SKUID,
			Price:          formatPrice(v.PriceUSD),
			InventoryCount: v.Quantity,
			MediaURL:       mediaURL,
			OptionValues:   optionValues,
		})
	}

	return &model.ProductData{
		ID:          uuid.New().String(),
		SourceURL:   sourceURL,
		SourceType:  "amazon",
		Name:        p.Name,
		Description: p.Description,
		Price:       minPriceFrom(p.PriceRange, variants),
		Currency:    "USD",
		Images:      p.Images,
		Attributes:  amazonAttributes(p.ItemSpecifics),
		Category:    p.SourceCategoryName,
		Brand:       p.StoreInfo.StoreName,
		Options:     buildOptions(optionMap),
		Variants:    variants,
		Tags:        []string{},
		CreatedAt:   time.Now(),
	}, nil
}

// ── AliExpress ───────────────────────────────────────────────────────────────

func (e *HTTPExtractor) fromAliExpress(sourceID, shipTo, sourceURL string) (*model.ProductData, error) {
	p, err := e.source.getAliExpressDetail(sourceID, shipTo)
	if err != nil {
		return nil, fmt.Errorf("aliexpress api: %w", err)
	}

	optionMap := make(map[string]map[string]struct{})
	variants := make([]model.ProductVariant, 0, len(p.Variants))

	for _, v := range p.Variants {
		optionValues := make(map[string]string)
		mediaURL := firstOf(p.Images)

		for _, prop := range v.SKUProperty {
			name := prop.SKUPropertyName
			val := strings.TrimSpace(fmt.Sprintf("%v", prop.PropertyValueDefinitionName))
			if val == "" {
				val = strings.TrimSpace(fmt.Sprintf("%v", prop.SKUPropertyValue))
			}
			addOptionValue(optionMap, name, val)
			optionValues[name] = val
			if prop.SKUImage != "" {
				mediaURL = prop.SKUImage
			}
		}

		variants = append(variants, model.ProductVariant{
			ID:             v.AliExpressSkuID,
			SKU:            v.AliExpressSkuID,
			Price:          v.PriceUSD,
			InventoryCount: v.Quantity,
			MediaURL:       mediaURL,
			OptionValues:   optionValues,
		})
	}

	attrs := make(map[string]string)
	for _, block := range p.ItemSpecifics {
		for _, entry := range block.BlockContent {
			attrs[entry.Name] = entry.Value
		}
	}

	return &model.ProductData{
		ID:          uuid.New().String(),
		SourceURL:   sourceURL,
		SourceType:  "aliexpress",
		Name:        p.Name,
		Description: p.Description,
		Price:       minPriceFrom(p.PriceRange, variants),
		Currency:    "USD",
		Images:      p.Images,
		Attributes:  attrs,
		Category:    p.SourceCategoryName,
		Brand:       p.StoreInfo.StoreName,
		Options:     buildOptions(optionMap),
		Variants:    variants,
		Tags:        []string{},
		CreatedAt:   time.Now(),
	}, nil
}

// ── eBay ──────────────────────────────────────────────────────────────────────

func (e *HTTPExtractor) fromEbay(sourceID, sourceURL string) (*model.ProductData, error) {
	p, err := e.source.getEbayDetail(sourceID)
	if err != nil {
		return nil, fmt.Errorf("ebay api: %w", err)
	}

	optionMap := make(map[string]map[string]struct{})
	variants := make([]model.ProductVariant, 0, len(p.Variants))

	for _, v := range p.Variants {
		optionValues := make(map[string]string)
		mediaURL := firstOf(p.Images)

		for _, prop := range v.SKUProperty {
			name := prop.SKUPropertyName
			val := fmt.Sprintf("%v", prop.SKUPropertyValue)
			addOptionValue(optionMap, name, val)
			optionValues[name] = val
			if prop.SKUImage != "" {
				mediaURL = prop.SKUImage
			}
		}

		variants = append(variants, model.ProductVariant{
			ID:             v.SKUID,
			SKU:            v.SKUID,
			Price:          formatPrice(v.PriceUSD),
			InventoryCount: v.Quantity,
			MediaURL:       mediaURL,
			OptionValues:   optionValues,
		})
	}

	attrs := make(map[string]string)
	for _, block := range p.ItemSpecifics {
		for _, entry := range block.BlockContent {
			attrs[entry.Name] = entry.Value
		}
	}

	return &model.ProductData{
		ID:          uuid.New().String(),
		SourceURL:   sourceURL,
		SourceType:  "ebay",
		Name:        p.Name,
		Description: p.Description,
		Price:       minPriceFrom(p.PriceRange, variants),
		Currency:    "USD",
		Images:      p.Images,
		Attributes:  attrs,
		Category:    p.SourceCategoryName,
		Brand:       p.StoreInfo.StoreName,
		Options:     buildOptions(optionMap),
		Variants:    variants,
		Tags:        []string{},
		CreatedAt:   time.Now(),
	}, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func addOptionValue(optionMap map[string]map[string]struct{}, name, value string) {
	if _, ok := optionMap[name]; !ok {
		optionMap[name] = make(map[string]struct{})
	}
	optionMap[name][value] = struct{}{}
}

func buildOptions(optionMap map[string]map[string]struct{}) []model.ProductOption {
	options := make([]model.ProductOption, 0, len(optionMap))
	for name, valSet := range optionMap {
		values := make([]string, 0, len(valSet))
		for v := range valSet {
			values = append(values, v)
		}
		options = append(options, model.ProductOption{Name: name, Values: values})
	}
	return options
}

func amazonAttributes(blocks []amazonSpecificBlock) map[string]string {
	attrs := make(map[string]string)
	for _, block := range blocks {
		for _, entry := range block.BlockContent {
			attrs[entry.Name] = anyVal(entry.Value)
		}
	}
	return attrs
}

// firstOf returns the first element of a slice, or "" if empty.
func firstOf(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[0]
}

// formatPrice formats a float64 price to a "%.2f" string.
func formatPrice(price float64) string {
	return fmt.Sprintf("%.2f", price)
}

// minPriceFrom returns the minimum price from PriceRange, falling back to the
// first variant's price, or "" if neither is available.
func minPriceFrom(priceRange []float64, variants []model.ProductVariant) string {
	if len(priceRange) > 0 {
		return formatPrice(priceRange[0])
	}
	if len(variants) > 0 {
		return variants[0].Price
	}
	return ""
}
