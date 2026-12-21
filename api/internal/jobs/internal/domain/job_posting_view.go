package domain

import "time"

// JobPostingView is a posting as it is read: the saved posting and the
// employer's current name, which is looked up and not stored with it.
// Rejection is set only when the posting's latest move is a rejection.
type JobPostingView struct {
	Posting   *JobPosting
	Employer  EmployerSummary
	Rejection *Rejection
}

// Rejection is why a reviewer sent a posting back, and when.
type Rejection struct {
	Reason     string
	RejectedAt time.Time
}
