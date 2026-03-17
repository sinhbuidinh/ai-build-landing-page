package template

import (
	"context"
	"fmt"
	"os"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/ai"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

// Registry maps template IDs to their metadata.
var Registry = []*model.Template{
	{
		ID:          "minimal",
		Name:        "Minimal",
		Description: "Clean, distraction-free single-column layout. Best for premium or luxury products.",
		FilePath:    "templates/minimal/index.html",
		Category:    "minimal",
	},
	{
		ID:          "hero",
		Name:        "Bold Hero",
		Description: "Dark, high-impact design with full-bleed hero split. Best for tech, gadgets, and lifestyle products.",
		FilePath:    "templates/hero/index.html",
		Category:    "tech",
	},
	{
		ID:          "showcase",
		Name:        "Showcase",
		Description: "Light, feature-rich layout with specs table and reviews. Best for detailed product comparisons.",
		FilePath:    "templates/showcase/index.html",
		Category:    "showcase",
	},
}

type Service struct {
	store    store.Store
	aiProvider ai.Provider
}

func NewService(s store.Store, aiProvider ai.Provider) *Service {
	return &Service{store: s, aiProvider: aiProvider}
}

// SeedTemplates registers built-in templates into the database.
func (s *Service) SeedTemplates(ctx context.Context) error {
	for _, t := range Registry {
		if err := s.store.UpsertTemplate(ctx, t); err != nil {
			return fmt.Errorf("seed template %s: %w", t.ID, err)
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context) ([]*model.Template, error) {
	return s.store.ListTemplates(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (*model.Template, error) {
	return s.store.GetTemplate(ctx, id)
}

// ReadHTML returns the raw HTML content of a template file.
func (s *Service) ReadHTML(t *model.Template) (string, error) {
	data, err := os.ReadFile(t.FilePath)
	if err != nil {
		return "", fmt.Errorf("read template file %s: %w", t.FilePath, err)
	}
	return string(data), nil
}

// Recommend uses AI to rank templates by suitability for the given product.
func (s *Service) Recommend(ctx context.Context, product *model.ProductData) ([]ai.RankedTemplate, *ai.UsageMetadata, error) {
	templates, err := s.store.ListTemplates(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(templates) == 0 {
		return nil, nil, nil
	}
	return s.aiProvider.RecommendTemplates(ctx, product, templates)
}
