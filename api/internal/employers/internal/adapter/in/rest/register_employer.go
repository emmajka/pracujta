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
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req registerEmployerRequest
	if err := dec.Decode(&req); err != nil {
		httpresponse.BodyError(w, err)

		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		httpresponse.BodyError(w, err)

		return
	}

	employer, err := h.registerEmployerUseCase.Register(r.Context(), req.command())
	if err != nil {
		if invalid, ok := errors.AsType[*validation.Error](err); ok {
			httpresponse.ValidationError(r.Context(), w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(r.Context(), "register employer unavailable", "error", err)
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(r.Context(), "register employer timed out", "error", err)
			http.Error(w, "request timed out", http.StatusGatewayTimeout)

			return
		}
		slog.ErrorContext(r.Context(), "register employer", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	httpresponse.JSON(r.Context(), w, http.StatusCreated, newRegisterEmployerResponse(employer))
}
