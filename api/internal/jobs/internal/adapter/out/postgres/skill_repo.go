package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.SkillRepo = (*SkillRepo)(nil)

type SkillRepo struct {
	db *pg.DB
}

func NewSkillRepo(db *pg.DB) *SkillRepo {
	return &SkillRepo{db: db}
}

func (r *SkillRepo) GetExistingCodes(ctx context.Context, codes []string) (map[string]struct{}, error) {
	const query = `SELECT code FROM jobs.skills WHERE code = ANY($1)`

	rows, err := r.db.Executor(ctx).Query(ctx, query, codes)
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	var code string
	existing := make(map[string]struct{}, len(codes))
	_, err = pgx.ForEachRow(rows, []any{&code}, func() error {
		existing[code] = struct{}{}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return existing, nil
}
