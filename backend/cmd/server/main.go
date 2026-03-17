package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/config"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/handler"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/router"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/ai"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/deployer"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/editor"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/extractor"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/service/generator"
	templateSvc "github.com/hoangnc/ai-landing-page-builder/backend/internal/service/template"
	"github.com/hoangnc/ai-landing-page-builder/backend/internal/store"
)

func main() {
	cfg := config.Load()

	// Store
	db, err := store.NewSQLiteStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}

	// AI Provider
	var aiProvider ai.Provider
	switch cfg.AIProvider {
	case "anthropic":
		aiProvider = ai.NewAnthropicProvider(cfg.AnthropicKey, cfg.AnthropicModel)
	case "openai":
		aiProvider = ai.NewOpenAIProvider(cfg.OpenAIKey, cfg.OpenAIModel)
	default: // "gemini"
		p, err := ai.NewGeminiProvider(cfg.GeminiKey, cfg.GeminiModel, cfg.GeminiInputPrice, cfg.GeminiOutputPrice)
		if err != nil {
			log.Fatalf("init gemini provider: %v", err)
		}
		aiProvider = p
	}

	// Services
	tmplSvc := templateSvc.NewService(db, aiProvider)
	if err := tmplSvc.SeedTemplates(context.Background()); err != nil {
		log.Fatalf("seed templates: %v", err)
	}

	genSvc := generator.NewService(db, aiProvider, tmplSvc)
	editSvc := editor.NewService(db, aiProvider)
	deployerImpl := deployer.NewLocalDeployer(cfg.DeployedDir, cfg.PublicBaseURL)

	var ext extractor.Extractor
	if cfg.SourceBaseURL != "" {
		ext = extractor.NewHTTPExtractor(cfg.SourceBaseURL)
		log.Printf("Using HTTP extractor with source API: %s", cfg.SourceBaseURL)
	} else {
		ext = extractor.NewStubExtractor()
		log.Printf("SOURCE_BASE_URL not set — using stub extractor")
	}

	// Handlers
	handlers := router.Handlers{
		Product:  handler.NewProductHandler(ext, db),
		Template: handler.NewTemplateHandler(tmplSvc),
		Page:     handler.NewPageHandler(db, genSvc, editSvc),
		Deploy:   handler.NewDeployHandler(db, deployerImpl),
	}

	r := router.New(handlers, cfg.DeployedDir)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server: %v", err)
	}
}
