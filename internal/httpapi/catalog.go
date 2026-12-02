package httpapi

import (
	"context"
	"net/http"

	"github.com/mint-tea-lover/indie-craft/internal/catalog"
)

type CatalogReader interface {
	ListPositions(ctx context.Context) ([]catalog.Item, error)
	ListSkills(ctx context.Context) ([]catalog.Item, error)
	ListGenres(ctx context.Context) ([]catalog.Item, error)
}

func (api *API) ListPositions(w http.ResponseWriter, r *http.Request) {
	items, err := api.catalog.ListPositions(r.Context())
	respondWithCatalog(w, items, err, "list positions")
}

func (api *API) ListSkills(w http.ResponseWriter, r *http.Request) {
	items, err := api.catalog.ListSkills(r.Context())
	respondWithCatalog(w, items, err, "list skills")
}

func (api *API) ListGenres(w http.ResponseWriter, r *http.Request) {
	items, err := api.catalog.ListGenres(r.Context())
	respondWithCatalog(w, items, err, "list genres")
}

func respondWithCatalog(w http.ResponseWriter, items []catalog.Item, err error, operation string) {
	if err != nil {
		respondWithInternalError(w, operation, err)
		return
	}
	respondWithJSON(w, http.StatusOK, items)
}
