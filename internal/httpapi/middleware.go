package httpapi

import (
	"context"
	"errors"
	"log"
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
			respondWithJSON(w, http.StatusUnauthorized,
				map[string]string{"error": "authentication required"})
			return
		}

		user, err := api.auth.CurrentUser(r.Context(), cookie.Value)
		if errors.Is(err, auth.ErrInvalidSession) {
			respondWithJSON(w, http.StatusUnauthorized,
				map[string]string{"error": "authentication required"})
			return
		}
		if err != nil {
			log.Printf("get current user: %v", err)
			respondWithJSON(w, http.StatusInternalServerError,
				map[string]string{"error": "internal server error"})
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
