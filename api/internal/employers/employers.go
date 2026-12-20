package employers

import (
	"net/http"

	"pracujta/internal/employers/internal/adapter/in/rest"
	"pracujta/internal/employers/internal/adapter/out/postgres"
	"pracujta/internal/employers/internal/app/usecase"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/pg"
)

// Handlers are the module's endpoints. cmd/server registers each one under
// its method and path.
type Handlers struct {
	RegisterEmployer http.HandlerFunc
}

func NewHandlers(db *pg.DB, uuidGen out.UUIDGenerator, publicIDGen out.PublicIDGenerator) Handlers {
	employerRepo := postgres.NewEmployerRepo(db)
	registerEmployer := usecase.NewRegisterEmployer(employerRepo, uuidGen, publicIDGen)
	handler := rest.NewHandler(registerEmployer)

	return Handlers{RegisterEmployer: handler.RegisterEmployer}
}
