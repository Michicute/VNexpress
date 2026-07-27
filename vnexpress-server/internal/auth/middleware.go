package auth

import (
	"net/http"
	"strings"

	"github.com/Michicute/VNexpress/internal/respond"
)

func RequireAuth(authService *Service, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Missing authorization header",
			})
			return
		}

		tokenText, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || strings.TrimSpace(tokenText) == "" {
			respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid authorization header",
			})
			return
		}

		tokenText = strings.TrimSpace(tokenText)

		claims, err := authService.ParseAccessToken(tokenText)
		if err != nil {
			respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid token",
			})
			return
		}

		currentUser := CurrentUser{
			ID:    claims.UserID,
			Email: claims.Email,
			Role:  claims.Role,
		}

		next(w, WithCurrentUser(r, currentUser))
	}
}

func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := GetCurrentUser(r)
		if !ok {
			respond.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Authentication required",
			})
			return
		}

		if user.Role != role {
			respond.WriteJSON(w, http.StatusForbidden, map[string]string{
				"error": "Forbidden",
			})
			return
		}

		next(w, r)
	}
}
