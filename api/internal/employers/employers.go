package employers

import (
	"net/http"

	"pracujta/internal/employers/internal/adapter/in/rest"
	"pracujta/internal/employers/internal/adapter/out/postgres"
	"pracujta/internal/employers/internal/app/usecase"
	"pracujta/internal/employers/internal/port/out"
	"pracujta/internal/platform/pg"
)

// Module holds the endpoints, which cmd/server registers under their paths,
// and the Bridge for other modules.
type Module struct {
	RegisterEmployer http.HandlerFunc
	Bridge           *Bridge
}

func NewModule(db *pg.DB, uuidGen out.UUIDGenerator, publicIDGen out.PublicIDGenerator) Module {
	employerRepo := postgres.NewEmployerRepo(db)
	registerEmployer := usecase.NewRegisterEmployer(employerRepo, uuidGen, publicIDGen)
	handler := rest.NewHandler(registerEmployer)

	return Module{
		RegisterEmployer: handler.RegisterEmployer,
		Bridge:           newBridge(employerRepo),
	}
}
