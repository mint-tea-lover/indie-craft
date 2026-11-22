package httpapi

import (
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type API struct {
	projects                   *project.Service
	auth                       *auth.Service
	allowInsecureSessionCookie bool
}

func New(projects *project.Service, authService *auth.Service, allowInsecureSessionCookie bool) *API {
	return &API{
		projects:                   projects,
		auth:                       authService,
		allowInsecureSessionCookie: allowInsecureSessionCookie,
	}
}
