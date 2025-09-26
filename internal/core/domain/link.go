package domain

import "time"

type Link struct {
	Id         string    `json:"id"`
	OrginalURL string    `json:"original_url"`
	ShortCode  string    `json:"short_code"`
	CreatedAt  time.Time `json:"created_at"`
	Stats      []Stats   `json:"stats"`
}
