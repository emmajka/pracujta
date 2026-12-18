package out

import "context"

type CategoryRepo interface {
	// GetLeafByCodes maps each known code to whether it is a leaf. A code
	// that it does not know is left out of the result.
	GetLeafByCodes(ctx context.Context, codes []string) (map[string]bool, error)
}
