# HTTP

- Scope: api

How to write handlers, routes and middleware in `api/`. The short rules are
in `api/CLAUDE.md` and the decision is 0004.

## Routing
- Route with chi v5. Handlers are plain `http.Handler`s.
- `cmd/server` creates the router in `routes.go`, registers each handler
  under its method and path, and starts the server. All paths start with
  `/api/v1`.
- A module's public face returns its handlers as a struct of
  `http.HandlerFunc` fields. chi stays out of its public API. A handler
  reads path parameters with `r.PathValue`, and its doc comment names them,
  because the path is defined in `cmd/server`.

## Files in the `rest` package
- `handler.go` holds the one `Handler` type and its constructor.
- Each endpoint has `<endpoint>.go`, with its method, `<endpoint>_request.go`,
  with its request types and their mapping, and `<endpoint>_response.go`, with
  its response types and their mapping. Never use a request type in a response
  or the other way round.
- Handlers write JSON, 422 and body errors with `platform/httpresponse`.
  Helpers that only the endpoints of one module share stay in `response.go`.

## Server and middleware
- `platform/httpserver` builds the server and runs it with graceful
  shutdown.
- Middleware for every route lives in `platform/httpserver/middleware`.
- Middleware that applies to a single endpoint lives there too, and
  `cmd/server` applies it when the route is registered, such as
  `api.With(...)`. Handlers contain only handler logic.

## Status codes
- Malformed requests return 400, a body over the limit 413, and a broken
  domain rule 422 with a list of `{field, code}`.
- `errs.ErrUnavailable` returns 503, because nothing was saved.
- A deadline returns 504, and the outcome is unknown.
- Any other error returns 500.

## API contract
No OpenAPI tooling yet. Huma on chi is planned once contract tests or the
frontend need an API contract.
