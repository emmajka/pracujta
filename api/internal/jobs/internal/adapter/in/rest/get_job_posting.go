package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/errs"
	"pracujta/internal/platform/httpresponse"
)

// GetJobPosting reads the path parameter id, the public ID of the posting.
func (h *Handler) GetJobPosting(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posting, err := h.getJobPostingUseCase.Get(ctx, domain.JobPostingPublicID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, domain.ErrJobPostingNotFound) {
			httpresponse.NotFound(ctx, w)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(ctx, "get job posting unavailable", "error", err)
			httpresponse.Unavailable(ctx, w)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(ctx, "get job posting timed out", "error", err)
			httpresponse.Timeout(ctx, w)

			return
		}
		slog.ErrorContext(ctx, "get job posting", "error", err)
		httpresponse.Internal(ctx, w)

		return
	}

	httpresponse.JSON(ctx, w, http.StatusOK, newGetJobPostingResponse(posting))
}
