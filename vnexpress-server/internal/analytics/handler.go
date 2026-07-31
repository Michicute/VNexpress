package analytics

import (
	"net/http"
	"strconv"

	"github.com/Michicute/VNexpress/internal/respond"
)

type AnalyticsHandler struct {
	service *Service
}

func NewAnalyticsHandler(service *Service) *AnalyticsHandler {
	return &AnalyticsHandler{
		service: service,
	}
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}

	return value
}

func (h *AnalyticsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	minutes := parseIntQuery(r, "minutes", 15)

	items, err := h.service.ListArticleMetricsInRange(r.Context(), minutes)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to load analytics overview",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *AnalyticsHandler) ByMinute(w http.ResponseWriter, r *http.Request) {
	minutes := parseIntQuery(r, "minutes", 15)
	limit := parseIntQuery(r, "limit", 60)

	items, err := h.service.ListArticleMetricsByMinute(r.Context(), minutes, limit)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to load analytics by minute",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *AnalyticsHandler) ContentCrawl(w http.ResponseWriter, r *http.Request) {
	minutes := parseIntQuery(r, "minutes", 15)

	items, err := h.service.ListContentCrawl(r.Context(), minutes)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to load analytics by minute",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *AnalyticsHandler) ContentView(w http.ResponseWriter, r *http.Request) {
	minutes := parseIntQuery(r, "minutes", 15)

	items, err := h.service.ListContentView(r.Context(), minutes)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to load analytics by minute",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}
