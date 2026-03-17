# AI-Powered Product Landing Page Builder

A full-stack application that turns any product URL into a polished, AI-generated landing page — with interactive editing and one-click deployment.

## Features

- **Automated Product Extraction** — Paste a product URL; the backend extracts name, description, price, images, and attributes automatically.
- **AI Template Recommendation** — The AI ranks the available landing page templates by suitability for the extracted product.
- **AI Page Generation** — One click generates a complete, self-contained HTML/CSS/JS landing page, streamed live to your browser.
- **Global Prompt Editing** — Describe changes in plain language ("make the hero dark and add a countdown") and the AI rewrites the entire page.
- **Element-Level Editing** — Click any element in the live preview to open a side panel. Edit it manually or give the AI a targeted prompt scoped to just that component.
- **One-Click Deployment** — Deploy the finished page to a static hosting target and get a live public URL instantly.

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.22+, chi router, modernc SQLite |
| AI | Google Gemini (default), OpenAI GPT-4o, or Anthropic Claude (configurable) |
| Frontend | React 18, TypeScript, Vite, Shopify Polaris |
| State | Zustand |
| Streaming | Server-Sent Events (SSE) |
| Deployment | Local static file server (pluggable to S3 / GCS / Cloudflare) |

## Project Structure

```
ai-landing-page-builder/
  backend/
    cmd/server/main.go              # Entry point
    internal/
      config/                       # Env-based config
      handler/                      # HTTP handlers (product, template, page, deploy)
      middleware/                   # Logging, recovery
      model/                        # ProductData, Template, Page structs
      router/                       # chi router wiring
      service/
        ai/                         # Provider interface + OpenAI & Anthropic adapters
        deployer/                   # Deployer interface + local implementation
        editor/                     # Global and element-level AI editing
        extractor/                  # Extractor interface + stub
        generator/                  # AI page generation pipeline
        template/                   # Template listing and AI recommendation
      store/                        # SQLite store (swappable to Postgres)
    templates/                      # Built-in HTML templates
      minimal/
      hero/
      showcase/
  frontend/
    src/
      api/                          # Typed API client + SSE helpers
      components/                   # ProductInput, TemplateGallery, PagePreview, etc.
      pages/                        # DashboardPage, BuilderPage, EditorPage
      store/                        # Zustand page store
  Makefile
```

## Getting Started

### Prerequisites

- Go 1.22+
- Node.js 18+
- An OpenAI or Anthropic API key

### 1. Configure the backend

```bash
cd backend
cp .env.example .env
```

Open `backend/.env` and set your API key:

```env
# Choose your AI provider: gemini (default) | openai | anthropic
AI_PROVIDER=gemini

# Google Gemini
GEMINI_API_KEY=AIza...

# OpenAI (if AI_PROVIDER=openai)
# OPENAI_API_KEY=sk-...

# Anthropic (if AI_PROVIDER=anthropic)
# ANTHROPIC_API_KEY=sk-ant-...
```

### 2. Start the backend

```bash
cd backend
go run ./cmd/server
# Server starts on :8080
```

### 3. Start the frontend

```bash
cd frontend
npm install
npm run dev
# App opens at http://localhost:5173
```

Or run both with one command from the root:

```bash
make dev
```

### Running with Docker

Ensure `backend/.env` exists (copy from `backend/.env.example`) and set your AI provider and API key(s). Then from the repo root:

```bash
docker compose up --build
```

- **Backend** API: http://localhost:8080  
- **Frontend** app: http://localhost:5176  

Data and deployed pages are stored in Docker volumes (`backend_data`, `backend_deployed`). To stop: `docker compose down`.

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/products/extract` | Extract product data from a URL |
| GET | `/api/templates` | List available templates |
| POST | `/api/templates/recommend` | AI-rank templates for a product |
| POST | `/api/pages/generate` | Generate a page (SSE stream) |
| GET | `/api/pages` | List all pages |
| GET | `/api/pages/:id` | Get a single page |
| DELETE | `/api/pages/:id` | Delete a page |
| POST | `/api/pages/:id/edit/global` | AI rewrite entire page (SSE stream) |
| POST | `/api/pages/:id/edit/element` | AI edit one element (SSE stream) |
| PUT | `/api/pages/:id/element` | Manual HTML update |
| POST | `/api/pages/:id/deploy` | Deploy page, returns `{ url }` |

Deployed pages are served at `/sites/{page_id}/`.

## Plugging In Your Extractor

The product extraction module is designed to be swapped out. Implement the `Extractor` interface and replace the stub in `cmd/server/main.go`:

```go
// internal/service/extractor/extractor.go
type Extractor interface {
    Extract(ctx context.Context, url string) (*model.ProductData, error)
}
```

```go
// cmd/server/main.go — replace this line:
ext := extractor.NewStubExtractor()
// with your real implementation:
ext := myrealextractor.New(cfg)
```

## Adding a Cloud Deployer

Implement the `Deployer` interface to push to S3, GCS, or Cloudflare R2:

```go
// internal/service/deployer/deployer.go
type Deployer interface {
    Deploy(ctx context.Context, pageID string, assets DeployAssets) (publicURL string, err error)
}
```

Then wire it in `main.go` instead of `deployer.NewLocalDeployer(...)`.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `DB_PATH` | `./data/app.db` | SQLite database path |
| `AI_PROVIDER` | `gemini` | `gemini`, `openai`, or `anthropic` |
| `GEMINI_API_KEY` | — | Google Gemini API key |
| `GEMINI_MODEL` | `gemini-2.0-flash` | Gemini model name |
| `OPENAI_API_KEY` | — | OpenAI API key |
| `OPENAI_MODEL` | `gpt-4o` | OpenAI model name |
| `ANTHROPIC_API_KEY` | — | Anthropic API key |
| `ANTHROPIC_MODEL` | `claude-3-5-sonnet-20241022` | Anthropic model name |
| `DEPLOYED_DIR` | `./deployed` | Local directory where page assets are written |
| `PUBLIC_BASE_URL` | `http://localhost:8080` | Base URL prepended to deployed page URLs |
