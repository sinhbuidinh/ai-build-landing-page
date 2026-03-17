package generator

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/ai"
	templateSvc "github.com/hoangnc/ai-landing-page-builder/backend/internal/service/template"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

type Service struct {
	store       store.Store
	aiProvider  ai.Provider
	templateSvc *templateSvc.Service
}

func NewService(s store.Store, aiProvider ai.Provider, ts *templateSvc.Service) *Service {
	return &Service{store: s, aiProvider: aiProvider, templateSvc: ts}
}

// GenerateStream generates a landing page and streams HTML chunks to w.
// It also saves the final page to the store and returns the page ID with usage metadata.
func (s *Service) GenerateStream(ctx context.Context, productID, templateID string, w io.Writer) (string, *ai.UsageMetadata, error) {
	product, err := s.store.GetProduct(ctx, productID)
	if err != nil {
		return "", nil, fmt.Errorf("get product: %w", err)
	}

	tmpl, err := s.templateSvc.Get(ctx, templateID)
	if err != nil {
		return "", nil, fmt.Errorf("get template: %w", err)
	}

	templateHTML, err := s.templateSvc.ReadHTML(tmpl)
	if err != nil {
		return "", nil, fmt.Errorf("read template html: %w", err)
	}

	req := ai.GenerateRequest{
		Product:      product,
		Template:     tmpl,
		TemplateHTML: templateHTML,
	}

	// Tee the AI output: stream to client AND accumulate for storage.
	var buf bytes.Buffer
	tee := io.MultiWriter(w, &buf)

	usage, err := s.aiProvider.GeneratePage(ctx, req, tee)
	if err != nil {
		return "", nil, fmt.Errorf("ai generate: %w", err)
	}

	finalHTML := buf.String()
	pageID := uuid.New().String()
	now := time.Now()

	page := &model.Page{
		ID:          pageID,
		ProductID:   productID,
		TemplateID:  templateID,
		Title:       product.Name,
		HTML:        finalHTML,
		Status:      model.PageStatusGenerated,
		ProductData: product,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.store.SavePage(ctx, page); err != nil {
		return "", nil, fmt.Errorf("save page: %w", err)
	}

	if usage != nil && (usage.InputTokens > 0 || usage.Cost > 0) {
		_ = s.store.SavePageCost(ctx, &model.PageCost{
			PageID:       pageID,
			Operation:    "Generate",
			InputTokens:  usage.InputTokens,
			OutputTokens: usage.OutputTokens,
			Cost:         usage.Cost,
			CreatedAt:    now,
		})
	}

	return pageID, usage, nil
}
