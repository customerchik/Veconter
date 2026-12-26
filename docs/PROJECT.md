# Veconter - Новостной агрегатор

## Описание проекта

**Veconter** (vector + context) - это новостной агрегатор, который собирает новости из различных источников и предоставляет пользователям единый интерфейс для чтения.

## Архитектура проекта

Проект состоит из нескольких микросервисов:

### 1. **Scout** - Поисковый сервис
- **Расположение:** `Scout/`
- **Назначение:** Сервис для поиска и агрегации новостей из различных источников
- **Функциональность:**
  - Поддержка RSS-лент и JSON API
  - Конфигурация источников через `sites.json`
  - Парсинг дат и фильтрация по диапазону
  - Извлечение превью (описание, изображение) из статей
  - **Необязательный параметр `--topic`:** если не указан, возвращает все статьи без фильтрации по ключевым словам
- **Технологии:**
  - Go 1.27.4
  - `github.com/mmcdole/gofeed/v2` - для работы с RSS
  - `github.com/tidwall/gjson` - для работы с JSON
  - `github.com/mackee/go-readability` - для извлечения контента

### 2. **Main** - Веб-интерфейс (Новостной агрегатор)
- **Расположение:** `Main/`
- **Назначение:** Пользовательский веб-интерфейс для чтения новостей
- **Функциональность:**
  - Главная страница с лентой новостей из PostgreSQL
  - Нечёткий поиск по заголовку и описанию (ILIKE с `%`-маскированием)
  - Бесконечная прокрутка (infinite scroll)
  - Адаптивный дизайн (desktop, tablet, mobile)
  - Карточки новостей с изображениями
- **Технологии:**
  - Go 1.24 (стандартная библиотека `net/http`)
  - `github.com/lib/pq` - PostgreSQL драйвер
  - HTML templates (`html/template`)
  - JavaScript (vanilla JS, Intersection Observer API)
  - CSS (адаптивная сетка, цветовая схема по кругу Иттена)

### 3. **Embeddings** - Сервис эмбеддингов
- **Расположение:** Docker-сервис в `docker-compose.yml`
- **Назначение:** Генерация 768-мерных векторных представлений текстов для семантического поиска
- **Функциональность:**
  - HTTP API для получения эмбеддингов из текста
  - Поддержка батчевой обработки (несколько текстов за запрос)
  - Multilingual модель (поддержка русского и других языков)
- **Технологии:**
  - Hugging Face Text Embeddings Inference (TEI)
  - Модель: `sentence-transformers/paraphrase-multilingual-mpnet-base-v2` (768 мер)
  - Docker image: `ghcr.io/huggingface/text-embeddings-inference:cpu-latest`
  - Порт: 8081 (внешний), 80 (внутренний)
- **Интеграция:** Пакет `Main/internal/embedding` предоставляет Go-клиент для работы с сервисом

### 4. **DB** - База данных
- **Расположение:** `DB/`
- **Назначение:** Схема PostgreSQL для хранения новостей
- **Технологии:**
  - PostgreSQL с расширением `pgvector` (для будущего векторного поиска)
  - Таблица `news` с полями: `id`, `title`, `source`, `link`, `published_at`, `description`, `picture_link`, `embedding vector(768)`

### 5. **test** - Тестовая программа
- **Расположение:** `test/`
- **Назначение:** Тестирование функциональности

## Модель данных

### Article (Статья) — `Main/internal/models/article.go`

```go
type Article struct {
    ID          int       `json:"id"`           // Идентификатор статьи в БД
    Title       string    `json:"title"`        // Название статьи
    Description string    `json:"description"`  // Краткое описание
    PictureLink string    `json:"picture_link"` // Основная картинка статьи
    Link        string    `json:"link"`         // Ссылка на оригинальную статью
    Source      string    `json:"source"`       // Источник (Lenta.ru, Habr, BBC и т.д.)
    PublishedAt time.Time `json:"published_at"` // Дата публикации (для JSON/БД)
    Published   string    `json:"published"`    // Дата в человекочитаемом формате (для шаблонов)
}
```

### Article (Scout) — `Scout/internal/news/article.go`

```go
type Article struct {
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Image       string    `json:"image"`
    Link        string    `json:"link"`
    Source      string    `json:"source"`
    PublishedAt time.Time `json:"published_at"`
}
```

### ArticlePreview (Scout) — `Scout/internal/preview/preview.go`

```go
type ArticlePreview struct {
    Description string
    Image       string
}
```

### Схема БД — `DB/init.sql`

```sql
CREATE TABLE news (
    id serial PRIMARY KEY,
    title text NOT NULL,
    source text,
    link text NOT NULL,
    published_at timestamp,
    description text,
    picture_link text,
    embedding vector(768)  -- pgvector, для будущего семантического поиска
);
```

### Embedding Client — `Main/internal/embedding/embedding.go`

```go
package embedding

const Dimensions = 768

type Client struct {
    baseURL    string
    httpClient *http.Client
}

func NewClient(baseURL string) *Client
func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error)
func (c *Client) EmbedSingle(ctx context.Context, text string) ([]float32, error)
```

Пакет предоставляет HTTP-клиент для сервиса Text Embeddings Inference (TEI). 
Возвращает 768-мерные нормализованные векторы, совместимые с колонкой `embedding vector(768)` в PostgreSQL.

## Источники новостей

Настроены следующие источники (см. `Scout/sites.json`):
- Google News
- Lenta.ru
- Habr
- BBC News
- TechCrunch
- The Guardian
- NASA
- RIA Novosti
- TASS
- iXBT

Каждый источник конфигурируется через `sites.json` и поддерживает:
- `url` или `url_template` (с `{query}` подстановкой)
- `mappings` — маппинг полей RSS/API на канонические
- `date` — формат и поле для парсинга даты
- `filters` — `search_fields` (по умолчанию: `title`, `description`) и `date_range`

## Дизайн и UX

### Цветовая схема (круг Иттена)
- **Основной цвет:** Синий (#0066CC, #0057b7, #003b73)
- **Дополнительные цвета:**
  - Светло-голубой (#E8F3FF) - фоны
  - Оранжевый (#FF9F1C) - акценты (комплементарный синий)
  - Серый (#607086) - вторичный текст
  - Белый (#FFFFFF) - карточки

### Адаптивность
- **Desktop (>1024px):** 3 карточки в ряд
- **Tablet (768px-1024px):** 2 карточки в ряд
- **Mobile (<768px):** 1 карточка в ряд

### Бесконечная прокрутка
- Первая загрузка: 9 карточек (3×3)
- При прокрутке вниз подгружаются следующие 9 карточек
- Используется Intersection Observer API
- API endpoint: `/api/articles?page=2&limit=9&q=запрос`

## Технические детали

### Запуск Main (веб-сервис)

Перед запуском убедитесь, что PostgreSQL запущен и база данных `veconter` создана:

```bash
# Установка зависимостей
cd Main
go mod tidy

# Запуск (порт по умолчанию :443)
go run cmd/web/main.go

# Или с указанием адреса
go run cmd/web/main.go -addr :8080
```

Переменные окружения для подключения к БД:

| Переменная    | По умолчанию | Описание           |
|---------------|-------------|---------------------|
| `DB_HOST`     | `localhost` | Хост PostgreSQL     |
| `DB_PORT`     | `5432`      | Порт PostgreSQL     |
| `DB_USER`     | `postgres`  | Пользователь        |
| `DB_PASSWORD` | (пусто)     | Пароль              |
| `DB_NAME`     | `veconter`  | Имя базы данных     |

### Запуск Scout (поисковый сервис)

```bash
cd Scout

# Поиск с указанием темы
go run cmd/scout/main.go --topic "искусственный интеллект" --format text

# Получение всех новостей без фильтрации по теме
go run cmd/scout/main.go --format text

# Поиск в JSON формате
go run cmd/scout/main.go --topic "искусственный интеллект" --format json

# Все новости в JSON формате
go run cmd/scout/main.go --format json

# Указать лимит статей на источник
go run cmd/scout/main.go --topic "новости" --limit 10 --format text
```

### Инициализация БД

```bash
# Подключение к PostgreSQL
psql -U postgres -d veconter -f DB/init.sql
```

## Структура проекта

```
Veconter/
├── DB/                      # База данных
│   └── init.sql            # Схема БД (PostgreSQL + pgvector)
├── Scout/                   # Поисковый сервис
│   ├── cmd/scout/          # Точка входа
│   ├── internal/           # Внутренние пакеты
│   │   ├── config/        # Конфигурация (SiteConfig, FilterConfig)
│   │   ├── news/          # Работа с новостями (Article, Filter, Fetcher)
│   │   └── preview/       # Извлечение превью (Description, Image)
│   ├── sites.json          # Конфигурация источников
│   └── go.mod
├── Main/                    # Веб-интерфейс
│   ├── cmd/web/            # Точка входа
│   ├── internal/           # Внутренние пакеты
│   │   ├── db/            # Подключение к БД (config, repository)
│   │   ├── handlers/      # HTTP обработчики (home, search, API)
│   │   ├── models/        # Модели данных (Article)
│   │   ├── services/      # Бизнес-логика (NewsService)
│   │   └── embedding/     # Клиент для сервиса эмбеддингов (TEI)
│   ├── templates/          # HTML шаблоны (layout, index, search)
│   ├── static/             # Статические файлы
│   │   ├── css/           # Стили
│   │   └── js/            # JavaScript (infinite scroll)
│   └── go.mod
├── docker-compose.yml       # Оркестрация сервисов (DB, Main, Embeddings)
├── test/                    # Тестовая программа
├── docs/                    # Документация
└── README.md
```

## API

### GET `/`
Главная страница с лентой новостей (HTML).

### GET `/search?q=запрос`
Страница результатов поиска (HTML).

### GET `/api/articles?page=1&limit=9&q=запрос`
JSON API для бесконечной прокрутки.

**Ответ:**
```json
{
  "articles": [
    {
      "id": 1,
      "title": "Название",
      "description": "Описание",
      "picture_link": "https://...",
      "link": "https://...",
      "source": "Lenta.ru",
      "published_at": "2026-12-23T10:00:00Z",
      "published": "23 декабря 2026, 10:00"
    }
  ],
  "page": 1,
  "total": 100,
  "hasMore": true
}
```

## Поиск

### Scout (поиск по источникам)
Поиск выполняется через фильтры, настроенные в `sites.json` для каждого источника.
Поддерживаются поля: `title`, `description`, `source`, `link`.
По умолчанию ищется в `title` и `description`.
Параметр `--topic` необязателен: без него возвращаются все статьи без фильтрации по ключевым словам.

### Main (нечёткий поиск по БД)
Используется `ILIKE` с `%`-маскированием пробелов для нечёткого совпадения:
- Запрос `"голанг release"` → паттерн `%голанг%release%`
- Поиск выполняется по полям `title` и `description`
- Регистронезависимый (ILIKE)

## Планы развития

### Краткосрочные
1. ~~Интеграция Main с Scout для получения реальных новостей~~ ✅
2. ~~Добавление фильтрации по датам~~ ✅ (в Scout)
3. ~~Улучшение поиска (нечёткий ILIKE-поиск)~~ ✅
4. Добавление категорий/тегов
5. Добавление фильтрации по датам в Main

### Долгосрочные
1. Использование Kafka для асинхронного обмена данными
2. Векторный поиск по архиву новостей (`pgvector` уже подключён в `DB/init.sql`)
3. Группировка новостей в сюжеты/таймлайны
4. Сравнение углов подачи между СМИ
5. Детерминированный дайджест
6. Экспорт в RSS/JSON-фиды

## Заметки разработчика

### Опыт работы
- При разработке пакета `preview` в Scout возникла проблема: после переноса кода в пакет программа всегда возвращала пустую структуру
- Причина: изменение внутренней части функций при переносе
- Решение: добавление вывода переменных в консоль для отладки
- При переименовании `Excerpt` → `Description` в Scout затронуты 6 файлов: `article.go`, `filter.go`, `fetcher.go`, `preview.go`, `sites.json`, а также тесты
- В Main переименование затронуло модель, сервис, репозиторий, шаблоны и JS

### Будущие улучшения
- Рассмотреть использование Kafka для асинхронного обмена данными между сервисами
- Добавить мониторинг сервиса
- Реализовать векторный поиск для нахождения похожих новостей (поле `embedding vector(768)` уже в схеме БД)

## Контакты и документация

- **Схема БД:** `docs/Схема БД.drawio`
- **Заметки:** `ЗАМЕТКА`
- **Истории:** `ИСТОРИИ`

---

**Последнее обновление:** 24 декабря 2026
**Версия документа:** 2.0