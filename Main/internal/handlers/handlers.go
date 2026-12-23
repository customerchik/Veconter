package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"veconter/main/internal/models"
	"veconter/main/internal/services"
)

const (
	defaultPageSize = 9
	maxPageSize     = 30
)

// Handler содержит зависимости HTTP-слоя.
type Handler struct {
	templates map[string]*template.Template
	news      *services.NewsService
}

type pageData struct {
	Title       string
	Query       string
	Articles    []models.Article
	NextPage    int
	HasMore     bool
	SearchPage  bool
	EmptySearch bool
}

// NewHandler создает обработчики и подготавливает HTML-шаблоны.
func NewHandler(templatesDir string, news *services.NewsService) (*Handler, error) {
	layoutPath := filepath.Join(templatesDir, "layout.html")

	indexTemplate, err := template.ParseFiles(layoutPath, filepath.Join(templatesDir, "index.html"))
	if err != nil {
		return nil, err
	}

	searchTemplate, err := template.ParseFiles(layoutPath, filepath.Join(templatesDir, "search.html"))
	if err != nil {
		return nil, err
	}

	return &Handler{
		templates: map[string]*template.Template{
			"index":  indexTemplate,
			"search": searchTemplate,
		},
		news: news,
	}, nil
}

// Register добавляет маршруты в ServeMux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handleHome)
	mux.HandleFunc("/search", h.handleSearch)
	mux.HandleFunc("/api/articles", h.handleArticlesAPI)
}

func (h *Handler) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	articles, total, hasMore, err := h.news.List(1, defaultPageSize)
	if err != nil {
		http.Error(w, "Не удалось загрузить новости", http.StatusInternalServerError)
		return
	}

	nextPage := 2
	if !hasMore {
		nextPage = 0
	}

	data := pageData{
		Title:    "Veconter - новостной агрегатор",
		Articles: articles,
		NextPage: nextPage,
		HasMore:  hasMore,
	}

	h.render(w, "index", data, total)
}

func (h *Handler) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	articles, total, hasMore, err := h.news.Search(query, 1, defaultPageSize)
	if err != nil {
		http.Error(w, "Не удалось выполнить поиск", http.StatusInternalServerError)
		return
	}

	nextPage := 2
	if !hasMore {
		nextPage = 0
	}

	data := pageData{
		Title:       "Поиск - Veconter",
		Query:       query,
		Articles:    articles,
		NextPage:    nextPage,
		HasMore:     hasMore,
		SearchPage:  true,
		EmptySearch: query != "" && total == 0,
	}

	h.render(w, "search", data, total)
}

func (h *Handler) handleArticlesAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = defaultPageSize
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	var (
		articles []models.Article
		total    int
		hasMore  bool
		err      error
	)

	if query == "" {
		articles, total, hasMore, err = h.news.List(page, limit)
	} else {
		articles, total, hasMore, err = h.news.Search(query, page, limit)
	}

	if err != nil {
		http.Error(w, "Не удалось загрузить новости", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(`{"articles":`))
	if err := jsonEncode(w, articles); err != nil {
		return
	}
	_, _ = w.Write([]byte(`,"page":`))
	if err := jsonEncodeValue(w, page); err != nil {
		return
	}
	_, _ = w.Write([]byte(`,"total":`))
	if err := jsonEncodeValue(w, total); err != nil {
		return
	}
	_, _ = w.Write([]byte(`,"hasMore":`))
	if err := jsonEncodeValue(w, hasMore); err != nil {
		return
	}
	_, _ = w.Write([]byte("}\n"))
}

func (h *Handler) render(w http.ResponseWriter, name string, data pageData, total int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := h.templates[name].ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Не удалось отобразить страницу", http.StatusInternalServerError)
		return
	}

	_ = total
}
