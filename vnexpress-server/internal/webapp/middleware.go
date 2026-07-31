package webapp

import (
	"net/http"

	"github.com/Michicute/VNexpress/internal/auth"
)

func (h *Handler) RequireWebAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := h.currentUser(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		next(w, auth.WithCurrentUser(r, user))
	}
}
