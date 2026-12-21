package news

import (
	"testing"
	"time"

	"scout/internal/config"
)

func testSite() config.SiteConfig {
	return config.SiteConfig{
		Name: "Test Site",
		Type: "rss",
		URL:  "https://lenta.ru/rss/news",
		Mappings: config.FieldMappings{
			Title:       "title",
			Description: "description",
			Link:        "link",
			PublishedAt: "pubdate",
		},
		Date: config.DateConfig{
			Field:   "pubdate",
			Formats: []string{"RFC1123Z"},
		},
		Filters: config.FilterConfig{
			SearchFields: []string{"title", "description"},
			DateRange:    true,
		},
	}
}

func TestFilterApply_KeywordMatch(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = false
	f := NewFilter(site, time.Time{}, time.Time{})

	articles := []Article{
		{Title: "Голанг Release", Description: "New release of Go", Link: "https://lenta.ru/news/1", Source: "Test Site"},
		{Title: "Python News", Description: "Python 3.12 released", Link: "https://lenta.ru/news/2", Source: "Test Site"},
	}

	filtered := f.Apply(articles, "Голанг")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 article, got %d", len(filtered))
	}
	if filtered[0].Title != "Голанг Release" {
		t.Errorf("expected 'Голанг Release', got %q", filtered[0].Title)
	}
}

func TestFilterApply_KeywordNoMatch(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = false
	f := NewFilter(site, time.Time{}, time.Time{})

	articles := []Article{
		{Title: "Голанг Release", Description: "New release of Go", Link: "https://lenta.ru/news/1", Source: "Test Site"},
	}

	filtered := f.Apply(articles, "Java")
	if len(filtered) != 0 {
		t.Errorf("expected 0 articles, got %d", len(filtered))
	}
}

func TestFilterApply_EmptyQuery(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = false
	f := NewFilter(site, time.Time{}, time.Time{})

	articles := []Article{
		{Title: "News 1", Link: "https://lenta.ru/news/1", Source: "Test Site"},
		{Title: "News 2", Link: "https://lenta.ru/news/2", Source: "Test Site"},
	}

	filtered := f.Apply(articles, "")
	if len(filtered) != 2 {
		t.Errorf("expected 2 articles with empty query, got %d", len(filtered))
	}
}

func TestFilterApply_DateRangeEnabled(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = true
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	f := NewFilter(site, from, to)

	articles := []Article{
		{Title: "Old News", Link: "https://lenta.ru/news/1", Source: "Test Site", PublishedAt: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)},
		{Title: "Recent News", Link: "https://lenta.ru/news/2", Source: "Test Site", PublishedAt: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
	}

	filtered := f.Apply(articles, "")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 article within date range, got %d", len(filtered))
	}
	if filtered[0].Title != "Recent News" {
		t.Errorf("expected 'Recent News', got %q", filtered[0].Title)
	}
}

func TestFilterApply_DateRangeDisabled(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = false
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	f := NewFilter(site, from, to)

	articles := []Article{
		{Title: "Old News", Link: "https://lenta.ru/news/1", Source: "Test Site", PublishedAt: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)},
		{Title: "Recent News", Link: "https://lenta.ru/news/2", Source: "Test Site", PublishedAt: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
	}

	filtered := f.Apply(articles, "")
	if len(filtered) != 2 {
		t.Errorf("expected 2 articles when date range disabled, got %d", len(filtered))
	}
}

func TestFilterApply_KeywordAndDateRange(t *testing.T) {
	site := testSite()
	site.Filters.DateRange = true
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	f := NewFilter(site, from, to)

	articles := []Article{
		{Title: "Голанг Release", Link: "https://lenta.ru/news/1", Source: "Test Site", PublishedAt: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)},
		{Title: "Голанг Update", Link: "https://lenta.ru/news/2", Source: "Test Site", PublishedAt: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
		{Title: "Python News", Link: "https://lenta.ru/news/3", Source: "Test Site", PublishedAt: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)},
	}

	filtered := f.Apply(articles, "Голанг")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 article matching keyword and date, got %d", len(filtered))
	}
	if filtered[0].Title != "Голанг Update" {
		t.Errorf("expected 'Голанг Update', got %q", filtered[0].Title)
	}
}

func TestMatchesKeywords_SearchFields(t *testing.T) {
	site := testSite()
	site.Filters.SearchFields = []string{"source"}
	site.Filters.DateRange = false
	f := NewFilter(site, time.Time{}, time.Time{})

	articles := []Article{
		{Title: "Other Title", Link: "https://lenta.ru/news/1", Source: "Test Site"},
		{Title: "Test Site Title", Link: "https://lenta.ru/news/2", Source: "Other Source"},
	}

	// search only in "source" field
	filtered := f.Apply(articles, "Test Site")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 article matching source field, got %d", len(filtered))
	}
	if filtered[0].Source != "Test Site" {
		t.Errorf("expected source 'Test Site', got %q", filtered[0].Source)
	}
}

func TestMatchesKeywords_DefaultFields(t *testing.T) {
	site := testSite()
	site.Filters.SearchFields = nil // no fields configured -> default to title+description
	site.Filters.DateRange = false
	f := NewFilter(site, time.Time{}, time.Time{})

	articles := []Article{
		{Title: "Hello World", Link: "https://lenta.ru/news/1", Source: "Test Site"},
		{Title: "Other Title", Description: "Hello again", Link: "https://lenta.ru/news/2", Source: "Test Site"},
		{Title: "No Match", Description: "Nothing here", Link: "https://lenta.ru/news/3", Source: "Test Site"},
	}

	filtered := f.Apply(articles, "hello")
	if len(filtered) != 2 {
		t.Fatalf("expected 2 articles matching default fields, got %d", len(filtered))
	}
}