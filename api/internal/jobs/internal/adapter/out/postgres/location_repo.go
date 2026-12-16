package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.LocationRepo = (*LocationRepo)(nil)

type LocationRepo struct {
	pool *pgxpool.Pool
}

func NewLocationRepo(pool *pgxpool.Pool) *LocationRepo {
	return &LocationRepo{pool: pool}
}

func (r *LocationRepo) GetTypesByCodes(ctx context.Context, codes []string) (map[string]domain.PlaceType, error) {
	const query = `SELECT code, type FROM jobs.locations WHERE code = ANY($1)`

	rows, err := r.pool.Query(ctx, query, codes)
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	var code string
	var placeType domain.PlaceType
	placeTypeByCode := make(map[string]domain.PlaceType, len(codes))
	_, err = pgx.ForEachRow(rows, []any{&code, &placeType}, func() error {
		placeTypeByCode[code] = placeType

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return placeTypeByCode, nil
}
