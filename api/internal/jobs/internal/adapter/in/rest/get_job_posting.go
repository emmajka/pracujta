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
	posting, err := h.getJobPostingUseCase.Get(r.Context(), domain.JobPostingPublicID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, domain.ErrJobPostingNotFound) {
			http.Error(w, "job posting not found", http.StatusNotFound)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(r.Context(), "get job posting unavailable", "error", err)
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(r.Context(), "get job posting timed out", "error", err)
			http.Error(w, "request timed out", http.StatusGatewayTimeout)

			return
		}
		slog.ErrorContext(r.Context(), "get job posting", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	httpresponse.JSON(r.Context(), w, http.StatusOK, newGetJobPostingResponse(posting))
}
