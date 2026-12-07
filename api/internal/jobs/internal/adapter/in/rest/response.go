package rest

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"pracujta/internal/jobs/internal/domain"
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

func writeValidationError(ctx context.Context, w http.ResponseWriter, e *domain.ValidationError) {
	body := validationErrorResponse{Errors: make([]fieldErrorResponse, len(e.Fields))}
	for i, f := range e.Fields {
		body.Errors[i] = fieldErrorResponse{Field: f.Field, Code: f.Code}
	}
	writeJSON(ctx, w, http.StatusUnprocessableEntity, body)
}
