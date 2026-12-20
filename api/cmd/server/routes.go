package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"pracujta/internal/employers"
	"pracujta/internal/jobs"
)

func routes(j jobs.Handlers, e employers.Handlers) http.Handler {
	r := chi.NewRouter()
	r.Route("/api/v1", func(api chi.Router) {
		api.Post("/jobs", j.CreateJobPosting)
		api.Get("/jobs/{id}", j.GetJobPosting)
		api.Post("/employers", e.RegisterEmployer)
	})

	return r
}
