// Package domain holds the entities and rules of the jobs module.
package domain

// Status is where a job posting is in its lifecycle.
type Status string

// StatusDraft marks a posting that is not published yet.
const StatusDraft Status = "draft"

// JobPosting is a job offered by an employer.
type JobPosting struct {
	ID     string
	Title  string
	Status Status
}
