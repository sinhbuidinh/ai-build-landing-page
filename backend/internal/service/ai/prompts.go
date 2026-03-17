package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"text/template"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
)

const systemPromptGenerate = `You are an expert front-end web developer specializing in high-converting product landing pages.
Your task is to generate a complete, self-contained, beautiful landing page as a single HTML file.
- Include all CSS inside a <style> tag in the <head>.
- Include any JavaScript inside a <script> tag at the end of <body>.
- Use modern, responsive design with tasteful animations.
- Every significant HTML element MUST have a unique, meaningful id attribute using the pattern {section}-{element} (e.g. hero-title, nav-brand, cta-price, feature-1, gallery-img-2). Preserve the id naming pattern from the base template.
- If the product has Options or Variants, replace the variant selector placeholders in the template with real option names and values. Use button groups (not <select> dropdowns) styled to match the template theme. Each option group should have its own id (variant-group-1, variant-group-2, etc.) and each option button its own id (variant-opt-1a, variant-opt-1b, etc.).
- Output ONLY the raw HTML document starting with <!DOCTYPE html>. No markdown, no code fences, no explanation.`

const systemPromptEdit = `You are an expert front-end web developer. 
You will receive an existing HTML landing page and a user instruction.
Apply the instruction to update the page.
- Preserve all existing id attributes on elements. Do not rename or remove any id.
- Any new elements you add must also have unique, meaningful id attributes.
Output ONLY the complete updated HTML document. No markdown, no code fences, no explanation.`

const systemPromptElementEdit = `You are an expert front-end web developer.
You will receive an HTML landing page, a CSS selector identifying one element, and a user instruction.
Apply the instruction ONLY to the identified element and its children. Keep everything else unchanged.
- Preserve all existing id attributes. Do not rename or remove any id.
- Any new elements you add must also have unique, meaningful id attributes.
Output ONLY the complete updated HTML document. No markdown, no code fences, no explanation.`

const systemPromptRecommend = `You are a UI/UX expert. Given product data and a list of landing page templates, 
rank the templates by how well they suit the product. Return a JSON array only.`

// systemPromptQuickEdit is used by the Gemini provider when EditPage / EditElement
// are invoked with function-calling mode. The model must call the supplied tools
// instead of outputting HTML text, keeping output tokens minimal.
const systemPromptQuickEdit = `You are an expert front-end web developer.
You will receive an HTML landing page and a user instruction.
Use the provided tools to make the minimal set of changes to fulfill the instruction.
- Always preserve existing id attributes on every element you touch. New elements must also have unique, meaningful id attributes.
- Prefer replace_text for plain copy/text-only changes.
- Prefer replace_element for structural or content changes to a known element.
- Prefer set_attribute to update a single attribute (src, href, class, style, etc.) on a known element.
- Use insert_html to add new sections or elements — pick the position (beforebegin, afterend, afterbegin, beforeend) relative to the nearest known id.
- Use remove_element to delete an unwanted section or element by id.
- Prefer patch_css_rule when only one CSS selector needs to change; it is faster and safer than rewriting the full stylesheet. Use mode "merge" to add/update individual properties, mode "replace" to rewrite the entire rule body.
- Use update_style_block only when many selectors change simultaneously or the structure of the stylesheet itself needs to change.
- Prefer patch_js_function to add a new JS function or replace an existing one by name; set function_name to the function to replace (mode "replace") or omit it / use mode "append" to add a new snippet.
- You may call multiple tools in one turn to satisfy the instruction.`

var generateTmpl = template.Must(template.New("generate").Parse(`
Generate a complete product landing page HTML for the following product.
Use the provided template HTML as your structural starting point — keep the section structure but replace all placeholder content with real product content.

## Product Data
Name: {{.Product.Name}}
Brand: {{.Product.Brand}}
Category: {{.Product.Category}}
Price: {{.Product.Price}} {{.Product.Currency}}
Rating: {{.Product.Rating}} ({{.Product.ReviewCount}} reviews)

Description:
{{.Product.Description}}

Attributes:
{{range $k, $v := .Product.Attributes}}- {{$k}}: {{$v}}
{{end}}
{{- if .Product.Options}}
Options (product variants — replace the variant selector placeholders with these):
{{range .Product.Options}}- {{.Name}}: {{range .Values}}{{.}}, {{end}}
{{end}}
{{- end}}
{{- if .Product.Variants}}
Variants (use for pricing and availability per selection):
{{range .Product.Variants}}- ID: {{.ID}}{{if .SKU}} | SKU: {{.SKU}}{{end}} | Price: {{.Price}}{{if .CompareAtPrice}} (was {{.CompareAtPrice}}){{end}}{{range $k, $v := .OptionValues}} | {{$k}}: {{$v}}{{end}}
{{end}}
{{- end}}
Images (use these URLs directly in img tags):
{{range .Product.Images}}- {{.}}
{{end}}

## Base Template HTML
{{.TemplateHTML}}
`))

var recommendTmpl = template.Must(template.New("recommend").Parse(`
Rank these templates for the following product. Return ONLY a JSON array of objects with keys: "id", "score" (0-100), "reason".

Product: {{.Name}} ({{.Category}}, {{.Brand}})
Description: {{.Description}}

Templates:
{{range .Templates}}
- id: "{{.ID}}", name: "{{.Name}}", description: "{{.Description}}", category: "{{.Category}}"
{{end}}
`))

func buildGeneratePrompt(req GenerateRequest) (string, error) {
	var buf bytes.Buffer
	if err := generateTmpl.Execute(&buf, req); err != nil {
		return "", err
	}
	prompt := buf.String()
	log.Printf("[ai/prompt] generate | system(%d chars): %q", len(systemPromptGenerate), systemPromptGenerate)
	log.Printf("[ai/prompt] generate | user(%d chars):\n%s", len(prompt), prompt)
	return prompt, nil
}

func buildEditPrompt(currentHTML, prompt string) string {
	result := fmt.Sprintf("Current page HTML:\n```html\n%s\n```\n\nUser instruction: %s", currentHTML, prompt)
	log.Printf("[ai/prompt] edit | system(%d chars): %q", len(systemPromptEdit), systemPromptEdit)
	log.Printf("[ai/prompt] edit | user(%d chars):\n%s", len(result), result)
	return result
}

func buildEditElementPrompt(currentHTML, selector, prompt string) string {
	result := fmt.Sprintf(
		"Current page HTML:\n```html\n%s\n```\n\nTarget element CSS selector: %s\n\nUser instruction: %s",
		currentHTML, selector, prompt,
	)
	log.Printf("[ai/prompt] edit-element | system(%d chars): %q", len(systemPromptElementEdit), systemPromptElementEdit)
	log.Printf("[ai/prompt] edit-element | user(%d chars):\n%s", len(result), result)
	return result
}

type recommendInput struct {
	*model.ProductData
	Templates []*model.Template
}

func buildRecommendPrompt(product *model.ProductData, templates []*model.Template) (string, error) {
	var buf bytes.Buffer
	if err := recommendTmpl.Execute(&buf, recommendInput{product, templates}); err != nil {
		return "", err
	}
	prompt := buf.String()
	log.Printf("[ai/prompt] recommend | system(%d chars): %q", len(systemPromptRecommend), systemPromptRecommend)
	log.Printf("[ai/prompt] recommend | user(%d chars):\n%s", len(prompt), prompt)
	return prompt, nil
}

type rankResult struct {
	ID     string  `json:"id"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

func parseRecommendResponse(raw string, templates []*model.Template) ([]RankedTemplate, error) {
	// Find JSON array in response
	start := -1
	for i, c := range raw {
		if c == '[' {
			start = i
			break
		}
	}
	if start == -1 {
		return nil, fmt.Errorf("no JSON array in recommendation response")
	}
	end := len(raw)
	for i := len(raw) - 1; i >= 0; i-- {
		if raw[i] == ']' {
			end = i + 1
			break
		}
	}

	var results []rankResult
	if err := json.Unmarshal([]byte(raw[start:end]), &results); err != nil {
		return nil, fmt.Errorf("parse recommendation JSON: %w", err)
	}

	templateByID := make(map[string]*model.Template, len(templates))
	for _, t := range templates {
		templateByID[t.ID] = t
	}

	ranked := make([]RankedTemplate, 0, len(results))
	for _, r := range results {
		if t, ok := templateByID[r.ID]; ok {
			ranked = append(ranked, RankedTemplate{
				Template: t,
				Score:    r.Score,
				Reason:   r.Reason,
			})
		}
	}
	return ranked, nil
}
