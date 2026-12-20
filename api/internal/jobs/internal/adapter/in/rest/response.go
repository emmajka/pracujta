package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"pracujta/internal/shared/validation"
)

type validationErrorResponse struct {
	Errors []fieldErrorResponse `json:"errors"`
}

type fieldErrorResponse struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.ErrorContext(ctx, "write response", "error", err)
	}
}

func writeValidationError(ctx context.Context, w http.ResponseWriter, e *validation.Error) {
	body := validationErrorResponse{Errors: make([]fieldErrorResponse, len(e.Fields))}
	for i, f := range e.Fields {
		body.Errors[i] = fieldErrorResponse{Field: f.Field, Code: f.Code}
	}
	writeJSON(ctx, w, http.StatusUnprocessableEntity, body)
}

func writeBodyError(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)

		return
	}
	http.Error(w, "invalid request body", http.StatusBadRequest)
}
