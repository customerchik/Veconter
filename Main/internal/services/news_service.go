package services

import (
	"veconter/main/internal/db"
	"veconter/main/internal/models"
)

// NewsService предоставляет бизнес-логику для работы с новостями.
type NewsService struct {
	repo *db.Repository
}

// NewNewsService создает сервис с репозиторием БД.
func NewNewsService(repo *db.Repository) *NewsService {
	return &NewsService{repo: repo}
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

	total, err = s.repo.CountArticles()
	if err != nil {
		return nil, 0, false, err
	}

	offset := (page - 1) * limit
	items, err = s.repo.GetArticles(limit, offset)
	if err != nil {
		return nil, 0, false, err
	}

	hasMore = (offset + len(items)) < total
	return items, total, hasMore, nil
}

// Search ищет новости по заголовку и описанию.
func (s *NewsService) Search(query string, page, limit int) (items []models.Article, total int, hasMore bool, err error) {
	if query == "" {
		return s.List(page, limit)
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

	total, err = s.repo.CountSearchArticles(query)
	if err != nil {
		return nil, 0, false, err
	}

	// Для поиска используем offset для пагинации.
	offset := (page - 1) * limit
	items, err = s.searchWithPagination(query, limit, offset)
	if err != nil {
		return nil, 0, false, err
	}

	hasMore = (offset + len(items)) < total
	return items, total, hasMore, nil
}

// searchWithPagination выполняет поиск с пагинацией.
func (s *NewsService) searchWithPagination(query string, limit, offset int) ([]models.Article, error) {
	// Получаем все результаты и берем срез для пагинации.
	// В реальном приложении лучше использовать LIMIT/OFFSET в SQL.
	allArticles, err := s.repo.SearchArticles(query, offset+limit)
	if err != nil {
		return nil, err
	}

	if offset >= len(allArticles) {
		return []models.Article{}, nil
	}

	return allArticles[offset:], nil
}
