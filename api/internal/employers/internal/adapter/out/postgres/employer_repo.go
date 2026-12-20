package postgres

import (
	"context"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.EmployerRepo = (*EmployerRepo)(nil)

type EmployerRepo struct {
	db *pg.DB
}

func NewEmployerRepo(db *pg.DB) *EmployerRepo {
	return &EmployerRepo{db: db}
}

func (r *EmployerRepo) Create(ctx context.Context, employer *domain.Employer) error {
	return nil
}
