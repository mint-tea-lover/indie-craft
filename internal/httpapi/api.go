package httpapi

import (
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/project"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type API struct {
	projects                   *project.Service
	vacancies                  *vacancy.Service
	auth                       *auth.Service
	allowInsecureSessionCookie bool
}

func New(projects *project.Service, vacancies *vacancy.Service, authService *auth.Service, allowInsecureSessionCookie bool) *API {
	return &API{
		projects:                   projects,
		vacancies:                  vacancies,
		auth:                       authService,
		allowInsecureSessionCookie: allowInsecureSessionCookie,
	}
}
