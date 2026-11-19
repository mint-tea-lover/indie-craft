package httpapi

import (
	"context"

	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type ProjectReader interface {
	List(ctx context.Context) ([]project.Project, error)
	GetByID(ctx context.Context, id int64) (project.Project, error)
}

type API struct {
	projects ProjectReader
}

func New(projects ProjectReader) *API {
	return &API{projects: projects}
}
