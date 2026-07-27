package articles

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/Michicute/VNexpress/internal/respond"
)

func (h *Handler) ReadPage(w http.ResponseWriter, r *http.Request) {
	idText := strings.TrimPrefix(r.URL.Path, "/read/articles/")
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid article id",
		})
		return
	}

	result, hasContent, err := h.service.GetWithContent(r.Context(), id)
	if err != nil {
		http.Error(w, "article not found", http.StatusNotFound)
		return
	}

	if !hasContent {
		crawled, err := h.crawler.FetchArticleContent(r.Context(), result.Article.Url)
		if err != nil {
			http.Error(w, "failed to crawl article content", http.StatusInternalServerError)
			return
		}

		content, err := h.service.SaveContent(
			r.Context(),
			result.Article.ID,
			crawled.RawHTML,
			crawled.CleanHTML,
			crawled.PlainText,
		)
		if err != nil {
			http.Error(w, "failed to save article content", http.StatusInternalServerError)
			return
		}

		result.Content = content
	}

	page := fmt.Sprintf(`
<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8">
  <title>%s</title>
  <style>
    body {
      font-family: Arial, sans-serif;
      max-width: 760px;
      margin: 40px auto;
      line-height: 1.7;
      color: #222;
      padding: 0 20px;
    }
    h1 {
      font-size: 34px;
      line-height: 1.25;
    }
    img {
      max-width: 100%%;
      height: auto;
    }
    .meta {
      color: #666;
      margin-bottom: 24px;
    }
    a {
      color: #0b57d0;
    }
  </style>
</head>
<body>
  <p><a href="%s" target="_blank">Mở bài gốc trên VnExpress</a></p>
  <h1>%s</h1>
  <div class="meta">%s</div>
  <article>%s</article>
</body>
</html>
`,
		template.HTMLEscapeString(result.Article.Title),
		template.HTMLEscapeString(result.Article.Url),
		template.HTMLEscapeString(result.Article.Title),
		template.HTMLEscapeString(result.Article.Author.String),
		result.Content.CleanHtml,
	)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(page))
}
