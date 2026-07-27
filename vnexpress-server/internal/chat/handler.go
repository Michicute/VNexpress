package chat

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/respond"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

type CreateSessionRequest struct {
	Title string `json:"title"`
}

type SendMessageRequest struct {
	Content string `json:"content"`
}

func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetCurrentUser(r)
	if !ok {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	var body CreateSessionRequest
	_ = json.NewDecoder(r.Body).Decode(&body)

	session, err := h.service.CreateSession(r.Context(), user.ID, body.Title)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to create chat session",
		})
		return
	}

	respond.WriteJSON(w, http.StatusCreated, map[string]any{
		"session": session,
	})
}

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetCurrentUser(r)
	if !ok {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	sessions, err := h.service.ListSessions(r.Context(), user.ID)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to list chat sessions",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"sessions": sessions,
	})
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetCurrentUser(r)
	if !ok {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	sessionID, err := parseSessionID(r.URL.Path)
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid session id",
		})
		return
	}

	if _, err := h.service.GetSession(r.Context(), sessionID, user.ID); err != nil {
		respond.WriteJSON(w, http.StatusNotFound, map[string]string{
			"error": "chat session not found",
		})
		return
	}

	messages, err := h.service.ListMessages(r.Context(), sessionID)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to list messages",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"messages": messages,
	})
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetCurrentUser(r)
	if !ok {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	sessionID, err := parseSessionID(r.URL.Path)
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid session id",
		})
		return
	}

	if _, err := h.service.GetSession(r.Context(), sessionID, user.ID); err != nil {
		respond.WriteJSON(w, http.StatusNotFound, map[string]string{
			"error": "chat session not found",
		})
		return
	}

	var body SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	userMessage, err := h.service.AddMessage(r.Context(), sessionID, "user", body.Content, "", nil)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to save user message",
		})
		return
	}

	assistantMessage, err := h.service.ReplyWithTools(
		r.Context(),
		sessionID,
	)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "failed to save assistant message",
			"detail": err.Error(),
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"userMessage":      userMessage,
		"assistantMessage": assistantMessage,
	})
}

func parseSessionID(path string) (int64, error) {
	trimmed := strings.TrimPrefix(path, "/chat/sessions/")
	parts := strings.Split(trimmed, "/")

	return strconv.ParseInt(parts[0], 10, 64)
}
