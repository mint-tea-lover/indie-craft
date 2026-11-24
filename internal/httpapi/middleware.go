package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

type contextKey string

const contextUserKey contextKey = "user"

func (api *API) requireAuth(next http.HandlerFunc) http.HandlerFunc {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		user, err := api.auth.CurrentUser(r.Context(), cookie.Value)
		if errors.Is(err, auth.ErrInvalidSession) {
			respondWithError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if err != nil {
			respondWithInternalError(w, "get current user", err)
			return
		}

		ctx := context.WithValue(r.Context(), contextUserKey, user)
		next(w, r.WithContext(ctx))
	})
}

func currentUserFromContext(ctx context.Context) (auth.CurrentUser, bool) {
	user, ok := ctx.Value(contextUserKey).(auth.CurrentUser)
	return user, ok
}
