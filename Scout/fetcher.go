package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed/v2"
	"github.com/tidwall/gjson"
)

// Article represents a normalized news article from any source.
type Article struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Link        string    `json:"link"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
}

// Fetcher retrieves articles from a single news source.
type Fetcher struct {
	site   SiteConfig
	client *http.Client
}

// NewFetcher creates a new Fetcher for the given site configuration.
func NewFetcher(site SiteConfig) *Fetcher {
	return &Fetcher{
		site: site,
		client: &http.Client{
			Timeout: site.GetTimeout(),
		},
	}
}

// doRequest performs an HTTP request for the site and returns the response body.
func (f *Fetcher) doRequest(ctx context.Context, query string) (io.ReadCloser, error) {
	reqURL := f.site.BuildRequestURL(query)

	req, err := http.NewRequestWithContext(ctx, f.site.GetMethod(), reqURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to create request: %w", f.site.Name, err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NewsAggregator/1.0)")
	for k, v := range f.site.Headers {
		req.Header.Set(k, v)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("[%s] request failed: %w", f.site.Name, err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("[%s] unexpected status: %d", f.site.Name, resp.StatusCode)
	}

	return resp.Body, nil
}

// inDateRange reports whether the article date falls within the given range.
// Articles with no date are always kept.
func inDateRange(article Article, from, to time.Time) bool {
	if article.PublishedAt.IsZero() {
		return true
	}
	return !article.PublishedAt.Before(from) && !article.PublishedAt.After(to)
}

// Fetch retrieves and returns articles from the configured source.
func (f *Fetcher) Fetch(ctx context.Context, query string, from, to time.Time) ([]Article, error) {
	switch f.site.Type {
	case "rss":
		return f.fetchRSS(ctx, query, from, to)
	case "json_api":
		return f.fetchJSONAPI(ctx, query, from, to)
	default:
		return nil, fmt.Errorf("unsupported source type: %s", f.site.Type)
	}
}

// fetchRSS retrieves and parses an RSS feed.
func (f *Fetcher) fetchRSS(ctx context.Context, query string, from, to time.Time) ([]Article, error) {
	body, err := f.doRequest(ctx, query)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	parser := gofeed.NewParser()
	feed, err := parser.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse RSS feed: %w", f.site.Name, err)
	}

	articles := make([]Article, 0, len(feed.Items))
	for _, item := range feed.Items {
		article := f.mapRSSItem(item)
		if article == nil || !inDateRange(*article, from, to) {
			continue
		}

		articles = append(articles, *article)
	}

	return articles, nil
}

// fetchJSONAPI retrieves and parses a JSON API response.
func (f *Fetcher) fetchJSONAPI(ctx context.Context, query string, from, to time.Time) ([]Article, error) {
	body, err := f.doRequest(ctx, query)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	var data any
	if err := json.NewDecoder(body).Decode(&data); err != nil {
		return nil, fmt.Errorf("[%s] failed to decode JSON: %w", f.site.Name, err)
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to re-marshal: %w", f.site.Name, err)
	}

	results := gjson.GetBytes(jsonBytes, f.site.Mappings.Title)
	if !results.IsArray() {
		return nil, fmt.Errorf("[%s] expected array at '%s', got %s", f.site.Name, f.site.Mappings.Title, results.Type.String())
	}

	articles := make([]Article, 0, len(results.Array()))
	for _, item := range results.Array() {
		article := f.mapJSONItem(item)
		if article == nil || !inDateRange(*article, from, to) {
			continue
		}

		articles = append(articles, *article)
	}

	return articles, nil
}

// mapRSSItem maps a gofeed RSS item to our Article structure.
func (f *Fetcher) mapRSSItem(item gofeed.Item) *Article {
	article := &Article{
		Title:  f.getRSSField(item, f.site.Mappings.Title),
		Link:   f.getRSSField(item, f.site.Mappings.Link),
		Source: f.site.Name,
	}

	if article.Title == "" || article.Link == "" {
		return nil
	}

	article.Description = f.getRSSField(item, f.site.Mappings.Description)
	article.PublishedAt = f.parseRSSDate(item, f.site.Mappings.PublishedAt)

	return article
}

// mapJSONItem maps a gjson result item to our Article structure.
func (f *Fetcher) mapJSONItem(item gjson.Result) *Article {
	article := &Article{
		Title:       f.getJSONField(item, f.site.Mappings.Title),
		Description: f.getJSONField(item, f.site.Mappings.Description),
		Link:        f.getJSONField(item, f.site.Mappings.Link),
		Source:      f.site.Name,
	}

	if article.Title == "" || article.Link == "" {
		return nil
	}

	dateStr := f.getJSONField(item, f.site.Mappings.PublishedAt)
	article.PublishedAt = f.parseDate(dateStr)

	return article
}

// getRSSField extracts a field from a gofeed item using a simple field name.
func (f *Fetcher) getRSSField(item gofeed.Item, field string) string {
	if field == "" {
		return ""
	}

	switch strings.ToLower(field) {
	case "title":
		return item.Title
	case "description":
		return item.Description
	case "content":
		return item.Content
	case "link":
		return item.Link
	case "pubdate", "publishedat", "updated":
		if !item.Published.IsZero() {
			return item.Published.Format(time.RFC3339)
		}
		if !item.Updated.IsZero() {
			return item.Updated.Format(time.RFC3339)
		}
		return ""
	case "id", "guid":
		return item.ID
	case "source":
		return item.Extensions.Value("source", "source")
	case "category":
		terms := make([]string, 0, len(item.Categories))
		for _, cat := range item.Categories {
			if cat.Term != "" {
				terms = append(terms, cat.Term)
			} else if cat.Label != "" {
				terms = append(terms, cat.Label)
			}
		}
		return strings.Join(terms, ", ")
	case "author":
		if len(item.Authors) > 0 {
			return item.Authors[0].Name
		}
		return ""
	default:
		return item.Extensions.Value("", field)
	}
}

// parseRSSDate extracts and parses the date from a gofeed item.
// In v2, dates are already parsed as time.Time, so we just pick the right field.
func (f *Fetcher) parseRSSDate(item gofeed.Item, field string) time.Time {
	switch strings.ToLower(field) {
	case "pubdate", "publishedat":
		if !item.Published.IsZero() {
			return item.Published
		}
		if !item.Updated.IsZero() {
			return item.Updated
		}
	case "updated":
		if !item.Updated.IsZero() {
			return item.Updated
		}
		if !item.Published.IsZero() {
			return item.Published
		}
	default:
		if !item.Published.IsZero() {
			return item.Published
		}
		if !item.Updated.IsZero() {
			return item.Updated
		}
	}
	return time.Time{}
}

// getJSONField extracts a field from a gjson result using dot-notation path.
func (f *Fetcher) getJSONField(item gjson.Result, path string) string {
	if path == "" {
		return ""
	}
	return item.Get(path).String()
}

// dateFormats maps configuration format names to Go time layout strings.
var dateFormats = map[string]string{
	"RFC1123":             time.RFC1123,
	"RFC1123Z":            time.RFC1123Z,
	"RFC3339":             time.RFC3339,
	"RFC3339Nano":         time.RFC3339Nano,
	"2006-01-02":          "2006-01-02",
	"2006-01-02T15:04:05": "2006-01-02T15:04:05",
}

// resolveDateFormat maps a configured format name to a Go time layout.
func resolveDateFormat(format string) string {
	if layout, ok := dateFormats[format]; ok {
		return layout
	}
	return format
}

// parseDate attempts to parse a date string using configured formats.
func (f *Fetcher) parseDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}

	for _, format := range f.site.Date.Formats {
		if t, err := time.Parse(resolveDateFormat(format), dateStr); err == nil {
			return t
		}
	}

	return time.Time{}
}
