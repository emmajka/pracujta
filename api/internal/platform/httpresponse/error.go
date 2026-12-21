package httpresponse

import (
	"context"
	"net/http"
)

type errorsBody struct {
	Errors []errorEntry `json:"errors"`
}

type errorEntry struct {
	// Field is empty for an error that is not about one field.
	Field string `json:"field,omitempty"`
	Code  string `json:"code"`
}

func NotFound(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusNotFound, "not_found")
}

func InvalidStatus(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusConflict, "invalid_status")
}

func StaleRevision(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusConflict, "stale_revision")
}

func MethodNotAllowed(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusMethodNotAllowed, "method_not_allowed")
}

func Unavailable(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusServiceUnavailable, "unavailable")
}

func Timeout(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusGatewayTimeout, "timeout")
}

func Internal(ctx context.Context, w http.ResponseWriter) {
	writeError(ctx, w, http.StatusInternalServerError, "internal_error")
}

func writeError(ctx context.Context, w http.ResponseWriter, status int, code string) {
	JSON(ctx, w, status, errorsBody{Errors: []errorEntry{{Code: code}}})
}
