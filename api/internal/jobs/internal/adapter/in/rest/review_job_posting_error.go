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

// writeReviewError maps an error of approve or reject to a response.
func writeReviewError(
	ctx context.Context,
	w http.ResponseWriter,
	move domain.Move,
	publicID domain.JobPostingPublicID,
	err error,
) {
	if errors.Is(err, domain.ErrJobPostingNotFound) {
		httpresponse.NotFound(ctx, w)

		return
	}
	if invalid, ok := errors.AsType[*validation.Error](err); ok {
		httpresponse.ValidationError(ctx, w, invalid)

		return
	}
	if errors.Is(err, domain.ErrInvalidTransition) {
		httpresponse.InvalidStatus(ctx, w)

		return
	}
	if errors.Is(err, domain.ErrStaleRevision) {
		httpresponse.StaleRevision(ctx, w)

		return
	}
	if errors.Is(err, context.Canceled) {
		return
	}
	if errors.Is(err, errs.ErrUnavailable) {
		slog.WarnContext(ctx, "review job posting unavailable", "move", move, "publicId", publicID, "error", err)
		httpresponse.Unavailable(ctx, w)

		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		slog.WarnContext(ctx, "review job posting timed out", "move", move, "publicId", publicID, "error", err)
		httpresponse.Timeout(ctx, w)

		return
	}
	slog.ErrorContext(ctx, "review job posting", "move", move, "publicId", publicID, "error", err)
	httpresponse.Internal(ctx, w)
}
