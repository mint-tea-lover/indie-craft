package httpapi

import (
	"context"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type ProjectReader interface {
	List(ctx context.Context) ([]project.Project, error)
	GetByID(ctx context.Context, id int64) (project.Project, error)
}

type API struct {
	projects ProjectReader
	auth     *auth.Service
}

func New(projects ProjectReader, authService *auth.Service) *API {
	return &API{
		projects: projects,
		auth:     authService,
	}
}
