package news

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"scout/internal/config"
)

func testSiteWithURL(url string) config.SiteConfig {
	return config.SiteConfig{
		Name: "Test",
		Type: "rss",
		URL:  url,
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
			DateRange:    false,
		},
	}
}

const mockRSS = `<?xml version="1.0" encoding="UTF-8" ?>
<rss version="2.0">
<channel>
  <item>
    <title>Test Article</title>
    <description>A test description</description>
    <link>https://lenta.ru/news/2026/12/21/article/1</link>
    <pubDate>Mon, 21 Dec 2026 12:00:00 GMT</pubDate>
  </item>
  <item>
    <title>Old Article</title>
    <description>An old article</description>
    <link>https://lenta.ru/news/2026/12/14/article/2</link>
    <pubDate>Mon, 14 Dec 2026 12:00:00 GMT</pubDate>
  </item>
</channel>
</rss>`

func TestFetcher_FetchRSS_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(mockRSS))
	}))
	defer srv.Close()

	site := testSiteWithURL(srv.URL)
	fetcher := NewFetcher(site)

	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)

	articles, err := fetcher.Fetch(context.Background(), "", from, to)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(articles) != 1 {
		t.Fatalf("expected 1 article after date filter, got %d", len(articles))
	}
	if articles[0].Title != "Test Article" {
		t.Errorf("expected 'Test Article', got %q", articles[0].Title)
	}
	if articles[0].Link != "https://lenta.ru/news/2026/12/21/article/1" {
		t.Errorf("expected link, got %q", articles[0].Link)
	}
}

func TestFetcher_FetchRSS_ParseError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte("not valid rss"))
	}))
	defer srv.Close()

	site := testSiteWithURL(srv.URL)
	fetcher := NewFetcher(site)

	_, err := fetcher.Fetch(context.Background(), "", time.Time{}, time.Time{})
	if err == nil {
		t.Fatal("expected error for invalid RSS, got nil")
	}
}

func TestFetcher_FetchJSONAPI_NotArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"title": "not an array"}`))
	}))
	defer srv.Close()

	site := config.SiteConfig{
		Name: "Test JSON",
		Type: "json_api",
		URL:  srv.URL,
		Mappings: config.FieldMappings{
			Title: "title",
		},
		Date: config.DateConfig{
			Field:   "published_at",
			Formats: []string{"RFC3339"},
		},
		Filters: config.FilterConfig{
			SearchFields: []string{"title"},
			DateRange:    false,
		},
	}
	fetcher := NewFetcher(site)

	_, err := fetcher.Fetch(context.Background(), "", time.Time{}, time.Time{})
	if err == nil {
		t.Fatal("expected error for non-array JSON, got nil")
	}
}

func TestFetcher_Fetch_UnsupportedType(t *testing.T) {
	site := config.SiteConfig{
		Name: "Test",
		Type: "atom",
		URL:  "https://lenta.ru/rss/news",
		Mappings: config.FieldMappings{
			Title: "title",
			Link:  "link",
		},
		Date: config.DateConfig{
			Field:   "pubdate",
			Formats: []string{"RFC1123Z"},
		},
	}
	fetcher := NewFetcher(site)

	_, err := fetcher.Fetch(context.Background(), "", time.Time{}, time.Time{})
	if err == nil {
		t.Fatal("expected error for unsupported type, got nil")
	}
}

func TestFetcher_doRequest_StatusNotOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("not found"))
	}))
	defer srv.Close()

	site := testSiteWithURL(srv.URL)
	fetcher := NewFetcher(site)

	_, err := fetcher.Fetch(context.Background(), "", time.Time{}, time.Time{})
	if err == nil {
		t.Fatal("expected error for non-200 status, got nil")
	}
}
