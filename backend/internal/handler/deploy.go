package handler

import (
	"net/http"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/deployer"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

type DeployHandler struct {
	store    store.Store
	deployer deployer.Deployer
}

func NewDeployHandler(s store.Store, d deployer.Deployer) *DeployHandler {
	return &DeployHandler{store: s, deployer: d}
}

func (h *DeployHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	id := routeParam(r, "id")

	page, err := h.store.GetPage(r.Context(), id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusNotFound)
		return
	}

	assets := deployer.DeployAssets{HTML: page.HTML}
	publicURL, err := h.deployer.Deploy(r.Context(), id, assets)
	if err != nil {
		jsonError(w, "deploy failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	page.DeployURL = publicURL
	page.Status = model.PageStatusDeployed
	if err := h.store.UpdatePage(r.Context(), page); err != nil {
		jsonError(w, "update page failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonOK(w, map[string]string{"url": publicURL})
}
