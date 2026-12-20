package domain

// EmployerID is the employer's internal UUID. It never leaves the backend.
type EmployerID string

type EmployerPublicID string

// Employer is what a posting knows of the employer that posts it. The
// employers module owns the employer itself.
type Employer struct {
	ID       EmployerID
	PublicID EmployerPublicID
	Name     string
}
