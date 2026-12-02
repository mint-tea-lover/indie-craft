package httpapi

import "net/http"

func (api *API) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /docs/{$}", serveSwagger)
	mux.HandleFunc("GET /openapi.yaml", serveOpenAPI)

	mux.HandleFunc("GET /positions", api.ListPositions)
	mux.HandleFunc("GET /skills", api.ListSkills)
	mux.HandleFunc("GET /genres", api.ListGenres)

	mux.HandleFunc("GET /projects", api.ListProjects)
	mux.HandleFunc("GET /projects/{id}", api.GetProject)
	mux.HandleFunc("GET /projects/{id}/members", api.requireAuth(api.ListProjectMembers))
	mux.HandleFunc("POST /projects", api.requireAuth(api.CreateProject))
	mux.HandleFunc("POST /auth/register", api.Register)
	mux.HandleFunc("POST /auth/login", api.Login)
	mux.HandleFunc("GET /me", api.requireAuth(api.Me))
	mux.HandleFunc("PATCH /me", api.requireAuth(api.UpdateMe))
	mux.HandleFunc("GET /me/projects", api.requireAuth(api.ListMyProjects))
	mux.HandleFunc("GET /me/projects/{id}", api.requireAuth(api.GetMyProject))
	mux.HandleFunc("PATCH /me/projects/{id}", api.requireAuth(api.UpdateProject))
	mux.HandleFunc("GET /me/applications", api.requireAuth(api.ListMyApplications))
	mux.HandleFunc("GET /me/projects/{id}/vacancies", api.requireAuth(api.ListMyProjectVacancies))
	mux.HandleFunc("POST /auth/logout", api.Logout)
	mux.HandleFunc("PATCH /projects/{id}", api.requireAuth(api.UpdateProject))
	mux.HandleFunc("POST /projects/{id}/vacancies", api.requireAuth(api.CreateVacancy))
	mux.HandleFunc("GET /projects/{id}/vacancies", api.ListProjectVacancies)
	mux.HandleFunc("GET /vacancies", api.ListOpenVacancies)
	mux.HandleFunc("PATCH /vacancies/{id}", api.requireAuth(api.UpdateVacancy))
	mux.HandleFunc("POST /vacancies/{id}/applications", api.requireAuth(api.CreateApplication))
	mux.HandleFunc("GET /vacancies/{id}/applications", api.requireAuth(api.ListVacancyApplications))
	mux.HandleFunc("PATCH /applications/{id}", api.requireAuth(api.ReviewApplication))

	return mux
}
