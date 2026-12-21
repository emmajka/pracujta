package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/platform/httpresponse"
)

// RejectJobPosting reads the path parameter id, the public ID of the posting.
func (h *Handler) RejectJobPosting(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req rejectJobPostingRequest
	if err := dec.Decode(&req); err != nil {
		httpresponse.BodyError(ctx, w, err)

		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		httpresponse.BodyError(ctx, w, err)

		return
	}

	publicID := domain.JobPostingPublicID(r.PathValue("id"))
	status, err := h.rejectJobPostingUseCase.Reject(ctx, publicID, req.Rev, req.Reason)
	if err != nil {
		writeReviewError(ctx, w, domain.MoveReject, publicID, err)

		return
	}

	httpresponse.JSON(ctx, w, http.StatusOK, statusResponse{Status: string(status)})
}
