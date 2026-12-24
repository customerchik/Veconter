package preview

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mackee/go-readability"
	"golang.org/x/net/html"
)

type ArticlePreview struct {
	Description string
	Image       string
}

func Extract(rawURL string) (*ArticlePreview, error) {
	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	options := readability.DefaultOptions()
	article, err := readability.Extract(string(body), options)
	if err != nil {
		return nil, err
	}

	var imageURL, description string
	if article.Root != nil {
		cleanHTML := readability.ToHTML(article.Root)
		imageURL, description = extractDetails(cleanHTML, baseURL)
	}

	return &ArticlePreview{
		Description: description,
		Image:       imageURL,
	}, nil
}

// extractDetails находит первую картинку <img> и первый текстовый абзац <p>
func extractDetails(htmlContent string, baseURL *url.URL) (string, string) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", ""
	}

	var imgSrc, firstParagraph string
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if imgSrc != "" && firstParagraph != "" {
			return
		}
		if n.Type == html.ElementNode {
			if n.Data == "img" && imgSrc == "" {
				for _, attr := range n.Attr {
					if attr.Key == "src" && attr.Val != "" {
						if parsed, err := url.Parse(attr.Val); err == nil {
							imgSrc = baseURL.ResolveReference(parsed).String()
						}
						break
					}
				}
			}
			if n.Data == "p" && firstParagraph == "" {
				text := strings.TrimSpace(extractText(n))
				if len([]rune(text)) > 40 { // пропускаем слишком короткие подписи
					firstParagraph = text
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(doc)
	return imgSrc, firstParagraph
}

// extractText собирает чистый текст внутри HTML-узла
func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(extractText(c))
	}
	return sb.String()
}
