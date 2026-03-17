package editor

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/ai"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

type Service struct {
	store      store.Store
	aiProvider ai.Provider
}

func NewService(s store.Store, aiProvider ai.Provider) *Service {
	return &Service{store: s, aiProvider: aiProvider}
}

// EditGlobalStream rewrites the entire page based on the prompt, streaming output to w.
// After streaming, the updated HTML is persisted to the store.
func (s *Service) EditGlobalStream(ctx context.Context, pageID string, prompt string, w io.Writer) (*ai.UsageMetadata, error) {
	page, err := s.store.GetPage(ctx, pageID)
	if err != nil {
		return nil, fmt.Errorf("get page: %w", err)
	}

	var buf bytes.Buffer
	tee := io.MultiWriter(w, &buf)

	usage, err := s.aiProvider.EditPage(ctx, page.HTML, prompt, tee)
	if err != nil {
		return nil, fmt.Errorf("ai edit page: %w", err)
	}

	page.HTML = buf.String()
	if err := s.store.UpdatePage(ctx, page); err != nil {
		return nil, fmt.Errorf("update page: %w", err)
	}

	if usage != nil && (usage.InputTokens > 0 || usage.Cost > 0) {
		_ = s.store.SavePageCost(ctx, &model.PageCost{
			PageID:       pageID,
			Operation:    "Global Edit",
			InputTokens:  usage.InputTokens,
			OutputTokens: usage.OutputTokens,
			Cost:         usage.Cost,
			CreatedAt:    time.Now(),
		})
	}

	return usage, nil
}

// EditElementStream rewrites only the element identified by selector.
func (s *Service) EditElementStream(ctx context.Context, pageID string, selector string, prompt string, w io.Writer) (*ai.UsageMetadata, error) {
	page, err := s.store.GetPage(ctx, pageID)
	if err != nil {
		return nil, fmt.Errorf("get page: %w", err)
	}

	var buf bytes.Buffer
	tee := io.MultiWriter(w, &buf)

	usage, err := s.aiProvider.EditElement(ctx, page.HTML, selector, prompt, tee)
	if err != nil {
		return nil, fmt.Errorf("ai edit element: %w", err)
	}

	page.HTML = buf.String()
	if err := s.store.UpdatePage(ctx, page); err != nil {
		return nil, fmt.Errorf("update page: %w", err)
	}

	if usage != nil && (usage.InputTokens > 0 || usage.Cost > 0) {
		_ = s.store.SavePageCost(ctx, &model.PageCost{
			PageID:       pageID,
			Operation:    "Element Edit",
			InputTokens:  usage.InputTokens,
			OutputTokens: usage.OutputTokens,
			Cost:         usage.Cost,
			CreatedAt:    time.Now(),
		})
	}

	return usage, nil
}

// UpdateElementDirect applies manual HTML/CSS changes to a specific element.
// This is a simple string-replacement approach; for production, use an HTML parser.
func (s *Service) UpdateElementDirect(ctx context.Context, pageID string, newHTML string) error {
	page, err := s.store.GetPage(ctx, pageID)
	if err != nil {
		return fmt.Errorf("get page: %w", err)
	}

	page.HTML = newHTML
	if err := s.store.UpdatePage(ctx, page); err != nil {
		return fmt.Errorf("update page: %w", err)
	}

	return nil
}
