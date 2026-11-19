package httpapi

import "net/http"

func (api *API) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /projects", api.ListProjects)
	mux.HandleFunc("GET /projects/{id}", api.GetProject)

	return mux
}
