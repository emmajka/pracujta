package httpresponse

import (
	"context"
	"net/http"

	"pracujta/internal/shared/validation"
)

type validationErrorBody struct {
	Errors []fieldErrorBody `json:"errors"`
}

type fieldErrorBody struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func ValidationError(ctx context.Context, w http.ResponseWriter, e *validation.Error) {
	body := validationErrorBody{Errors: make([]fieldErrorBody, len(e.Fields))}
	for i, f := range e.Fields {
		body.Errors[i] = fieldErrorBody{Field: f.Field, Code: f.Code}
	}
	JSON(ctx, w, http.StatusUnprocessableEntity, body)
}
