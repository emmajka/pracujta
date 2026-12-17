package pg

// NullIfZero returns nil when v is the zero value, so a query stores NULL.
// Any other value comes back as a pointer to a copy.
func NullIfZero[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}

	return &v
}
