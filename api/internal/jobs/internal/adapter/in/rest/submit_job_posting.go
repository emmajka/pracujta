package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/httpresponse"
	"pracujta/internal/shared/validation"
)

// SubmitJobPosting reads the path parameter id, the public ID of the posting.
// It ignores the request body.
func (h *Handler) SubmitJobPosting(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	status, err := h.submitJobPostingUseCase.Submit(ctx, domain.JobPostingPublicID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, domain.ErrJobPostingNotFound) {
			httpresponse.NotFound(ctx, w)

			return
		}
		if errors.Is(err, domain.ErrInvalidTransition) {
			httpresponse.InvalidStatus(ctx, w)

			return
		}
		if invalid, ok := errors.AsType[*validation.Error](err); ok {
			httpresponse.ValidationError(ctx, w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(ctx, "submit job posting unavailable", "error", err)
			httpresponse.Unavailable(ctx, w)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(ctx, "submit job posting timed out", "error", err)
			httpresponse.Timeout(ctx, w)

			return
		}
		slog.ErrorContext(ctx, "submit job posting", "error", err)
		httpresponse.Internal(ctx, w)

		return
	}

	httpresponse.JSON(ctx, w, http.StatusOK, submitJobPostingResponse{Status: string(status)})
}
