package models

import (
	"time"
)

// Article represents a normalized news article from any source.
type Article struct {
	Title       string    `json:"title"`        // Название статьи.
	Excerpt     string    `json:"excerpt"`      // Краткое описание статьи.
	Image       string    `json:"image"`        // Основная картинка статьи.
	Link        string    `json:"link"`         // Ссылка на оригинальную статью.
	Source      string    `json:"source"`       // Источник, с которого получена статья.
	PublishedAt time.Time `json:"published_at"` // Дата публикации статьи.
	Published   string    `json:"published"`    // Дата публикации в человекочитаемом формате.
}
