package out

type PublicIDGenerator interface {
	NewPublicID() string
}
