package services

import (
	"fmt"
	"strings"
	"time"

	"veconter/main/internal/models"
)

const placeholderCount = 36

// NewsService возвращает временные новостные заглушки до подключения реального источника.
type NewsService struct {
	now      func() time.Time
	articles []models.Article
}

// NewNewsService создает сервис с детерминированным набором тестовых новостей.
func NewNewsService() *NewsService {
	now := time.Now
	service := &NewsService{now: now}
	service.articles = service.buildPlaceholders()
	return service
}

// List возвращает страницу новостей. page начинается с 1.
func (s *NewsService) List(page, limit int) (items []models.Article, total int, hasMore bool, err error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 9
	}
	if limit > 30 {
		limit = 30
	}

	total = len(s.articles)
	start := (page - 1) * limit
	if start >= total {
		return []models.Article{}, total, false, nil
	}

	end := start + limit
	if end > total {
		end = total
	}

	items = make([]models.Article, end-start)
	copy(items, s.articles[start:end])
	return items, total, end < total, nil
}

// Search ищет новости по заголовку, описанию и источнику.
func (s *NewsService) Search(query string, page, limit int) (items []models.Article, total int, hasMore bool, err error) {
	normalizedQuery := strings.ToLower(strings.TrimSpace(query))
	if normalizedQuery == "" {
		return s.List(page, limit)
	}

	filtered := make([]models.Article, 0, placeholderCount)
	for _, article := range s.articles {
		haystack := strings.ToLower(strings.Join([]string{
			article.Title,
			article.Excerpt,
			article.Source,
		}, " "))

		if strings.Contains(haystack, normalizedQuery) {
			filtered = append(filtered, article)
		}
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 9
	}
	if limit > 30 {
		limit = 30
	}

	total = len(filtered)
	start := (page - 1) * limit
	if start >= total {
		return []models.Article{}, total, false, nil
	}

	end := start + limit
	if end > total {
		end = total
	}

	items = make([]models.Article, end-start)
	copy(items, filtered[start:end])
	return items, total, end < total, nil
}

func (s *NewsService) buildPlaceholders() []models.Article {
	sources := []string{"Lenta.ru", "Habr", "BBC News", "TechCrunch", "The Guardian", "RIA Novosti", "TASS"}
	topics := []string{
		"искусственный интеллект",
		"космос",
		"экономика",
		"кибербезопасность",
		"транспорт",
		"образование",
		"энергетика",
	}

	articles := make([]models.Article, 0, placeholderCount)
	baseTime := s.now().Add(-12 * time.Minute)

	for i := 1; i <= placeholderCount; i++ {
		topic := topics[(i-1)%len(topics)]
		source := sources[(i-1)%len(sources)]
		publishedAt := baseTime.Add(-time.Duration(i) * 47 * time.Minute)

		articles = append(articles, models.Article{
			Title:       fmt.Sprintf("Новость %d: %s меняет подход к %s", i, source, topic),
			Excerpt:     fmt.Sprintf("Краткая заглушка для карточки #%d. Здесь будет короткое описание новости, чтобы пользователь быстро понял, почему стоит открыть оригинальный материал.", i),
			Image:       fmt.Sprintf("https://picsum.photos/seed/veconter-%d/800/450", i),
			Link:        fmt.Sprintf("https://example.com/news/%d", i),
			Source:      source,
			PublishedAt: publishedAt,
			Published:   publishedAt.Format("02 января 2006, 15:04"),
		})
	}

	return articles
}
