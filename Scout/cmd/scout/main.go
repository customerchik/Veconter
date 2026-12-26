package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"scout/internal/config"
	"scout/internal/news"
)

func main() {
	var (
		topic      string
		fromStr    string
		toStr      string
		configPath string
		format     string
		siteNames  string
	)

	flag.StringVar(&topic, "topic", "", "Search topic/keyword (optional, if not provided returns all articles)")
	flag.StringVar(&fromStr, "from", "", "Start date (YYYY-MM-DD), default: 7 days ago")
	flag.StringVar(&toStr, "to", "", "End date (YYYY-MM-DD), default: now")
	flag.StringVar(&configPath, "config", "sites.json", "Path to JSON config file")
	flag.StringVar(&format, "format", "text", "Output format: text, json")
	flag.StringVar(&siteNames, "sites", "", "Comma-separated list of site names to query (default: all)")
	flag.Parse()

	// If topic is empty, fetch all articles from all sources without filtering by keyword.
	// If topic is provided, filter articles by keyword in title and description.

	// Parse date range with defaults.
	now := time.Now()
	from, err := parseDateFlag(fromStr, now.AddDate(0, 0, -7), "--from")
	if err != nil {
		exitWithError(err)
	}
	to, err := parseDateFlag(toStr, now, "--to")
	if err != nil {
		exitWithError(err)
	}

	// Load configuration.
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		exitWithError(fmt.Errorf("loading config: %w", err))
	}

	// Filter sites by name if specified.
	sites := cfg.Sites
	if siteNames != "" {
		namesMap := make(map[string]bool)
		for _, name := range strings.Split(siteNames, ",") {
			namesMap[strings.TrimSpace(name)] = true
		}

		filtered := make([]config.SiteConfig, 0)
		for _, site := range sites {
			if namesMap[site.Name] {
				filtered = append(filtered, site)
			}
		}
		sites = filtered

		if len(sites) == 0 {
			fmt.Fprintln(os.Stderr, "Error: no matching sites found")
			os.Exit(1)
		}
	}

	// Fetch articles from all sites concurrently.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	allArticles, err := fetchAllSites(ctx, sites, topic, from, to)
	if err != nil {
		exitWithError(fmt.Errorf("fetching articles: %w", err))
	}

	if len(allArticles) == 0 {
		fmt.Println("No articles found.")
		return
	}

	// Output results.
	switch format {
	case "json":
		outputJSON(allArticles)
	default:
		outputText(allArticles)
	}
}

// fetchAllSites fetches articles from all configured sites concurrently.
func fetchAllSites(ctx context.Context, sites []config.SiteConfig, query string, from, to time.Time) ([]news.Article, error) {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		all    []news.Article
		errors []string
	)

	for _, site := range sites {
		wg.Add(1)
		go func(s config.SiteConfig) {
			defer wg.Done()

			fetcher := news.NewFetcher(s)
			articles, err := fetcher.Fetch(ctx, query, from, to)
			if err != nil {
				mu.Lock()
				errors = append(errors, fmt.Sprintf("[%s] %v", s.Name, err))
				mu.Unlock()
				return
			}

			// Apply additional filtering.
			filter := news.NewFilter(s, from, to)
			articles = filter.Apply(articles, query)

			mu.Lock()
			all = append(all, articles...)
			mu.Unlock()
		}(site)
	}

	wg.Wait()

	if len(errors) > 0 {
		fmt.Fprintf(os.Stderr, "Warnings:\n%s\n", strings.Join(errors, "\n"))
	}

	return all, nil
}

// parseDateFlag parses a date flag value, falling back to the default when empty.
func parseDateFlag(value string, defaultValue time.Time, flagName string) (time.Time, error) {
	if value == "" {
		return defaultValue, nil
	}

	t, err := parseDate(value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parsing %s date: %w", flagName, err)
	}
	return t, nil
}

// parseDate parses a date string in YYYY-MM-DD format.
// Returns zero time if input is empty.
func parseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, nil
	}

	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("expected format YYYY-MM-DD, got %s", dateStr)
	}
	return t, nil
}

// outputText writes articles in human-readable text format to output.txrt.
func outputText(articles []news.Article) error {
	file, err := os.Create("output.txrt")
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer file.Close()

	w := bufio.NewWriter(file)

	for i, article := range articles {
		fmt.Fprintf(w, "[%d] %s\n", i+1, article.Title)
		if article.Description != "" {
			fmt.Fprintf(w, "    %s\n", truncate(article.Description, 200))
		}
		if article.Image != "" {
			fmt.Fprintf(w, "    Image: %s\n", article.Image)
		}
		fmt.Fprintf(w, "    Source: %s | Link: %s\n", article.Source, article.Link)
		if !article.PublishedAt.IsZero() {
			fmt.Fprintf(w, "    Published: %s\n", article.PublishedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Fprintf(w, "\tDescription: %s\n", article.Description)
		fmt.Fprintf(w, "\tImage: %s\n", article.Image)
		fmt.Fprintln(w)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("flush output file: %w", err)
	}

	return nil
}

// exitWithError prints an error to stderr and exits with status 1.
func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

// outputJSON prints articles in JSON format.
func outputJSON(articles []news.Article) {
	data, err := json.MarshalIndent(articles, "", "  ")
	if err != nil {
		exitWithError(fmt.Errorf("marshaling JSON: %w", err))
	}
	fmt.Println(string(data))
}

// truncate shortens a string to maxLen characters, adding "..." if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
