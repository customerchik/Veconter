package main

import (
	"strings"
	"time"
)

// Filter applies keyword and date-range filtering to a set of articles.
type Filter struct {
	site SiteConfig
	from time.Time
	to   time.Time
}

// NewFilter creates a new Filter for the given site configuration and date range.
func NewFilter(site SiteConfig, from, to time.Time) *Filter {
	return &Filter{
		site: site,
		from: from,
		to:   to,
	}
}

// Apply filters articles based on keyword matching and date range.
func (f *Filter) Apply(articles []Article, query string) []Article {
	filtered := make([]Article, 0, len(articles))

	for _, article := range articles {
		// Apply keyword filter if query is provided.
		if query != "" && !f.matchesKeywords(article, query) {
			continue
		}

		// Apply date range filter if enabled.
		if f.site.Filters.DateRange && !article.PublishedAt.IsZero() {
			if article.PublishedAt.Before(f.from) || article.PublishedAt.After(f.to) {
				continue
			}
		}

		filtered = append(filtered, article)
	}

	return filtered
}

// matchesKeywords checks if an article matches the search query
// based on the configured search fields.
func (f *Filter) matchesKeywords(article Article, query string) bool {
	queryLower := strings.ToLower(query)
	fields := f.site.Filters.SearchFields

	// If no search fields configured, search all text fields.
	if len(fields) == 0 {
		fields = []string{"title", "description"}
	}

	for _, field := range fields {
		var value string
		switch strings.ToLower(field) {
		case "title":
			value = article.Title
		case "description":
			value = article.Description
		case "source":
			value = article.Source
		case "link":
			value = article.Link
		}

		if value != "" && strings.Contains(strings.ToLower(value), queryLower) {
			return true
		}
	}

	return false
}