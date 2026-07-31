package articles

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Michicute/VNexpress/internal/crawler"
	"github.com/Michicute/VNexpress/internal/kafka"
	"github.com/Michicute/VNexpress/internal/respond"
)

type Handler struct {
	service     *Service
	crawler     *crawler.VnExpressCrawler
	kafkaWriter *kafka.Writer
	topic       string
}

func NewHandler(service *Service, vnCrawler *crawler.VnExpressCrawler, kafkaWriter *kafka.Writer, topic string) *Handler {
	return &Handler{
		service:     service,
		crawler:     vnCrawler,
		kafkaWriter: kafkaWriter,
		topic:       topic,
	}
}

func (h *Handler) CrawlLatest(w http.ResponseWriter, r *http.Request) {
	crawlerPreviews, err := h.crawler.FetchLatest(r.Context())
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to fetch latest articles",
		})
		return
	}

	previews := make([]ArticlePreview, 0, len(crawlerPreviews))
	for _, item := range crawlerPreviews {
		previews = append(previews, ArticlePreview{
			Title:       item.Title,
			Summary:     item.Summary,
			Author:      item.Author,
			Source:      item.Source,
			Category:    item.Category,
			URL:         item.URL,
			PublishedAt: item.PublishedAt,
		})
	}

	articles, err := h.service.SavePreviews(r.Context(), previews)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to save articles",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"articles": articles,
	})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	category := r.URL.Query().Get("category")

	limitValue := int32(20)
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err == nil {
			limitValue = int32(parsed)
		}
	}

	articles, err := h.service.List(r.Context(), query, category, limitValue)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to list articles",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"articles": articles,
	})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	idText := strings.TrimPrefix(r.URL.Path, "/articles/")
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid article id",
		})
		return
	}

	result, hasContent, err := h.service.GetWithContent(r.Context(), id)
	if err != nil {
		respond.WriteJSON(w, http.StatusNotFound, map[string]string{
			"error": "article not found",
		})
		return
	}

	if !hasContent {
		crawled, err := h.crawler.FetchArticleContent(r.Context(), result.Article.Url)
		if err != nil {
			respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "failed to crawl article content",
			})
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
			respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "failed to save article content",
			})
			return
		}

		result.Content = content
	}

	respond.WriteJSON(w, http.StatusOK, result)
}
