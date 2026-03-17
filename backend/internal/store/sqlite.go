package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoangnc/ai-landing-page-builder/backend/internal/model"
	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)

	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return s, nil
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS products (
			id TEXT PRIMARY KEY,
			source_url TEXT NOT NULL,
			data TEXT NOT NULL,
			created_at DATETIME NOT NULL
		);

		CREATE TABLE IF NOT EXISTS templates (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			thumbnail_url TEXT,
			file_path TEXT NOT NULL,
			category TEXT
		);

		CREATE TABLE IF NOT EXISTS pages (
			id TEXT PRIMARY KEY,
			product_id TEXT NOT NULL,
			template_id TEXT NOT NULL,
			title TEXT NOT NULL,
			html TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			deploy_url TEXT,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);

		CREATE TABLE IF NOT EXISTS page_costs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			page_id TEXT NOT NULL,
			operation TEXT NOT NULL,
			input_tokens INTEGER NOT NULL DEFAULT 0,
			output_tokens INTEGER NOT NULL DEFAULT 0,
			cost REAL NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			FOREIGN KEY (page_id) REFERENCES pages(id) ON DELETE CASCADE
		);
		CREATE INDEX IF NOT EXISTS idx_page_costs_page_id ON page_costs(page_id);
	`)
	if err != nil {
		return err
	}

	// Add product_data column to existing databases (idempotent).
	_, err = s.db.Exec(`ALTER TABLE pages ADD COLUMN product_data TEXT`)
	if err != nil && !isDuplicateColumnError(err) {
		return err
	}
	return nil
}

func isDuplicateColumnError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate column") || strings.Contains(msg, "already exists")
}

// Products

func (s *SQLiteStore) SaveProduct(ctx context.Context, p *model.ProductData) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO products (id, source_url, data, created_at) VALUES (?, ?, ?, ?)`,
		p.ID, p.SourceURL, string(data), p.CreatedAt,
	)
	return err
}

func (s *SQLiteStore) GetProduct(ctx context.Context, id string) (*model.ProductData, error) {
	row := s.db.QueryRowContext(ctx, `SELECT data FROM products WHERE id = ?`, id)
	var data string
	if err := row.Scan(&data); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found: %s", id)
		}
		return nil, err
	}
	var p model.ProductData
	return &p, json.Unmarshal([]byte(data), &p)
}

// Templates

func (s *SQLiteStore) UpsertTemplate(ctx context.Context, t *model.Template) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO templates (id, name, description, thumbnail_url, file_path, category) VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.Description, t.ThumbnailURL, t.FilePath, t.Category,
	)
	return err
}

func (s *SQLiteStore) ListTemplates(ctx context.Context) ([]*model.Template, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, thumbnail_url, file_path, category FROM templates`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*model.Template
	for rows.Next() {
		t := &model.Template{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.ThumbnailURL, &t.FilePath, &t.Category); err != nil {
			return nil, err
		}
		templates = append(templates, t)
	}
	return templates, rows.Err()
}

func (s *SQLiteStore) GetTemplate(ctx context.Context, id string) (*model.Template, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name, description, thumbnail_url, file_path, category FROM templates WHERE id = ?`, id)
	t := &model.Template{}
	err := row.Scan(&t.ID, &t.Name, &t.Description, &t.ThumbnailURL, &t.FilePath, &t.Category)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %s", id)
	}
	return t, err
}

// Pages

func (s *SQLiteStore) SavePage(ctx context.Context, p *model.Page) error {
	var productDataJSON *string
	if p.ProductData != nil {
		b, err := json.Marshal(p.ProductData)
		if err != nil {
			return fmt.Errorf("marshal product_data: %w", err)
		}
		s := string(b)
		productDataJSON = &s
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO pages (id, product_id, template_id, title, html, status, deploy_url, product_data, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.ProductID, p.TemplateID, p.Title, p.HTML, p.Status, p.DeployURL, productDataJSON, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (s *SQLiteStore) UpdatePage(ctx context.Context, p *model.Page) error {
	p.UpdatedAt = time.Now()
	_, err := s.db.ExecContext(ctx,
		`UPDATE pages SET title=?, html=?, status=?, deploy_url=?, updated_at=? WHERE id=?`,
		p.Title, p.HTML, p.Status, p.DeployURL, p.UpdatedAt, p.ID,
	)
	return err
}

func (s *SQLiteStore) GetPage(ctx context.Context, id string) (*model.Page, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, product_id, template_id, title, html, status, deploy_url, product_data, created_at, updated_at FROM pages WHERE id = ?`, id)
	p := &model.Page{}
	var productDataJSON sql.NullString
	err := row.Scan(&p.ID, &p.ProductID, &p.TemplateID, &p.Title, &p.HTML, &p.Status, &p.DeployURL, &productDataJSON, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("page not found: %s", id)
	}
	if err != nil {
		return nil, err
	}
	if productDataJSON.Valid && productDataJSON.String != "" {
		var pd model.ProductData
		if err := json.Unmarshal([]byte(productDataJSON.String), &pd); err == nil {
			p.ProductData = &pd
		}
	}
	return p, nil
}

func (s *SQLiteStore) ListPages(ctx context.Context) ([]*model.Page, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, product_id, template_id, title, html, status, deploy_url, product_data, created_at, updated_at FROM pages ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []*model.Page
	for rows.Next() {
		p := &model.Page{}
		var productDataJSON sql.NullString
		if err := rows.Scan(&p.ID, &p.ProductID, &p.TemplateID, &p.Title, &p.HTML, &p.Status, &p.DeployURL, &productDataJSON, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if productDataJSON.Valid && productDataJSON.String != "" {
			var pd model.ProductData
			if err := json.Unmarshal([]byte(productDataJSON.String), &pd); err == nil {
				p.ProductData = &pd
			}
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (s *SQLiteStore) DeletePage(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pages WHERE id = ?`, id)
	return err
}

// Page costs

func (s *SQLiteStore) SavePageCost(ctx context.Context, c *model.PageCost) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO page_costs (page_id, operation, input_tokens, output_tokens, cost, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.PageID, c.Operation, c.InputTokens, c.OutputTokens, c.Cost, c.CreatedAt,
	)
	return err
}

func (s *SQLiteStore) GetPageCostSummary(ctx context.Context, pageID string) (*model.PageCostSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, page_id, operation, input_tokens, output_tokens, cost, created_at FROM page_costs WHERE page_id = ? ORDER BY created_at ASC`,
		pageID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary := &model.PageCostSummary{Entries: []*model.PageCost{}}
	for rows.Next() {
		c := &model.PageCost{}
		if err := rows.Scan(&c.ID, &c.PageID, &c.Operation, &c.InputTokens, &c.OutputTokens, &c.Cost, &c.CreatedAt); err != nil {
			return nil, err
		}
		summary.Entries = append(summary.Entries, c)
		summary.TotalCost += c.Cost
		summary.TotalInputTokens += c.InputTokens
		summary.TotalOutputTokens += c.OutputTokens
	}
	return summary, rows.Err()
}
