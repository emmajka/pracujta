package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.EmployerRepo = (*EmployerRepo)(nil)

// publicIDConstraint is the unique constraint on employers.public_id. It is
// named in the migration, so the name here must match it.
const publicIDConstraint = "employers_public_id_key"

type EmployerRepo struct {
	db *pg.DB
}

func NewEmployerRepo(db *pg.DB) *EmployerRepo {
	return &EmployerRepo{db: db}
}

func (r *EmployerRepo) Create(ctx context.Context, employer *domain.Employer) error {
	const query = `
		INSERT INTO employers.employers (
			id,
			public_id,
			name
		)
		VALUES (
			@id,
			@public_id,
			@name
		)`

	_, err := r.db.Executor(ctx).Exec(ctx, query, pgx.StrictNamedArgs{
		"id":        string(employer.ID),
		"public_id": string(employer.PublicID),
		"name":      employer.Name,
	})
	// Only a broken public ID constraint means a retry with a new ID can work.
	// Any other violation, such as a duplicate id, stays a plain error.
	if pg.IsUniqueViolation(err, publicIDConstraint) {
		return fmt.Errorf("execute: %w", out.ErrPublicIDTaken)
	}
	if err != nil {
		return fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	return nil
}

func (r *EmployerRepo) GetByPublicID(
	ctx context.Context,
	publicID domain.EmployerPublicID,
) (*domain.Employer, error) {
	const query = `
		SELECT
			id::text,
			public_id,
			name
		FROM employers.employers
		WHERE public_id = $1`

	var employer domain.Employer
	err := r.db.Executor(ctx).QueryRow(ctx, query, string(publicID)).Scan(
		&employer.ID,
		&employer.PublicID,
		&employer.Name,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmployerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query row: %w", pg.WrapError(err))
	}

	return &employer, nil
}

func (r *EmployerRepo) GetByID(ctx context.Context, id domain.EmployerID) (*domain.Employer, error) {
	const query = `
		SELECT
			id::text,
			public_id,
			name
		FROM employers.employers
		WHERE id = $1`

	var employer domain.Employer
	err := r.db.Executor(ctx).QueryRow(ctx, query, string(id)).Scan(
		&employer.ID,
		&employer.PublicID,
		&employer.Name,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmployerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query row: %w", pg.WrapError(err))
	}

	return &employer, nil
}
