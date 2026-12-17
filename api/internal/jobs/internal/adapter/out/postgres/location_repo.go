package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

var _ out.LocationRepo = (*LocationRepo)(nil)

type LocationRepo struct {
	db *pg.DB
}

func NewLocationRepo(db *pg.DB) *LocationRepo {
	return &LocationRepo{db: db}
}

func (r *LocationRepo) GetTypesByCodes(ctx context.Context, codes []string) (map[string]location.PlaceType, error) {
	const query = `SELECT code, type FROM jobs.locations WHERE code = ANY($1)`

	rows, err := r.db.Executor(ctx).Query(ctx, query, codes)
	if err != nil {
		return nil, fmt.Errorf("execute: %w", pg.WrapError(err))
	}

	var code string
	var placeType location.PlaceType
	placeTypeByCode := make(map[string]location.PlaceType, len(codes))
	_, err = pgx.ForEachRow(rows, []any{&code, &placeType}, func() error {
		placeTypeByCode[code] = placeType

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", pg.WrapError(err))
	}

	return placeTypeByCode, nil
}
