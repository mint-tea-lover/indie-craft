package httpapi

import (
	"github.com/mint-tea-lover/indie-craft/internal/application"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/project"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type API struct {
	projects                   *project.Service
	vacancies                  *vacancy.Service
	applications               *application.Service
	auth                       *auth.Service
	catalog                    CatalogReader
	allowInsecureSessionCookie bool
}

func New(projects *project.Service, vacancies *vacancy.Service, applications *application.Service, authService *auth.Service, catalog CatalogReader, allowInsecureSessionCookie bool) *API {
	return &API{
		projects:                   projects,
		vacancies:                  vacancies,
		applications:               applications,
		auth:                       authService,
		catalog:                    catalog,
		allowInsecureSessionCookie: allowInsecureSessionCookie,
	}
}
