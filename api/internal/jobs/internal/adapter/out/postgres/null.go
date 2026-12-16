package postgres

// nullIfZero stores a zero value, which means absent in the domain, as NULL.
func nullIfZero[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}

	return &v
}
