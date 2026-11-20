package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

type registerRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (api *API) Register(w http.ResponseWriter, r *http.Request) {
	const maxRegisterBodyBytes = 8 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxRegisterBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request registerRequest
	if err := decoder.Decode(&request); err != nil {
		respondWithRegisterBodyError(w, err)
		return
	}
	// Only whitespace may follow the registration object.
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		respondWithRegisterBodyError(w, err)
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

func respondWithRegisterBodyError(w http.ResponseWriter, err error) {
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		RespondWithJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body is too large"})
		return
	}
	RespondWithJSON(w, http.StatusBadRequest, map[string]string{"error": "expected a single registration JSON object"})
}
