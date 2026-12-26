package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "sites.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	return path
}

func TestLoadConfigValid(t *testing.T) {
	content := `{
		"sites": [
			{
				"name": "Google News",
				"type": "rss",
				"url_template": "https://news.google.com/rss/search?q=news&hl=en-US&gl=US&ceid=US:en",
				"headers": {
					"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
				},
				"request": {
					"method": "GET",
					"timeout_seconds": 20
				},
				"mappings": {
					"title": "title",
					"link": "link",
					"published_at": "pubdate",
					"source_name": "source"
				},
				"date": {
					"field": "pubdate",
					"formats": ["RFC1123Z", "RFC1123"]
				},
				"filters": {
					"search_fields": ["title", "excerpt"],
					"date_range": true
				}
			}
		]
	}`
	path := writeTempConfig(t, content)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg == nil {
		t.Fatal("LoadConfig() returned nil config")
	}
	if len(cfg.Sites) != 1 {
		t.Errorf("expected 1 site, got %d", len(cfg.Sites))
	}
	fmt.Println(cfg.Sites)
	if cfg.Sites[0].Name != "Google News" {
		t.Errorf("expected site name 'Google News', got %q", cfg.Sites[0].Name)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "nonexistent.json"))
	if err == nil {
		t.Fatal("expected error for missing config file, got nil")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	path := writeTempConfig(t, `{invalid json`)
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestLoadConfigEmptySites(t *testing.T) {
	path := writeTempConfig(t, `{"sites": []}`)
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected error for empty sites, got nil")
	}
}

func TestLoadConfigInvalidSite(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{
			name: "missing name",
			json: `{
				"sites": [{
					"type": "rss",
					"url": "https://lenta.ru/rss/news",
					"mappings": {"title": "title", "link": "link"},
					"date": {"field": "pubdate", "formats": ["RFC1123Z"]},
					"filters": {"search_fields": ["title"], "date_range": true}
				}]
			}`,
			want: "name is required",
		},
		{
			name: "unsupported type",
			json: `{
				"sites": [{
					"name": "Bad",
					"type": "atom",
					"url": "https://lenta.ru/rss/news",
					"mappings": {"title": "title", "link": "link"},
					"date": {"field": "pubdate", "formats": ["RFC1123Z"]},
					"filters": {"search_fields": ["title"], "date_range": true}
				}]
			}`,
			want: "unsupported type",
		},
		{
			name: "missing url and url_template",
			json: `{
				"sites": [{
					"name": "Bad",
					"type": "rss",
					"mappings": {"title": "title", "link": "link"},
					"date": {"field": "pubdate", "formats": ["RFC1123Z"]},
					"filters": {"search_fields": ["title"], "date_range": true}
				}]
			}`,
			want: "either url or url_template is required",
		},
		{
			name: "missing title mapping",
			json: `{
				"sites": [{
					"name": "Bad",
					"type": "rss",
					"url": "https://lenta.ru/rss/news",
					"mappings": {"link": "link"},
					"date": {"field": "pubdate", "formats": ["RFC1123Z"]},
					"filters": {"search_fields": ["title"], "date_range": true}
					}]
			}`,
			want: "mappings.title is required",
		},
		{
			name: "missing date field",
			json: `{
				"sites": [{
					"name": "Bad",
					"type": "rss",
					"url": "https://lenta.ru/rss/news",
					"mappings": {"title": "title", "link": "link"},
					"date": {"field": "", "formats": ["RFC1123Z"]},
					"filters": {"search_fields": ["title"], "date_range": true}
				}]
			}`,
			want: "date.field is required",
		},
		{
			name: "empty date formats",
			json: `{
				"sites": [{
					"name": "Bad",
					"type": "rss",
					"url": "https://lenta.ru/rss/news",
					"mappings": {"title": "title", "link": "link"},
					"date": {"field": "pubdate", "formats": []},
					"filters": {"search_fields": ["title"], "date_range": true}
				}]
			}`,
			want: "date.formats is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTempConfig(t, tt.json)
			_, err := LoadConfig(path)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.want)
			}
			if !contains(err.Error(), tt.want) {
				t.Errorf("expected error to contain %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestBuildRequestURL_Template(t *testing.T) {
	site := SiteConfig{
		Name:        "Test",
		Type:        "rss",
		URLTemplate: "https://habr.com/ru/rss/search/?q={query}",
	}
	url := site.BuildRequestURL("golang")
	if url != "https://habr.com/ru/rss/search/?q=golang" {
		t.Errorf("expected URL with substituted query, got %q", url)
	}
}

func TestBuildRequestURL_Template_EmptyQuery(t *testing.T) {
	site := SiteConfig{
		Name:        "Test",
		Type:        "rss",
		URLTemplate: "https://habr.com/ru/rss/search/?q={query}",
	}
	url := site.BuildRequestURL("")
	expected := "https://habr.com/ru/rss/search/?q="
	if url != expected {
		t.Errorf("expected URL with empty query (%q), got %q", expected, url)
	}
}

func TestBuildRequestURL_Static(t *testing.T) {
	site := SiteConfig{
		Name:        "Test",
		Type:        "rss",
		URL:         "https://lenta.ru/rss/news",
		URLTemplate: "https://habr.com/ru/rss/search/?q={query}",
	}
	query := "golang"
	url := site.BuildRequestURL(query)
	fmt.Println(url)
	if url != fmt.Sprintf("https://habr.com/ru/rss/search/?q=%s", query) {
		t.Errorf("expected static URL unchanged, got %q", url)
	}
}

func TestGetTimeout_Default(t *testing.T) {
	site := SiteConfig{Name: "Test", Type: "rss", URL: "https://lenta.ru/rss/news"}
	if d := site.GetTimeout(); d != 15*time.Second {
		t.Errorf("expected default timeout 15s, got %v", d)
	}
}

func TestGetTimeout_Custom(t *testing.T) {
	site := SiteConfig{
		Name:    "Test",
		Type:    "rss",
		URL:     "https://lenta.ru/rss/news",
		Request: RequestConfig{TimeoutSeconds: 30},
	}
	if d := site.GetTimeout(); d != 30*time.Second {
		t.Errorf("expected custom timeout 30s, got %v", d)
	}
}

func TestGetMethod_Default(t *testing.T) {
	site := SiteConfig{Name: "Test", Type: "rss", URL: "https://lenta.ru/rss/news"}
	if m := site.GetMethod(); m != "GET" {
		t.Errorf("expected default method GET, got %q", m)
	}
}

func TestGetMethod_Custom(t *testing.T) {
	site := SiteConfig{
		Name:    "Test",
		Type:    "rss",
		URL:     "https://lenta.ru/rss/news",
		Request: RequestConfig{Method: "POST"},
	}
	if m := site.GetMethod(); m != "POST" {
		t.Errorf("expected custom method POST, got %q", m)
	}
}
