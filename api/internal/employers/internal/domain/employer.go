package domain

// EmployerID is the internal UUID. It never leaves the backend.
type EmployerID string

type EmployerPublicID string

type Employer struct {
	ID       EmployerID
	PublicID EmployerPublicID
	Name     string
}

// NewEmployer returns a *validation.Error when the name breaks a rule.
func NewEmployer(id EmployerID, publicID EmployerPublicID, name string) (*Employer, error) {
	return nil, nil
}
