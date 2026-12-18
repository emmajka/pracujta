package out

import "context"

type SkillRepo interface {
	// GetExistingCodes leaves a code that it does not know out of the result.
	GetExistingCodes(ctx context.Context, codes []string) (map[string]struct{}, error)
}
