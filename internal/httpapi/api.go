package httpapi

import (
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type API struct {
	projects *project.Service
	auth     *auth.Service
}

func New(projects *project.Service, authService *auth.Service) *API {
	return &API{
		projects: projects,
		auth:     authService,
	}
}
