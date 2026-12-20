package httpresponse

import (
	"context"
	"errors"
	"net/http"
)

func BodyError(ctx context.Context, w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeError(ctx, w, http.StatusRequestEntityTooLarge, "body_too_large")

		return
	}
	writeError(ctx, w, http.StatusBadRequest, "invalid_body")
}
