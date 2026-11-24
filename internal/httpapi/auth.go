package httpapi

import (
	"errors"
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
		respondWithError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, auth.ErrUserAlreadyExists):
		respondWithError(w, http.StatusConflict, err.Error())
	default:
		respondWithInternalError(w, "register user", err)
	}
}

func (api *API) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}
	if strings.TrimSpace(request.Username) == "" || request.Password == "" {
		respondWithError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	token, expiresAt, err := api.auth.Login(r.Context(), request.Username, request.Password)

	if errors.Is(err, auth.ErrInvalidCredentials) {
		respondWithError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		respondWithInternalError(w, "log in user", err)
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
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	respondWithJSON(w, http.StatusOK, user)
}

func (api *API) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		if err := api.auth.Logout(r.Context(), cookie.Value); err != nil {
			respondWithInternalError(w, "log out user", err)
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
