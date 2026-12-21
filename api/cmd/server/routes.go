package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
	"pracujta/internal/platform/httpresponse"
)

func routes(j jobs.Module, e employers.Module) http.Handler {
	r := chi.NewRouter()
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { httpresponse.NotFound(r.Context(), w) })
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		for _, method := range []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		} {
			if r.Match(chi.NewRouteContext(), method, req.URL.Path) {
				w.Header().Add("Allow", method)
			}
		}
		httpresponse.MethodNotAllowed(req.Context(), w)
	})
	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/jobs", j.CreateJobPosting)
		api.Get("/jobs/{id}", j.GetJobPosting)
		api.Post("/jobs/{id}/submit", j.SubmitJobPosting)
		api.Post("/jobs/{id}/approve", j.ApproveJobPosting)
		api.Post("/jobs/{id}/reject", j.RejectJobPosting)
		api.Post("/employers", e.RegisterEmployer)
	})

	return r
}
