package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// SiteConfig describes a single news source in the JSON configuration.
type SiteConfig struct {
	// Name is the human-readable name of the source.
	Name string `json:"name"`
	// Type is the source type: "rss" or "json_api".
	Type string `json:"type"`
	// URL is a static URL for sources that don't need query parameters.
	URL string `json:"url,omitempty"`
	// URLTemplate is a URL with {query} placeholder for search-based sources.
	URLTemplate string `json:"url_template,omitempty"`
	// Headers contains optional HTTP headers to send with the request.
	Headers map[string]string `json:"headers,omitempty"`
	// Request contains optional HTTP request settings.
	Request RequestConfig `json:"request,omitempty"`
	// Mappings maps canonical fields to RSS/API field names.
	Mappings FieldMappings `json:"mappings"`
	// Date configures date parsing and filtering.
	Date DateConfig `json:"date"`
	// Filters configures search and date-range filtering.
	Filters FilterConfig `json:"filters"`
}

// RequestConfig holds optional HTTP request settings.
type RequestConfig struct {
	Method         string `json:"method,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

// FieldMappings maps canonical output fields to source-specific field names.
type FieldMappings struct {
	Title       string `json:"title"`
	Link        string `json:"link"`
	PublishedAt string `json:"published_at"`
	SourceName  string `json:"source_name,omitempty"`
	Category    string `json:"category,omitempty"`
	Author      string `json:"author,omitempty"`
}

// DateConfig configures how dates are parsed and filtered.
type DateConfig struct {
	Field   string   `json:"field"`
	Formats []string `json:"formats"`
}

// FilterConfig configures search and date filtering behavior.
type FilterConfig struct {
	SearchFields []string `json:"search_fields"`
	DateRange    bool     `json:"date_range"`
}

// Config is the top-level configuration loaded from JSON.
type Config struct {
	Sites []SiteConfig `json:"sites"`
}

// LoadConfig reads and parses a JSON configuration file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	if len(cfg.Sites) == 0 {
		return nil, fmt.Errorf("config file %s contains no sites", path)
	}

	// Validate each site.
	for i := range cfg.Sites {
		if err := cfg.Sites[i].validate(); err != nil {
			return nil, fmt.Errorf("site #%d (%s): %w", i, cfg.Sites[i].Name, err)
		}
	}

	return &cfg, nil
}

func (s *SiteConfig) validate() error {
	if s.Name == "" {
		return fmt.Errorf("name is required")
	}
	if s.Type == "" {
		return fmt.Errorf("type is required (rss or json_api)")
	}
	if s.Type != "rss" && s.Type != "json_api" {
		return fmt.Errorf("unsupported type: %s (supported: rss, json_api)", s.Type)
	}
	if s.URL == "" && s.URLTemplate == "" {
		return fmt.Errorf("either url or url_template is required")
	}
	if s.Mappings.Title == "" {
		return fmt.Errorf("mappings.title is required")
	}
	if s.Mappings.Link == "" {
		return fmt.Errorf("mappings.link is required")
	}
	if s.Date.Field == "" {
		return fmt.Errorf("date.field is required")
	}
	if len(s.Date.Formats) == 0 {
		return fmt.Errorf("date.formats is required (at least one format)")
	}
	return nil
}

// BuildRequestURL constructs the final URL for a site, substituting {query} if present.
func (s *SiteConfig) BuildRequestURL(query string) string {
	if s.URLTemplate != "" {
		// If query is empty and template contains {query}, replace with empty string.
		// This will result in URLs like "?q=" which most APIs handle gracefully.
		return strings.ReplaceAll(s.URLTemplate, "{query}", query)
	}
	return s.URL
}

// GetTimeout returns the configured request timeout or a default.
func (s *SiteConfig) GetTimeout() time.Duration {
	if s.Request.TimeoutSeconds > 0 {
		return time.Duration(s.Request.TimeoutSeconds) * time.Second
	}
	return 15 * time.Second
}

// GetMethod returns the configured HTTP method or GET by default.
func (s *SiteConfig) GetMethod() string {
	if s.Request.Method != "" {
		return s.Request.Method
	}
	return "GET"
}
