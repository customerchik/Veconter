package models

import (
	"time"
)

// Article represents a normalized news article from any source.
type Article struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`        // Название статьи.
	Description string    `json:"description"`  // Краткое описание статьи.
	PictureLink string    `json:"picture_link"` // Основная картинка статьи.
	Link        string    `json:"link"`         // Ссылка на оригинальную статью.
	Source      string    `json:"source"`       // Источник, с которого получена статья.
	PublishedAt time.Time `json:"published_at"` // Дата публикации статьи.
	Published   string    `json:"published"`    // Дата публикации в человекочитаемом формате.
}
