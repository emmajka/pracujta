package domain

// JobPostingView is a posting as it is read: the saved posting and the
// employer's current name, which is looked up and not stored with it.
type JobPostingView struct {
	Posting  *JobPosting
	Employer EmployerSummary
}
