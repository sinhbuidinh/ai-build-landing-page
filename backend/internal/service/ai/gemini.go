package ai

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"google.golang.org/genai"
)

// editTools holds the four FunctionDeclarations used in function-calling edit mode.
var editTools = []*genai.Tool{
	{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			{
				Name:        "replace_text",
				Description: "Find a unique text string in the HTML and replace it with new text. Use for plain copy/text-only changes.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"old_text": {Type: genai.TypeString, Description: "The exact text to find (must be unique in the document)."},
						"new_text": {Type: genai.TypeString, Description: "The replacement text."},
					},
					Required: []string{"old_text", "new_text"},
				},
			},
			{
				Name:        "replace_element",
				Description: "Replace the full outerHTML of an element identified by its id attribute. Use for structural or content changes to a known element.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"id":   {Type: genai.TypeString, Description: "The id attribute value of the element to replace."},
						"html": {Type: genai.TypeString, Description: "The new outerHTML for the element (must include the id attribute)."},
					},
					Required: []string{"id", "html"},
				},
			},
			{
				Name:        "set_attribute",
				Description: "Set (or update) a single attribute on an element identified by its id attribute. Use for src, href, class, style, etc.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"id":    {Type: genai.TypeString, Description: "The id attribute value of the target element."},
						"attr":  {Type: genai.TypeString, Description: "The attribute name to set."},
						"value": {Type: genai.TypeString, Description: "The attribute value to assign."},
					},
					Required: []string{"id", "attr", "value"},
				},
			},
			{
				Name:        "insert_html",
				Description: "Insert an HTML snippet adjacent to an element identified by its id. Use for adding new sections, cards, or elements without replacing the whole parent.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"id":       {Type: genai.TypeString, Description: "The id attribute value of the reference element."},
						"position": {Type: genai.TypeString, Description: "Where to insert: beforebegin (before the element), afterend (after the element), afterbegin (inside, before first child), beforeend (inside, after last child)."},
						"html":     {Type: genai.TypeString, Description: "The HTML snippet to insert."},
					},
					Required: []string{"id", "position", "html"},
				},
			},
			{
				Name:        "remove_element",
				Description: "Remove an element (and all its children) identified by its id. Use for deleting sections or elements.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"id": {Type: genai.TypeString, Description: "The id attribute value of the element to remove."},
					},
					Required: []string{"id"},
				},
			},
			{
				Name:        "update_style_block",
				Description: "Replace the entire content of the <style> tag with new CSS. Use when making broad style changes, adding new rules, or updating multiple selectors at once.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"css": {Type: genai.TypeString, Description: "The complete new CSS content for the <style> block."},
					},
					Required: []string{"css"},
				},
			},
			{
				Name:        "patch_css_rule",
				Description: "Add or update CSS declarations for a single CSS selector inside the <style> block without rewriting the whole stylesheet. Prefer this over update_style_block when only one selector needs to change.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"selector": {Type: genai.TypeString, Description: "The CSS selector to target (e.g. \".hero\", \"#main-title\", \"h1\", \".btn:hover\")."},
						"css":      {Type: genai.TypeString, Description: "CSS declarations to apply (property-value pairs only, no braces). Example: \"color: red; font-size: 24px;\""},
						"mode":     {Type: genai.TypeString, Description: "How to apply the declarations: \"merge\" (default) updates/adds individual properties while keeping the rest, \"replace\" rewrites the entire rule body."},
					},
					Required: []string{"selector", "css"},
				},
			},
			{
				Name:        "patch_js_function",
				Description: "Add a new JavaScript function or replace an existing one by name inside the <script> block. Use for targeted JS logic changes without rewriting unrelated code.",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"function_name": {Type: genai.TypeString, Description: "Name of the function to find and replace. If omitted or mode is \"append\", the code is appended to the script block."},
						"js":            {Type: genai.TypeString, Description: "The complete JavaScript function definition (or any JS snippet when appending)."},
						"mode":          {Type: genai.TypeString, Description: "\"replace\" (default) finds the existing function by name and replaces it, appending if not found. \"append\" always appends without searching."},
					},
					Required: []string{"js"},
				},
			},
		},
	},
}

// fnCallToOps converts the FunctionCall parts returned by Gemini into EditOp
// values that ApplyOps can execute.
func fnCallToOps(parts []*genai.Part) []EditOp {
	var ops []EditOp
	for _, p := range parts {
		fc := p.FunctionCall
		if fc == nil {
			continue
		}
		args := fc.Args
		str := func(key string) string {
			if v, ok := args[key]; ok {
				if s, ok := v.(string); ok {
					return s
				}
			}
			return ""
		}
		switch fc.Name {
		case "replace_text":
			ops = append(ops, EditOp{Op: "replace_text", OldText: str("old_text"), NewText: str("new_text")})
		case "replace_element":
			ops = append(ops, EditOp{Op: "replace_element", ID: str("id"), HTML: str("html")})
		case "set_attribute":
			ops = append(ops, EditOp{Op: "set_attribute", ID: str("id"), Attr: str("attr"), Value: str("value")})
		case "insert_html":
			ops = append(ops, EditOp{Op: "insert_html", ID: str("id"), Position: str("position"), HTML: str("html")})
		case "remove_element":
			ops = append(ops, EditOp{Op: "remove_element", ID: str("id")})
		case "update_style_block":
			ops = append(ops, EditOp{Op: "update_style_block", CSS: str("css")})
		case "patch_css_rule":
			ops = append(ops, EditOp{Op: "patch_css_rule", Selector: str("selector"), CSS: str("css"), Mode: str("mode")})
		case "patch_js_function":
			ops = append(ops, EditOp{Op: "patch_js_function", FunctionName: str("function_name"), JS: str("js"), Mode: str("mode")})
		}
	}
	return ops
}

type GeminiProvider struct {
	client      *genai.Client
	model       string
	inputPrice  float64 // USD per million input tokens
	outputPrice float64 // USD per million output tokens
}

func NewGeminiProvider(apiKey, modelName string, inputPrice, outputPrice float64) (*GeminiProvider, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("create gemini client: %w", err)
	}
	return &GeminiProvider{client: client, model: modelName, inputPrice: inputPrice, outputPrice: outputPrice}, nil
}

func (p *GeminiProvider) calcCost(inputTokens, outputTokens int32) float64 {
	return float64(inputTokens)/1_000_000*p.inputPrice + float64(outputTokens)/1_000_000*p.outputPrice
}

func (p *GeminiProvider) GeneratePage(ctx context.Context, req GenerateRequest, w io.Writer) (*UsageMetadata, error) {
	prompt, err := buildGeneratePrompt(req)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}

	start := time.Now()
	log.Printf("[ai/gemini] generate | model=%s prompt_chars=%d", p.model, len(prompt))

	var lastResp *genai.GenerateContentResponse
	for resp, err := range p.client.Models.GenerateContentStream(ctx, p.model, genai.Text(prompt), &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPromptGenerate}}},
	}) {
		if err != nil {
			if ctx.Err() != nil {
				return &UsageMetadata{}, nil
			}
			return nil, fmt.Errorf("gemini generate stream: %w", err)
		}
		lastResp = resp
		if _, werr := io.WriteString(w, extractGeminiText(resp)); werr != nil {
			return &UsageMetadata{}, nil // client disconnected
		}
	}

	elapsed := time.Since(start)
	var usage *UsageMetadata
	if lastResp != nil && lastResp.UsageMetadata != nil {
		usage = &UsageMetadata{
			InputTokens:  lastResp.UsageMetadata.PromptTokenCount,
			OutputTokens: lastResp.UsageMetadata.CandidatesTokenCount,
			Cost:         p.calcCost(lastResp.UsageMetadata.PromptTokenCount, lastResp.UsageMetadata.CandidatesTokenCount),
		}
		log.Printf("[ai/gemini] generate | elapsed=%s input_tokens=%d output_tokens=%d cost=$%.6f",
			elapsed, usage.InputTokens, usage.OutputTokens, usage.Cost)
	} else {
		usage = &UsageMetadata{}
		log.Printf("[ai/gemini] generate | elapsed=%s (no usage metadata)", elapsed)
	}
	return usage, nil
}

func (p *GeminiProvider) EditPage(ctx context.Context, currentHTML string, prompt string, w io.Writer) (*UsageMetadata, error) {
	return p.editWithTools(ctx, buildEditPrompt(currentHTML, prompt), currentHTML, w)
}

func (p *GeminiProvider) EditElement(ctx context.Context, currentHTML string, selector string, prompt string, w io.Writer) (*UsageMetadata, error) {
	return p.editWithTools(ctx, buildEditElementPrompt(currentHTML, selector, prompt), currentHTML, w)
}

// editWithTools calls Gemini with function-calling tools (mode=ANY) so the model
// returns edit operations instead of full HTML. The operations are applied to
// currentHTML and the result is written to w — preserving the existing SSE contract.
func (p *GeminiProvider) editWithTools(ctx context.Context, userMsg, currentHTML string, w io.Writer) (*UsageMetadata, error) {
	start := time.Now()
	log.Printf("[ai/gemini] edit-tools | model=%s prompt_chars=%d html_chars=%d", p.model, len(userMsg), len(currentHTML))

	resp, err := p.client.Models.GenerateContent(ctx, p.model, genai.Text(userMsg), &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPromptQuickEdit}}},
		Tools:             editTools,
		ToolConfig: &genai.ToolConfig{
			FunctionCallingConfig: &genai.FunctionCallingConfig{
				Mode: genai.FunctionCallingConfigModeAny,
			},
		},
	})
	elapsed := time.Since(start)
	if err != nil {
		log.Printf("[ai/gemini] edit-tools | elapsed=%s ERROR: %v", elapsed, err)
		if ctx.Err() != nil {
			return &UsageMetadata{}, nil
		}
		return nil, fmt.Errorf("gemini edit tools: %w", err)
	}

	var usage *UsageMetadata
	if resp.UsageMetadata != nil {
		usage = &UsageMetadata{
			InputTokens:  resp.UsageMetadata.PromptTokenCount,
			OutputTokens: resp.UsageMetadata.CandidatesTokenCount,
			Cost:         p.calcCost(resp.UsageMetadata.PromptTokenCount, resp.UsageMetadata.CandidatesTokenCount),
		}
		log.Printf("[ai/gemini] edit-tools | elapsed=%s input_tokens=%d output_tokens=%d cost=$%.6f",
			elapsed, usage.InputTokens, usage.OutputTokens, usage.Cost)
	} else {
		usage = &UsageMetadata{}
		log.Printf("[ai/gemini] edit-tools | elapsed=%s (no usage metadata)", elapsed)
	}

	// Collect all FunctionCall parts from all candidates.
	var parts []*genai.Part
	for _, cand := range resp.Candidates {
		if cand.Content != nil {
			parts = append(parts, cand.Content.Parts...)
		}
	}

	ops := fnCallToOps(parts)
	if len(ops) == 0 {
		log.Printf("[ai/tools] no function calls returned — falling back to current HTML unchanged")
		_, werr := io.WriteString(w, currentHTML)
		return usage, werr
	}

	log.Printf("[ai/tools] %d function call(s) returned", len(ops))
	for i, op := range ops {
		switch op.Op {
		case "replace_text":
			log.Printf("[ai/tools]   [%d] replace_text  old=%q  new=%q", i, truncate(op.OldText, 80), truncate(op.NewText, 80))
		case "replace_element":
			log.Printf("[ai/tools]   [%d] replace_element  id=%q  html(%d chars)", i, op.ID, len(op.HTML))
		case "set_attribute":
			log.Printf("[ai/tools]   [%d] set_attribute  id=%q  attr=%q  value=%q", i, op.ID, op.Attr, op.Value)
		case "insert_html":
			log.Printf("[ai/tools]   [%d] insert_html  id=%q  position=%q  html(%d chars)", i, op.ID, op.Position, len(op.HTML))
		case "remove_element":
			log.Printf("[ai/tools]   [%d] remove_element  id=%q", i, op.ID)
		case "update_style_block":
			log.Printf("[ai/tools]   [%d] update_style_block  css(%d chars)", i, len(op.CSS))
		case "patch_css_rule":
			log.Printf("[ai/tools]   [%d] patch_css_rule  selector=%q  mode=%q  css(%d chars)", i, op.Selector, op.Mode, len(op.CSS))
		case "patch_js_function":
			log.Printf("[ai/tools]   [%d] patch_js_function  fn=%q  mode=%q  js(%d chars)", i, op.FunctionName, op.Mode, len(op.JS))
		default:
			log.Printf("[ai/tools]   [%d] unknown op=%q", i, op.Op)
		}
	}

	newHTML, err := ApplyOps(currentHTML, ops)
	if err != nil {
		log.Printf("[ai/tools] apply ops error: %v", err)
		return nil, fmt.Errorf("apply ops: %w", err)
	}
	log.Printf("[ai/tools] ops applied successfully  html(%d -> %d chars)", len(currentHTML), len(newHTML))

	if _, werr := io.WriteString(w, newHTML); werr != nil {
		return usage, nil // client disconnected
	}
	return usage, nil
}

func (p *GeminiProvider) RecommendTemplates(ctx context.Context, product *model.ProductData, templates []*model.Template) ([]RankedTemplate, *UsageMetadata, error) {
	userPrompt, err := buildRecommendPrompt(product, templates)
	if err != nil {
		return nil, nil, err
	}

	start := time.Now()
	log.Printf("[ai/gemini] recommend | model=%s prompt_chars=%d templates=%d", p.model, len(userPrompt), len(templates))

	temp := float32(0.2)
	resp, err := p.client.Models.GenerateContent(ctx, p.model, genai.Text(userPrompt), &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPromptRecommend}}},
		Temperature:       &temp,
	})
	elapsed := time.Since(start)
	if err != nil {
		log.Printf("[ai/gemini] recommend | elapsed=%s ERROR: %v", elapsed, err)
		return nil, nil, fmt.Errorf("gemini recommend: %w", err)
	}

	text := extractGeminiText(resp)
	ranked, parseErr := parseRecommendResponse(text, templates)

	var usage *UsageMetadata
	if resp.UsageMetadata != nil {
		usage = &UsageMetadata{
			InputTokens:  resp.UsageMetadata.PromptTokenCount,
			OutputTokens: resp.UsageMetadata.CandidatesTokenCount,
			Cost:         p.calcCost(resp.UsageMetadata.PromptTokenCount, resp.UsageMetadata.CandidatesTokenCount),
		}
		log.Printf("[ai/gemini] recommend | elapsed=%s input_tokens=%d output_tokens=%d cost=$%.6f",
			elapsed, usage.InputTokens, usage.OutputTokens, usage.Cost)
	} else {
		log.Printf("[ai/gemini] recommend | elapsed=%s (no usage metadata)", elapsed)
	}

	return ranked, usage, parseErr
}

// truncate shortens s to at most n runes, appending "…" if cut.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

func extractGeminiText(resp *genai.GenerateContentResponse) string {
	for _, cand := range resp.Candidates {
		if cand.Content == nil {
			continue
		}
		for _, part := range cand.Content.Parts {
			if part.Text != "" {
				return part.Text
			}
		}
	}
	return ""
}
