package news

import (
	"time"
)

// Article represents a normalized news article from any source.
type Article struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Link        string    `json:"link"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
}

// InDateRange reports whether the article date falls within the given range.
// Articles with no date are always kept.
func InDateRange(article Article, from, to time.Time) bool {
	if article.PublishedAt.IsZero() {
		return true
	}
	return !article.PublishedAt.Before(from) && !article.PublishedAt.After(to)
}