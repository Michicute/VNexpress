package auth

import (
	"context"
	"net/http"
)

type contextKey string

const currentUserKey contextKey = "currentUser"

type CurrentUser struct {
	ID    int64
	Email string
	Role  string
}

func WithCurrentUser(r *http.Request, user CurrentUser) *http.Request {
	ctx := context.WithValue(r.Context(), currentUserKey, user)
	return r.WithContext(ctx)
}

func GetCurrentUser(r *http.Request) (CurrentUser, bool) {
	user, ok := r.Context().Value(currentUserKey).(CurrentUser)
	return user, ok
}
