package ai

import (
	"context"
	"fmt"
	"io"
	"strings"

	goopenai "github.com/sashabaranov/go-openai"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

type OpenAIProvider struct {
	client *goopenai.Client
	model  string
}

func NewOpenAIProvider(apiKey, modelName string) *OpenAIProvider {
	return &OpenAIProvider{
		client: goopenai.NewClient(apiKey),
		model:  modelName,
	}
}

func (p *OpenAIProvider) GeneratePage(ctx context.Context, req GenerateRequest, w io.Writer) (*UsageMetadata, error) {
	prompt, err := buildGeneratePrompt(req)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptGenerate, prompt, w)
}

func (p *OpenAIProvider) EditPage(ctx context.Context, currentHTML string, prompt string, w io.Writer) (*UsageMetadata, error) {
	userMsg := buildEditPrompt(currentHTML, prompt)
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptEdit, userMsg, w)
}

func (p *OpenAIProvider) EditElement(ctx context.Context, currentHTML string, selector string, prompt string, w io.Writer) (*UsageMetadata, error) {
	userMsg := buildEditElementPrompt(currentHTML, selector, prompt)
	return &UsageMetadata{}, p.streamChat(ctx, systemPromptElementEdit, userMsg, w)
}

func (p *OpenAIProvider) RecommendTemplates(ctx context.Context, product *model.ProductData, templates []*model.Template) ([]RankedTemplate, *UsageMetadata, error) {
	prompt, err := buildRecommendPrompt(product, templates)
	if err != nil {
		return nil, nil, err
	}

	resp, err := p.client.CreateChatCompletion(ctx, goopenai.ChatCompletionRequest{
		Model: p.model,
		Messages: []goopenai.ChatCompletionMessage{
			{Role: goopenai.ChatMessageRoleSystem, Content: systemPromptRecommend},
			{Role: goopenai.ChatMessageRoleUser, Content: prompt},
		},
		Temperature: 0.3,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("openai recommend: %w", err)
	}

	ranked, err := parseRecommendResponse(resp.Choices[0].Message.Content, templates)
	return ranked, &UsageMetadata{}, err
}

func (p *OpenAIProvider) streamChat(ctx context.Context, system, user string, w io.Writer) error {
	stream, err := p.client.CreateChatCompletionStream(ctx, goopenai.ChatCompletionRequest{
		Model: p.model,
		Messages: []goopenai.ChatCompletionMessage{
			{Role: goopenai.ChatMessageRoleSystem, Content: system},
			{Role: goopenai.ChatMessageRoleUser, Content: user},
		},
		Stream: true,
	})
	if err != nil {
		return fmt.Errorf("openai stream: %w", err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			if strings.Contains(err.Error(), "context canceled") {
				return nil
			}
			return fmt.Errorf("openai recv: %w", err)
		}
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta.Content
			if _, werr := io.WriteString(w, delta); werr != nil {
				return nil // client disconnected
			}
		}
	}
}
