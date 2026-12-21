package domain

import "time"

// LogKind says which move a log row records.
type LogKind string

const (
	LogKindSubmitted LogKind = "submitted"
	LogKindApproved  LogKind = "approved"
	LogKindRejected  LogKind = "rejected"
)

// JobPostingLogEntry is one row to append to a posting's history.
type JobPostingLogEntry struct {
	JobPostingID JobPostingID
	Kind         LogKind
	FromStatus   Status
	ToStatus     Status
	Reason       string
}

// JobPostingLogRecord is one stored row of a posting's history.
type JobPostingLogRecord struct {
	Kind      LogKind
	Reason    string
	CreatedAt time.Time
}
