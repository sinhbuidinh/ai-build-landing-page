package ai

import (
	"context"
	"io"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

// GenerateRequest bundles all inputs needed to produce a landing page.
type GenerateRequest struct {
	Product  *model.ProductData
	Template *model.Template
	// TemplateHTML is the raw HTML content of the chosen template.
	TemplateHTML string
}

// RankedTemplate pairs a template with an AI-assigned score and reasoning.
type RankedTemplate struct {
	Template *model.Template
	Score    float64
	Reason   string
}

// UsageMetadata holds token counts and calculated cost for a single AI request.
type UsageMetadata struct {
	InputTokens  int32   `json:"input_tokens"`
	OutputTokens int32   `json:"output_tokens"`
	Cost         float64 `json:"cost"`
}

// Provider is the interface every AI backend must satisfy.
type Provider interface {
	// GeneratePage streams HTML chunks to writer, returning usage and any error.
	GeneratePage(ctx context.Context, req GenerateRequest, w io.Writer) (*UsageMetadata, error)

	// EditPage rewrites the entire page HTML based on the user prompt, streaming output.
	EditPage(ctx context.Context, currentHTML string, prompt string, w io.Writer) (*UsageMetadata, error)

	// EditElement rewrites the HTML subtree identified by selector, streaming output.
	EditElement(ctx context.Context, currentHTML string, selector string, prompt string, w io.Writer) (*UsageMetadata, error)

	// RecommendTemplates returns templates sorted by suitability for the product.
	RecommendTemplates(ctx context.Context, product *model.ProductData, templates []*model.Template) ([]RankedTemplate, *UsageMetadata, error)
}
