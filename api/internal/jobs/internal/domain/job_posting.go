package domain

type Status string

const StatusDraft Status = "draft"

type JobPosting struct {
	ID     string
	Title  string
	Status Status
}
