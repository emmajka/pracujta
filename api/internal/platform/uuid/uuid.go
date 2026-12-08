package uuid

import (
	"fmt"

	gofrs "github.com/gofrs/uuid/v5"
)

// Generator creates UUIDs. Share one instance: UUIDs from a single generator
// are strictly increasing.
type Generator struct {
	gen *gofrs.Gen
}

func NewGenerator() *Generator {
	return &Generator{gen: gofrs.NewGen()}
}

// NewUUID returns a new UUID in its canonical string form.
func (g *Generator) NewUUID() (string, error) {
	id, err := g.gen.NewV7()
	if err != nil {
		return "", fmt.Errorf("new uuid: %w", err)
	}

	return id.String(), nil
}
