package httpresponse

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

func JSON(ctx context.Context, w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.ErrorContext(ctx, "write response", "error", err)
	}
}
