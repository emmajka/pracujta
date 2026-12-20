package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/httpresponse"
	"pracujta/internal/shared/validation"
)

func (h *Handler) RegisterEmployer(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req registerEmployerRequest
	if err := dec.Decode(&req); err != nil {
		httpresponse.BodyError(ctx, w, err)

		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		httpresponse.BodyError(ctx, w, err)

		return
	}

	employer, err := h.registerEmployerUseCase.Register(ctx, req.command())
	if err != nil {
		if invalid, ok := errors.AsType[*validation.Error](err); ok {
			httpresponse.ValidationError(ctx, w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(ctx, "register employer unavailable", "error", err)
			httpresponse.Unavailable(ctx, w)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(ctx, "register employer timed out", "error", err)
			httpresponse.Timeout(ctx, w)

			return
		}
		slog.ErrorContext(ctx, "register employer", "error", err)
		httpresponse.Internal(ctx, w)

		return
	}

	httpresponse.JSON(ctx, w, http.StatusCreated, newRegisterEmployerResponse(employer))
}
