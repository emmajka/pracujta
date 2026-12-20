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

func (h *Handler) CreateJobPosting(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req createJobPostingRequest
	if err := dec.Decode(&req); err != nil {
		httpresponse.BodyError(ctx, w, err)

		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		httpresponse.BodyError(ctx, w, err)

		return
	}

	posting, err := h.createJobPostingUseCase.Create(ctx, req.command())
	if err != nil {
		if invalid, ok := errors.AsType[*validation.Error](err); ok {
			httpresponse.ValidationError(ctx, w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(ctx, "create job posting unavailable", "error", err)
			httpresponse.Unavailable(ctx, w)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(ctx, "create job posting timed out", "error", err)
			httpresponse.Timeout(ctx, w)

			return
		}
		slog.ErrorContext(ctx, "create job posting", "error", err)
		httpresponse.Internal(ctx, w)

		return
	}

	httpresponse.JSON(ctx, w, http.StatusCreated, createJobPostingResponse{
		ID:     string(posting.PublicID),
		Title:  posting.Title,
		Status: string(posting.Status),
	})
}
