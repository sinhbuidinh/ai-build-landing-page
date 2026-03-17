package extractor

import (
	"context"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

// Extractor fetches and parses product data from a source URL.
// Plug in your real implementation here; the stub is used for development.
type Extractor interface {
	Extract(ctx context.Context, url string) (*model.ProductData, error)
}
