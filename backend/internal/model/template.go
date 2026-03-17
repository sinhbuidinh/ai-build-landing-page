package model

type Template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	FilePath    string `json:"file_path"`
	Category    string `json:"category"`
}
