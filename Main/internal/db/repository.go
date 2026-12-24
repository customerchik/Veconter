package db

import (
	"database/sql"
	"strings"

	"veconter/main/internal/models"
)

// Repository предоставляет методы для работы с данными в БД.
type Repository struct {
	db *sql.DB
}

// NewRepository создает новый репозиторий.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetArticles возвращает страницу статей с пагинацией.
func (r *Repository) GetArticles(limit, offset int) ([]models.Article, error) {
	query := `
		SELECT id, title, description, picture_link, link, source, published_at
		FROM news
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]models.Article, 0)
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.PictureLink,
			&article.Link,
			&article.Source,
			&article.PublishedAt,
		)
		if err != nil {
			return nil, err
		}
		article.Published = article.PublishedAt.Format("02 января 2006, 15:04")
		articles = append(articles, article)
	}

	return articles, rows.Err()
}

// GetArticleByID возвращает статью по идентификатору.
func (r *Repository) GetArticleByID(id int) (*models.Article, error) {
	query := `
		SELECT id, title, description, picture_link, link, source, published_at
		FROM news
		WHERE id = $1
	`

	var article models.Article
	err := r.db.QueryRow(query, id).Scan(
		&article.ID,
		&article.Title,
		&article.Description,
		&article.PictureLink,
		&article.Link,
		&article.Source,
		&article.PublishedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	article.Published = article.PublishedAt.Format("02 января 2006, 15:04")
	return &article, nil
}

// SearchArticles ищет статьи по заголовку и описанию с поддержкой ILIKE.
func (r *Repository) SearchArticles(searchQuery string, limit int) ([]models.Article, error) {
	// Маскируем символы для поиска с погрешностью.
	// Заменяем пробелы на маски с возможностью пропуска символов.
	searchPattern := strings.ReplaceAll(searchQuery, " ", "%")
	searchPattern = "%" + searchPattern + "%"

	query := `
		SELECT id, title, description, picture_link, link, source, published_at
		FROM news
		WHERE title ILIKE $1 OR description ILIKE $1
		LIMIT $2
	`

	rows, err := r.db.Query(query, searchPattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]models.Article, 0)
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Description,
			&article.PictureLink,
			&article.Link,
			&article.Source,
			&article.PublishedAt,
		)
		if err != nil {
			return nil, err
		}
		article.Published = article.PublishedAt.Format("02 января 2006, 15:04")
		articles = append(articles, article)
	}

	return articles, rows.Err()
}

// CountArticles возвращает общее количество статей в БД.
func (r *Repository) CountArticles() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM news`
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// CountSearchArticles возвращает общее количество найденных статей при поиске.
func (r *Repository) CountSearchArticles(searchQuery string) (int, error) {
	searchPattern := strings.ReplaceAll(searchQuery, " ", "%")
	searchPattern = "%" + searchPattern + "%"

	var count int
	query := `
		SELECT COUNT(*) 
		FROM news 
		WHERE title ILIKE $1 OR description ILIKE $1
	`
	err := r.db.QueryRow(query, searchPattern).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}