package handler

import (
	"encoding/json"
	"net/http"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/ai"
	templateSvc "github.com/hoangnc/ai-landing-page-builder/backend/internal/service/template"
)

type TemplateHandler struct {
	svc *templateSvc.Service
}

func NewTemplateHandler(svc *templateSvc.Service) *TemplateHandler {
	return &TemplateHandler{svc: svc}
}

func (h *TemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	templates, err := h.svc.List(r.Context())
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if templates == nil {
		templates = []*model.Template{}
	}
	jsonOK(w, templates)
}

type recommendResponse struct {
	Templates []ai.RankedTemplate `json:"templates"`
	Usage     *ai.UsageMetadata   `json:"usage,omitempty"`
}

func (h *TemplateHandler) Recommend(w http.ResponseWriter, r *http.Request) {
	var product model.ProductData
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		jsonError(w, "invalid product data", http.StatusBadRequest)
		return
	}

	ranked, usage, err := h.svc.Recommend(r.Context(), &product)
	if err != nil {
		jsonError(w, "recommendation failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonOK(w, recommendResponse{Templates: ranked, Usage: usage})
}
