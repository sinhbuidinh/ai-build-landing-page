package model

import "time"

type PageCost struct {
	ID           int64     `json:"id"`
	PageID       string    `json:"page_id"`
	Operation    string    `json:"operation"`
	InputTokens  int32     `json:"input_tokens"`
	OutputTokens int32     `json:"output_tokens"`
	Cost         float64   `json:"cost"`
	CreatedAt    time.Time `json:"created_at"`
}

type PageCostSummary struct {
	Entries           []*PageCost `json:"entries"`
	TotalCost         float64     `json:"total_cost"`
	TotalInputTokens  int32       `json:"total_input_tokens"`
	TotalOutputTokens int32       `json:"total_output_tokens"`
}
