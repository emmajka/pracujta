package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain/location"
)

type LocationRepo interface {
	// GetTypesByCodes leaves a code that it does not know out of the result.
	GetTypesByCodes(ctx context.Context, codes []string) (map[string]location.PlaceType, error)
}
