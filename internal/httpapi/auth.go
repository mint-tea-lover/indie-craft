package httpapi

import (
	"encoding/json"
	"errors"
	"io"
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

const sessionCookieName = "session_token"

func (api *API) Register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := decodeAuthJSON(w, r, &request); err != nil {
		respondWithAuthBodyError(w, err)
		return
	}

	id, err := api.auth.Register(r.Context(), auth.RegisterInput(request))
	switch {
	case err == nil:
		RespondWithJSON(w, http.StatusCreated, map[string]int64{"id": id})
	case errors.Is(err, auth.ErrInvalidRegistration):
		RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, auth.ErrUserAlreadyExists):
		RespondWithJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		log.Printf("register user: %v", err)
		RespondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}

func (api *API) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeAuthJSON(w, r, &request); err != nil {
		respondWithAuthBodyError(w, err)
		return
	}
	if strings.TrimSpace(request.Username) == "" || request.Password == "" {
		RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password are required"})
		return
	}

	token, expiresAt, err := api.auth.Login(r.Context(), request.Username, request.Password)

	if errors.Is(err, auth.ErrInvalidCredentials) {
		RespondWithJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}
	if err != nil {
		log.Printf("log in user: %v", err)
		RespondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expiresAt,
		Secure:   !api.allowInsecureSessionCookie,
	})

	w.WriteHeader(http.StatusNoContent)
}

func respondWithAuthBodyError(w http.ResponseWriter, err error) {
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		RespondWithJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body is too large"})
		return
	}
	RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "expected a single authentication JSON object"})
}

func decodeAuthJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	const maxAuthBodyBytes = 8 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}
	// Only whitespace may follow the first JSON value.
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("unexpected second JSON value")
	}
	return nil
}

func (api *API) Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		RespondWithJSON(w, http.StatusUnauthorized,
			map[string]string{"error": "authentication required"})
		return
	}

	user, err := api.auth.CurrentUser(r.Context(), cookie.Value)
	if errors.Is(err, auth.ErrInvalidSession) {
		RespondWithJSON(w, http.StatusUnauthorized,
			map[string]string{"error": "authentication required"})
		return
	}
	if err != nil {
		log.Printf("get current user: %v", err)
		RespondWithJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "internal server error"})
		return
	}

	RespondWithJSON(w, http.StatusOK, user)
}

func (api *API) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := api.auth.Logout(r.Context(), cookie.Value); err != nil {
			log.Printf("log out user: %v", err)
			RespondWithJSON(w, http.StatusInternalServerError,
				map[string]string{"error": "internal server error"})
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   !api.allowInsecureSessionCookie,
	})
	w.WriteHeader(http.StatusNoContent)
}
