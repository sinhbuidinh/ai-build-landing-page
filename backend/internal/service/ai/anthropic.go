package ai

import (
	"context"
	"fmt"
	"io"

	anthropic "github.com/liushuangls/go-anthropic/v2"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

type AnthropicProvider struct {
	client *anthropic.Client
	model  anthropic.Model
}

func NewAnthropicProvider(apiKey, modelName string) *AnthropicProvider {
	return &AnthropicProvider{
		client: anthropic.NewClient(apiKey),
		model:  anthropic.Model(modelName),
	}
}

func (p *AnthropicProvider) GeneratePage(ctx context.Context, req GenerateRequest, w io.Writer) (*UsageMetadata, error) {
	prompt, err := buildGeneratePrompt(req)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptGenerate, prompt, w)
}

func (p *AnthropicProvider) EditPage(ctx context.Context, currentHTML string, prompt string, w io.Writer) (*UsageMetadata, error) {
	userMsg := buildEditPrompt(currentHTML, prompt)
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptEdit, userMsg, w)
}

func (p *AnthropicProvider) EditElement(ctx context.Context, currentHTML string, selector string, prompt string, w io.Writer) (*UsageMetadata, error) {
	userMsg := buildEditElementPrompt(currentHTML, selector, prompt)
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptElementEdit, userMsg, w)
}

func (p *AnthropicProvider) RecommendTemplates(ctx context.Context, product *model.ProductData, templates []*model.Template) ([]RankedTemplate, *UsageMetadata, error) {
	prompt, err := buildRecommendPrompt(product, templates)
	if err != nil {
		return nil, nil, err
	}

	resp, err := p.client.CreateMessages(ctx, anthropic.MessagesRequest{
		Model: p.model,
		Messages: []anthropic.Message{
			anthropic.NewUserTextMessage(prompt),
		},
		System:    systemPromptRecommend,
		MaxTokens: 1024,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("anthropic recommend: %w", err)
	}

	if len(resp.Content) == 0 {
		return nil, nil, fmt.Errorf("empty response from anthropic")
	}

	text := resp.Content[0].GetText()
	ranked, err := parseRecommendResponse(text, templates)
	return ranked, &UsageMetadata{}, err
}

func (p *AnthropicProvider) streamChat(ctx context.Context, system, user string, w io.Writer) error {
	var writeErr error

	_, err := p.client.CreateMessagesStream(ctx, anthropic.MessagesStreamRequest{
		MessagesRequest: anthropic.MessagesRequest{
			Model: p.model,
			Messages: []anthropic.Message{
				anthropic.NewUserTextMessage(user),
			},
			System:    system,
			MaxTokens: 8192,
		},
		OnContentBlockDelta: func(d anthropic.MessagesEventContentBlockDeltaData) {
			if writeErr != nil {
				return
			}
			if text := d.Delta.GetText(); text != "" {
				if _, err := io.WriteString(w, text); err != nil {
					writeErr = err
				}
			}
		},
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil // client disconnected
		}
		return fmt.Errorf("anthropic stream: %w", err)
	}

	return writeErr
}
