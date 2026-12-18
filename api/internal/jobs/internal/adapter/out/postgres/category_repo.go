package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.CategoryRepo = (*CategoryRepo)(nil)

type CategoryRepo struct {
	db *pg.DB
}

func NewCategoryRepo(db *pg.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) GetLeafByCodes(ctx context.Context, codes []string) (map[string]bool, error) {
	const query = `
		SELECT
			c.code,
			EXISTS (SELECT 1 FROM jobs.categories child WHERE child.parent_code = c.code)
		FROM jobs.categories c
		WHERE c.code = ANY($1)`

	rows, err := r.db.Executor(ctx).Query(ctx, query, codes)
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	var (
		code        string
		hasChildren bool
	)
	leaves := make(map[string]bool, len(codes))
	_, err = pgx.ForEachRow(rows, []any{&code, &hasChildren}, func() error {
		leaves[code] = !hasChildren

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return leaves, nil
}
