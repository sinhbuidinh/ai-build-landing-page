package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/editor"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/generator"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

type PageHandler struct {
	store        store.Store
	generatorSvc *generator.Service
	editorSvc    *editor.Service
}

func NewPageHandler(s store.Store, g *generator.Service, e *editor.Service) *PageHandler {
	return &PageHandler{store: s, generatorSvc: g, editorSvc: e}
}

func (h *PageHandler) List(w http.ResponseWriter, r *http.Request) {
	pages, err := h.store.ListPages(r.Context())
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if pages == nil {
		pages = []*model.Page{}
	}
	jsonOK(w, pages)
}

func (h *PageHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	page, err := h.store.GetPage(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	jsonOK(w, page)
}

func (h *PageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	if err := h.store.DeletePage(r.Context(), id); err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Generate streams the generated page HTML via SSE, then returns the page ID and usage in a final event.
func (h *PageHandler) Generate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProductID  string `json:"product_id"`
		TemplateID string `json:"template_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" || req.TemplateID == "" {
		jsonError(w, "product_id and template_id are required", http.StatusBadRequest)
		return
	}

	setupSSE(w)
	flusher := w.(http.Flusher)

	pageID, usage, err := h.generatorSvc.GenerateStream(r.Context(), req.ProductID, req.TemplateID, &sseWriter{w: w, flusher: flusher})
	if err != nil {
		sseEvent(w, flusher, "error", err.Error())
		return
	}

	donePayload, _ := json.Marshal(map[string]interface{}{
		"page_id": pageID,
		"usage":   usage,
	})
	sseEvent(w, flusher, "done", string(donePayload))
}

// EditGlobal streams AI rewrite of the entire page.
func (h *PageHandler) EditGlobal(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Prompt == "" {
		jsonError(w, "prompt is required", http.StatusBadRequest)
		return
	}

	setupSSE(w)
	flusher := w.(http.Flusher)

	usage, err := h.editorSvc.EditGlobalStream(r.Context(), id, req.Prompt, &sseWriter{w: w, flusher: flusher})
	if err != nil {
		sseEvent(w, flusher, "error", err.Error())
		return
	}

	donePayload, _ := json.Marshal(map[string]interface{}{"usage": usage})
	sseEvent(w, flusher, "done", string(donePayload))
}

// EditElement streams AI edit of a specific DOM element.
func (h *PageHandler) EditElement(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	var req struct {
		Selector string `json:"selector"`
		Prompt   string `json:"prompt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Selector == "" || req.Prompt == "" {
		jsonError(w, "selector and prompt are required", http.StatusBadRequest)
		return
	}

	setupSSE(w)
	flusher := w.(http.Flusher)

	usage, err := h.editorSvc.EditElementStream(r.Context(), id, req.Selector, req.Prompt, &sseWriter{w: w, flusher: flusher})
	if err != nil {
		sseEvent(w, flusher, "error", err.Error())
		return
	}

	donePayload, _ := json.Marshal(map[string]interface{}{"usage": usage})
	sseEvent(w, flusher, "done", string(donePayload))
}

// GetCosts returns all saved AI cost entries for a page plus aggregated totals.
func (h *PageHandler) GetCosts(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	summary, err := h.store.GetPageCostSummary(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, summary)
}

// UpdateElementDirect handles manual (non-AI) HTML updates to a page.
func (h *PageHandler) UpdateElementDirect(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	var req struct {
		HTML string `json:"html"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.HTML == "" {
		jsonError(w, "html is required", http.StatusBadRequest)
		return
	}

	if err := h.editorSvc.UpdateElementDirect(r.Context(), id, req.HTML); err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonOK(w, map[string]string{"status": "ok"})
}

// SSE helpers

func setupSSE(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
}

func sseEvent(w http.ResponseWriter, f http.Flusher, event, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	f.Flush()
}

// sseWriter wraps ResponseWriter to flush after every Write call,
// producing a stream of SSE "chunk" events.
type sseWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

func (s *sseWriter) Write(p []byte) (int, error) {
	escaped := jsonEscapeString(string(p))
	fmt.Fprintf(s.w, "event: chunk\ndata: %s\n\n", escaped)
	s.flusher.Flush()
	return len(p), nil
}

func jsonEscapeString(v string) string {
	b, _ := json.Marshal(v)
	// json.Marshal wraps in quotes; strip them for SSE data field
	return string(b[1 : len(b)-1])
}
