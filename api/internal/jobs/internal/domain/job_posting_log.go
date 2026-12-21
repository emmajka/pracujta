package domain

// LogKind says which move a log row records.
type LogKind string

const LogKindSubmitted LogKind = "submitted"

// JobPostingLogEntry is one row to append to a posting's history.
type JobPostingLogEntry struct {
	JobPostingID JobPostingID
	Kind         LogKind
	FromStatus   Status
	ToStatus     Status
}
