package store

import (
	"context"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

type Store interface {
	// Products
	SaveProduct(ctx context.Context, p *model.ProductData) error
	GetProduct(ctx context.Context, id string) (*model.ProductData, error)

	// Templates
	UpsertTemplate(ctx context.Context, t *model.Template) error
	ListTemplates(ctx context.Context) ([]*model.Template, error)
	GetTemplate(ctx context.Context, id string) (*model.Template, error)

	// Pages
	SavePage(ctx context.Context, p *model.Page) error
	UpdatePage(ctx context.Context, p *model.Page) error
	GetPage(ctx context.Context, id string) (*model.Page, error)
	ListPages(ctx context.Context) ([]*model.Page, error)
	DeletePage(ctx context.Context, id string) error

	// Page costs
	SavePageCost(ctx context.Context, c *model.PageCost) error
	GetPageCostSummary(ctx context.Context, pageID string) (*model.PageCostSummary, error)
}
