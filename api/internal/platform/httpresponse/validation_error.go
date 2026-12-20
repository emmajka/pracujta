package httpresponse

import (
	"context"
	"net/http"

	"pracujta/internal/shared/validation"
)

func ValidationError(ctx context.Context, w http.ResponseWriter, e *validation.Error) {
	body := errorsBody{Errors: make([]errorEntry, len(e.Fields))}
	for i, f := range e.Fields {
		body.Errors[i] = errorEntry{Field: f.Field, Code: f.Code}
	}
	JSON(ctx, w, http.StatusUnprocessableEntity, body)
}
