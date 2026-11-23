package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

type registerRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

const SessionCookieName = "session_token"

func (api *API) Register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	id, err := api.auth.Register(r.Context(), auth.RegisterInput(request))
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusCreated, map[string]int64{"id": id})
	case errors.Is(err, auth.ErrInvalidRegistration):
		respondWithJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, auth.ErrUserAlreadyExists):
		respondWithJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		log.Printf("register user: %v", err)
		respondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}

func (api *API) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}
	if strings.TrimSpace(request.Username) == "" || request.Password == "" {
		respondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password are required"})
		return
	}

	token, expiresAt, err := api.auth.Login(r.Context(), request.Username, request.Password)

	if errors.Is(err, auth.ErrInvalidCredentials) {
		respondWithJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}
	if err != nil {
		log.Printf("log in user: %v", err)
		respondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expiresAt,
		Secure:   !api.allowInsecureSessionCookie,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (api *API) Me(w http.ResponseWriter, r *http.Request) {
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

	respondWithJSON(w, http.StatusOK, user)
}

func (api *API) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		if err := api.auth.Logout(r.Context(), cookie.Value); err != nil {
			log.Printf("log out user: %v", err)
			respondWithJSON(w, http.StatusInternalServerError,
				map[string]string{"error": "internal server error"})
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   !api.allowInsecureSessionCookie,
	})
	w.WriteHeader(http.StatusNoContent)
}
