package users

import (
	"encoding/json"
	"net/http"

	"github.com/Michicute/VNexpress/internal/auth"
	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/respond"
)

type Handler struct {
	queries *sqlc.Queries
	auth    *auth.Service
}

func NewHandler(queries *sqlc.Queries, authService *auth.Service) *Handler {
	return &Handler{
		queries: queries,
		auth:    authService,
	}
}

type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UserResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if body.Role != "ADMIN" && body.Role != "USER" {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Role must be ADMIN or USER",
		})
		return
	}

	passwordHash, err := h.auth.HashPassword(body.Password)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to hash password",
		})
		return
	}

	user, err := h.queries.CreateUser(r.Context(), sqlc.CreateUserParams{
		Email:        body.Email,
		PasswordHash: passwordHash,
		Role:         body.Role,
	})
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Failed to create user",
		})
		return
	}

	respond.WriteJSON(w, http.StatusCreated, UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.queries.ListUsers(r.Context())
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to list users",
		})
		return
	}

	users := make([]UserResponse, 0, len(rows))
	for _, row := range rows {
		users = append(users, UserResponse{
			ID:    row.ID,
			Email: row.Email,
			Role:  row.Role,
		})
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"users": users,
	})
}
