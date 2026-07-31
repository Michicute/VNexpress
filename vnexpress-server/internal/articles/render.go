package articles

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/Michicute/VNexpress/internal/analytics"
	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/respond"
)

type UpsertUserArticleReadParams struct {
	UserID    int64 `json:"user_id"`
	ArticleID int64 `json:"article_id"`
}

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

	event := analytics.NewContentViewedEvent(
		"vnexpress",
		"latest",
		result.Article.ID,
	)

	err = h.kafkaWriter.WriteJSON(
		r.Context(),
		h.topic,
		analytics.EventTypeContentsViewed,
		event,
	)

	if err != nil {
		return
	}

	user, ok := auth.GetCurrentUser(r)
	if ok {
		_ = h.service.RecordUserArticleRead(r.Context(), user.ID, result.Article.ID)
	}

	if !ok {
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
    article img {
		position: static !important;
		display: block;
		max-width: 100%%;
		width: 100%%;
		height: auto !important;
		max-height: none !important;
		margin: 16px auto;
		object-fit: contain;
	}

	figure,
		.picture,
		.fig-picture {
		position: static !important;
		display: block;
		width: 100%%;
	}
	article figure,
	article .picture,
	article .fig-picture,
	article .item_slide_show,
	article .block_thumb_slide_show {
		position: static !important;
		display: block !important;
		width: 100%% !important;
		height: auto !important;
		margin: 20px 0;
	}
	article figcaption,
	article .Image,
	article .desc_cation {
		color: #666;
		font-size: 14px;
		line-height: 1.5;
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
