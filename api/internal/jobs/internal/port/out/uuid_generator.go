package out

type UUIDGenerator interface {
	NewUUID() (string, error)
}
