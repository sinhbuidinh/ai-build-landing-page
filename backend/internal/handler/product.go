package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/extractor"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

type ProductHandler struct {
	extractor extractor.Extractor
	store     store.Store
}

func NewProductHandler(e extractor.Extractor, s store.Store) *ProductHandler {
	return &ProductHandler{extractor: e, store: s}
}

func (h *ProductHandler) Extract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		jsonError(w, "url is required", http.StatusBadRequest)
		return
	}

	product, err := h.extractor.Extract(r.Context(), req.URL)
	if err != nil {
		jsonError(w, "extraction failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if product.ID == "" {
		product.ID = uuid.New().String()
	}
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}

	if err := h.store.SaveProduct(r.Context(), product); err != nil {
		jsonError(w, "save product failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonOK(w, product)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")
	product, err := h.store.GetProduct(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}
	jsonOK(w, product)
}

// helpers

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func routeParam(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

// ensure model import is used
var _ *model.ProductData
