package model

import "time"

type PageStatus string

const (
	PageStatusDraft     PageStatus = "draft"
	PageStatusGenerated PageStatus = "generated"
	PageStatusDeployed  PageStatus = "deployed"
)

type Page struct {
	ID          string       `json:"id"`
	ProductID   string       `json:"product_id"`
	TemplateID  string       `json:"template_id"`
	Title       string       `json:"title"`
	HTML        string       `json:"html"`
	Status      PageStatus   `json:"status"`
	DeployURL   string       `json:"deploy_url,omitempty"`
	ProductData *ProductData `json:"product_data,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
