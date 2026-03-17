package ai

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// EditOp represents a single targeted edit to an HTML document.
type EditOp struct {
	// Op is one of: replace_text, replace_element, set_attribute,
	//               insert_html, remove_element, update_style_block,
	//               patch_css_rule, patch_js_function.
	Op string

	// replace_text
	OldText string
	NewText string

	// replace_element / set_attribute / insert_html / remove_element
	ID       string
	HTML     string // replace_element, insert_html: HTML content
	Attr     string // set_attribute: attribute name
	Value    string // set_attribute: attribute value
	Position string // insert_html: beforebegin|afterend|afterbegin|beforeend

	// update_style_block / patch_css_rule
	CSS string

	// patch_css_rule
	Selector string // CSS selector to target (e.g. ".hero", "#main-title", "h1")

	// patch_js_function
	FunctionName string // name of the JS function to find and replace
	JS           string // full JS code (function definition or any snippet)

	// patch_css_rule / patch_js_function
	// CSS: "merge" (default) | "replace"
	// JS:  "replace" (default, find-and-replace or append-if-missing) | "append"
	Mode string
}

// ApplyOps applies a sequence of edit operations to the given HTML document and
// returns the updated HTML. Operations are applied in order; an error from one
// op causes the whole call to fail so callers always have a consistent document.
func ApplyOps(doc string, ops []EditOp) (string, error) {
	var err error
	for i, op := range ops {
		switch op.Op {
		case "replace_text":
			doc, err = applyReplaceText(doc, op)
		case "replace_element":
			doc, err = applyReplaceElement(doc, op)
		case "set_attribute":
			doc, err = applySetAttribute(doc, op)
		case "insert_html":
			doc, err = applyInsertHTML(doc, op)
		case "remove_element":
			doc, err = applyRemoveElement(doc, op)
		case "update_style_block":
			doc, err = applyUpdateStyleBlock(doc, op)
		case "patch_css_rule":
			doc, err = applyPatchCSSRule(doc, op)
		case "patch_js_function":
			doc, err = applyPatchJSFunction(doc, op)
		default:
			err = fmt.Errorf("unknown op %q", op.Op)
		}
		if err != nil {
			return "", fmt.Errorf("op[%d] %q: %w", i, op.Op, err)
		}
	}
	return doc, nil
}

// applyReplaceText does a single case-sensitive find-and-replace on the raw HTML string.
func applyReplaceText(doc string, op EditOp) (string, error) {
	if op.OldText == "" {
		return "", fmt.Errorf("old_text is required")
	}
	if !strings.Contains(doc, op.OldText) {
		return "", fmt.Errorf("old_text %q not found in document", op.OldText)
	}
	return strings.Replace(doc, op.OldText, op.NewText, 1), nil
}

// applyReplaceElement finds the element with the given id and replaces its
// entire outerHTML with op.HTML using golang.org/x/net/html.
func applyReplaceElement(doc string, op EditOp) (string, error) {
	if op.ID == "" {
		return "", fmt.Errorf("id is required")
	}
	if op.HTML == "" {
		return "", fmt.Errorf("html is required")
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	target := findByID(root, op.ID)
	if target == nil {
		return "", fmt.Errorf("element with id %q not found", op.ID)
	}

	// Parse the replacement snippet in the context of the target's parent tag.
	replacementNodes, err := parseFragment(op.HTML, target.Parent)
	if err != nil {
		return "", fmt.Errorf("parse replacement html: %w", err)
	}

	// Insert replacement nodes before target, then remove target.
	parent := target.Parent
	for _, n := range replacementNodes {
		parent.InsertBefore(n, target)
	}
	parent.RemoveChild(target)

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// applySetAttribute finds the element with the given id and sets (or adds)
// the specified attribute to the given value.
func applySetAttribute(doc string, op EditOp) (string, error) {
	if op.ID == "" || op.Attr == "" {
		return "", fmt.Errorf("id and attr are required")
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	target := findByID(root, op.ID)
	if target == nil {
		return "", fmt.Errorf("element with id %q not found", op.ID)
	}

	// Update existing attribute or append a new one.
	for i, a := range target.Attr {
		if a.Key == op.Attr {
			target.Attr[i].Val = op.Value
			goto render
		}
	}
	target.Attr = append(target.Attr, html.Attribute{Key: op.Attr, Val: op.Value})

render:
	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// findByID walks the node tree and returns the first element whose "id"
// attribute equals id, or nil if not found.
func findByID(n *html.Node, id string) *html.Node {
	if n.Type == html.ElementNode {
		for _, a := range n.Attr {
			if a.Key == "id" && a.Val == id {
				return n
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findByID(c, id); found != nil {
			return found
		}
	}
	return nil
}

// applyInsertHTML inserts an HTML fragment adjacent to the element with the
// given id. Position mirrors the browser insertAdjacentHTML API:
//
//	beforebegin — before the element itself
//	afterend    — after the element itself
//	afterbegin  — inside the element, before its first child
//	beforeend   — inside the element, after its last child
func applyInsertHTML(doc string, op EditOp) (string, error) {
	if op.ID == "" {
		return "", fmt.Errorf("id is required")
	}
	if op.HTML == "" {
		return "", fmt.Errorf("html is required")
	}
	validPositions := map[string]bool{
		"beforebegin": true,
		"afterend":    true,
		"afterbegin":  true,
		"beforeend":   true,
	}
	if !validPositions[op.Position] {
		return "", fmt.Errorf("position must be one of beforebegin, afterend, afterbegin, beforeend; got %q", op.Position)
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	target := findByID(root, op.ID)
	if target == nil {
		return "", fmt.Errorf("element with id %q not found", op.ID)
	}

	// Choose parse context: parent tag for outer positions, target tag for inner.
	var ctx *html.Node
	switch op.Position {
	case "beforebegin", "afterend":
		ctx = target.Parent
	case "afterbegin", "beforeend":
		ctx = target
	}
	nodes, err := parseFragment(op.HTML, ctx)
	if err != nil {
		return "", fmt.Errorf("parse html fragment: %w", err)
	}

	switch op.Position {
	case "beforebegin":
		for _, n := range nodes {
			target.Parent.InsertBefore(n, target)
		}
	case "afterend":
		ref := target.NextSibling
		for _, n := range nodes {
			target.Parent.InsertBefore(n, ref)
		}
	case "afterbegin":
		ref := target.FirstChild
		for _, n := range nodes {
			target.InsertBefore(n, ref)
		}
	case "beforeend":
		for _, n := range nodes {
			target.AppendChild(n)
		}
	}

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// applyRemoveElement removes the element with the given id from the document.
func applyRemoveElement(doc string, op EditOp) (string, error) {
	if op.ID == "" {
		return "", fmt.Errorf("id is required")
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	target := findByID(root, op.ID)
	if target == nil {
		return "", fmt.Errorf("element with id %q not found", op.ID)
	}

	target.Parent.RemoveChild(target)

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// applyUpdateStyleBlock replaces the text content of the first <style> element
// with op.CSS. This lets the model rewrite the entire stylesheet without
// needing to target individual lines.
func applyUpdateStyleBlock(doc string, op EditOp) (string, error) {
	if op.CSS == "" {
		return "", fmt.Errorf("css is required")
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	styleNode := findByTag(root, "style")
	if styleNode == nil {
		return "", fmt.Errorf("no <style> element found in document")
	}

	// Remove all existing child nodes (text with CSS).
	for c := styleNode.FirstChild; c != nil; {
		next := c.NextSibling
		styleNode.RemoveChild(c)
		c = next
	}
	styleNode.AppendChild(&html.Node{Type: html.TextNode, Data: op.CSS})

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// findByTag walks the node tree and returns the first element with the given
// tag name, or nil if not found.
func findByTag(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findByTag(c, tag); found != nil {
			return found
		}
	}
	return nil
}

// applyPatchCSSRule finds the CSS rule matching op.Selector inside the first
// <style> element and either merges individual declarations (mode "merge",
// default) or replaces the entire rule body (mode "replace"). If the selector
// is not found a new rule is appended to the stylesheet.
func applyPatchCSSRule(doc string, op EditOp) (string, error) {
	if op.Selector == "" {
		return "", fmt.Errorf("selector is required")
	}
	if op.CSS == "" {
		return "", fmt.Errorf("css is required")
	}
	mode := op.Mode
	if mode == "" {
		mode = "merge"
	}
	if mode != "merge" && mode != "replace" {
		return "", fmt.Errorf("mode must be merge or replace, got %q", mode)
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	styleNode := findByTag(root, "style")
	if styleNode == nil {
		return "", fmt.Errorf("no <style> element found in document")
	}

	cssText := styleNodeText(styleNode)
	newCSS, err := patchCSSText(cssText, op.Selector, op.CSS, mode)
	if err != nil {
		return "", err
	}

	replaceNodeText(styleNode, newCSS)

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// patchCSSText finds the CSS rule for selector in cssText and updates it.
// mode "merge" updates/adds individual declarations; mode "replace" rewrites
// the whole rule body. If the selector is not found a new rule is appended.
func patchCSSText(cssText, selector, declarations, mode string) (string, error) {
	escapedSel := regexp.QuoteMeta(strings.TrimSpace(selector))
	re, err := regexp.Compile(`(?m)` + escapedSel + `\s*\{`)
	if err != nil {
		return "", fmt.Errorf("compile selector pattern: %w", err)
	}

	loc := re.FindStringIndex(cssText)
	if loc == nil {
		// Selector not found — append a new rule.
		newRule := fmt.Sprintf("\n%s {\n  %s\n}", strings.TrimSpace(selector), strings.TrimSpace(declarations))
		return cssText + newRule, nil
	}

	// loc[1] is the position just after '{'. Count braces to find the end.
	depth := 1
	i := loc[1]
	for i < len(cssText) && depth > 0 {
		switch cssText[i] {
		case '{':
			depth++
		case '}':
			depth--
		}
		i++
	}
	if depth != 0 {
		return "", fmt.Errorf("unmatched braces for selector %q", selector)
	}
	// cssText[loc[0]:i] is the full rule including closing '}'.

	if mode == "replace" {
		newRule := fmt.Sprintf("%s {\n  %s\n}", strings.TrimSpace(selector), strings.TrimSpace(declarations))
		return cssText[:loc[0]] + newRule + cssText[i:], nil
	}

	// merge: parse existing declarations and overlay new ones.
	existingDecls := cssText[loc[1] : i-1] // between '{' and '}'
	merged := mergeCSSDeclrs(existingDecls, declarations)
	newRule := fmt.Sprintf("%s {\n%s}", strings.TrimSpace(selector), merged)
	return cssText[:loc[0]] + newRule + cssText[i:], nil
}

// mergeCSSDeclrs parses existing and additional CSS declarations and merges
// them. Properties in additional override those in existing; order is preserved
// with new properties appended at the end.
func mergeCSSDeclrs(existing, additional string) string {
	type prop struct{ key, val string }

	parse := func(s string) []prop {
		var out []prop
		for _, decl := range strings.Split(s, ";") {
			decl = strings.TrimSpace(decl)
			if decl == "" {
				continue
			}
			idx := strings.Index(decl, ":")
			if idx < 0 {
				continue
			}
			k := strings.TrimSpace(decl[:idx])
			v := strings.TrimSpace(decl[idx+1:])
			if k != "" {
				out = append(out, prop{k, v})
			}
		}
		return out
	}

	existProps := parse(existing)
	addlProps := parse(additional)

	addlMap := make(map[string]string, len(addlProps))
	for _, p := range addlProps {
		addlMap[p.key] = p.val
	}

	seen := make(map[string]bool, len(existProps))
	var result []prop
	for _, p := range existProps {
		if newVal, ok := addlMap[p.key]; ok {
			result = append(result, prop{p.key, newVal})
		} else {
			result = append(result, p)
		}
		seen[p.key] = true
	}
	for _, p := range addlProps {
		if !seen[p.key] {
			result = append(result, p)
		}
	}

	var sb strings.Builder
	for _, p := range result {
		fmt.Fprintf(&sb, "  %s: %s;\n", p.key, p.val)
	}
	return sb.String()
}

// applyPatchJSFunction finds the JS function named op.FunctionName inside the
// first <script> element and replaces it with op.JS (mode "replace", default).
// If the function is not found in the script, op.JS is appended. Mode "append"
// always appends without searching, which is also the behaviour when
// op.FunctionName is empty.
func applyPatchJSFunction(doc string, op EditOp) (string, error) {
	if op.JS == "" {
		return "", fmt.Errorf("js is required")
	}
	mode := op.Mode
	if mode == "" {
		mode = "replace"
	}
	if mode != "replace" && mode != "append" {
		return "", fmt.Errorf("mode must be replace or append, got %q", mode)
	}

	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	scriptNode := findByTag(root, "script")
	if scriptNode == nil {
		return "", fmt.Errorf("no <script> element found in document")
	}

	jsText := styleNodeText(scriptNode) // same helper works for any text-content node
	var newJS string
	if op.FunctionName != "" && mode == "replace" {
		var replaced bool
		newJS, replaced = replaceJSFunction(jsText, op.FunctionName, op.JS)
		if !replaced {
			newJS = jsText + "\n\n" + strings.TrimSpace(op.JS)
		}
	} else {
		newJS = jsText + "\n\n" + strings.TrimSpace(op.JS)
	}

	replaceNodeText(scriptNode, newJS)

	var buf bytes.Buffer
	if err := html.Render(&buf, root); err != nil {
		return "", fmt.Errorf("render html: %w", err)
	}
	return buf.String(), nil
}

// replaceJSFunction locates the function named fnName inside jsText using a
// set of common definition patterns and replaces it with newFn. Returns the
// updated JS and true on success, or the original JS and false if not found.
func replaceJSFunction(jsText, fnName, newFn string) (string, bool) {
	escaped := regexp.QuoteMeta(fnName)
	// Match: [async] function name( …  OR  const/let/var name = [async] [function] (
	patterns := []string{
		`(?:async\s+)?function\s+` + escaped + `\s*\(`,
		`(?:const|let|var)\s+` + escaped + `\s*=\s*(?:async\s+)?(?:function\s*)?\(`,
	}

	for _, pat := range patterns {
		re, err := regexp.Compile(pat)
		if err != nil {
			continue
		}
		loc := re.FindStringIndex(jsText)
		if loc == nil {
			continue
		}

		// Skip past the balanced parameter list to find the body's opening '{'.
		parenOpen := strings.Index(jsText[loc[0]:], "(")
		if parenOpen < 0 {
			continue
		}
		j := loc[0] + parenOpen + 1
		depth := 1
		for j < len(jsText) && depth > 0 {
			switch jsText[j] {
			case '(':
				depth++
			case ')':
				depth--
			}
			j++
		}
		// j is now right after the closing ')'. Find the next '{'.
		braceRel := strings.Index(jsText[j:], "{")
		if braceRel < 0 {
			continue
		}
		braceStart := j + braceRel

		// Count braces from braceStart to find the end of the function body.
		depth = 1
		k := braceStart + 1
		for k < len(jsText) && depth > 0 {
			switch jsText[k] {
			case '{':
				depth++
			case '}':
				depth--
			}
			k++
		}
		if depth != 0 {
			continue
		}
		// jsText[loc[0]:k] is the complete function definition.
		return jsText[:loc[0]] + strings.TrimSpace(newFn) + jsText[k:], true
	}
	return jsText, false
}

// styleNodeText collects the concatenated text content of all child TextNodes
// of n (the same helper is used for both <style> and <script> elements).
func styleNodeText(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			sb.WriteString(c.Data)
		}
	}
	return sb.String()
}

// replaceNodeText removes all children of n and inserts a single text node.
func replaceNodeText(n *html.Node, text string) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		n.RemoveChild(c)
		c = next
	}
	n.AppendChild(&html.Node{Type: html.TextNode, Data: text})
}

// structuralTags cannot act as fragment-parse contexts and must fall back to div.
var structuralTags = map[string]bool{"html": true, "head": true, "body": true}

// parseFragment parses an HTML snippet in the context of the given parent node
// and returns the resulting child nodes.
//
// html.ParseFragment requires the context node to have consistent Data and
// DataAtom fields (i.e. DataAtom must equal atom.Lookup(Data)). Nodes produced
// by html.Parse always satisfy this, so we copy both fields from the parent.
// For structural tags (html/head/body) we fall back to a div context because
// those are not valid fragment-parse contexts.
func parseFragment(snippet string, parent *html.Node) ([]*html.Node, error) {
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	if parent != nil && parent.Type == html.ElementNode && !structuralTags[parent.Data] {
		ctx.Data = parent.Data
		ctx.DataAtom = parent.DataAtom
	}
	nodes, err := html.ParseFragment(strings.NewReader(snippet), ctx)
	if err != nil {
		return nil, err
	}
	// Detach nodes from the temporary fragment parent.
	for _, n := range nodes {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
	}
	return nodes, nil
}
