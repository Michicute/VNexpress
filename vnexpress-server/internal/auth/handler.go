package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/Michicute/VNexpress/internal/respond"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	queries *sqlc.Queries
	auth    *Service
}

func NewHandler(queries *sqlc.Queries, authService *Service) *Handler {
	return &Handler{
		queries: queries,
		auth:    authService,
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type LoginResponse struct {
	AccessToken string       `json:"accessToken"`
	TokenType   string       `json:"tokenType"`
	User        UserResponse `json:"user"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	user, err := h.queries.GetUserByEmail(r.Context(), body.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid email or password",
			})
			return
		}

		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to login",
		})
		return
	}

	if err := h.auth.CheckPassword(body.Password, user.PasswordHash); err != nil {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid email or password",
		})
		return
	}

	token, err := h.auth.CreateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to create token",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		User: UserResponse{
			ID:    user.ID,
			Email: user.Email,
			Role:  user.Role,
		},
	})
}

type SeedAdminRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) SeedAdmin(w http.ResponseWriter, r *http.Request) {
	var body SeedAdminRequest

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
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
		Role:         "ADMIN",
	})
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Failed to create admin",
		})
		return
	}

	respond.WriteJSON(w, http.StatusCreated, UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := GetCurrentUser(r)
	if !ok {
		respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
		return
	}

	respond.WriteJSON(w, http.StatusOK, UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	})
}
