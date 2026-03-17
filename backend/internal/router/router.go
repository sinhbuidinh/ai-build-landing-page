package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/handler"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/middleware"
)

type Handlers struct {
	Product  *handler.ProductHandler
	Template *handler.TemplateHandler
	Page     *handler.PageHandler
	Deploy   *handler.DeployHandler
}

func New(h Handlers, deployedDir string) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Post("/products/extract", h.Product.Extract)
		r.Get("/products/{id}", h.Product.Get)

		r.Get("/templates", h.Template.List)
		r.Post("/templates/recommend", h.Template.Recommend)

		r.Get("/pages", h.Page.List)
		r.Post("/pages/generate", h.Page.Generate)
		r.Get("/pages/{id}", h.Page.Get)
		r.Delete("/pages/{id}", h.Page.Delete)
		r.Get("/pages/{id}/costs", h.Page.GetCosts)
		r.Post("/pages/{id}/edit/global", h.Page.EditGlobal)
		r.Post("/pages/{id}/edit/element", h.Page.EditElement)
		r.Put("/pages/{id}/element", h.Page.UpdateElementDirect)
		r.Post("/pages/{id}/deploy", h.Deploy.Deploy)
	})

	// Serve deployed static sites — StripPrefix without trailing slash so chi's
	// wildcard (which includes the leading /) maps correctly to the file system.
	r.Handle("/sites/*", http.StripPrefix("/sites", http.FileServer(http.Dir(deployedDir))))

	return r
}
