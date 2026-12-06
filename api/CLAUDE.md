# api: Go backend

Modular monolith. Every module must stay extractable into its own service.
Stack: Go (version in `go.mod`), `net/http`, PostgreSQL (proposed, not yet
confirmed).

## Module rules (per 0001)
- A module exposes a small public interface.
- Never import another module's internals, and never read or write another
  module's tables.
- Each module owns its tables and migrations (ideally its own Postgres schema).
- Cross-module effects go through interfaces or events.

## Structure (per 0003)
- Group code by module first. A module has three layers: `domain`
  (entities and rules, no I/O), `app` and `adapter`.
- `app` has three packages: `usecase` (use case implementations), `port/in`
  (inbound ports: interfaces the use cases implement) and `port/out`
  (outbound ports: interfaces the use cases need).
- Adapters either implement an outbound port (database, email, another
  module) or call an inbound port (HTTP). An adapter never imports `usecase`.
- Dependencies point inward: `domain` imports nothing, ports import
  `domain`, `usecase` imports ports and `domain`, adapters import ports and
  `domain`.
- A port needed by several use cases is defined once. Do not add a port
  before it is needed.
- Errors live in `domain` by default. Driven adapters translate outside
  errors (such as a database's "no rows") into domain errors, and driving
  adapters map domain errors to responses. An error that exists only for a
  port's contract may live in that port's package. This should be rare.
- Thin modules may stay flat (a single `app` package) and split into the
  structure above when their logic grows.
- One adapter package per technology or external dependency, such as
  `postgres`, `email` or `httpapi`. Never name a package `http`, because it
  clashes with `net/http`.
- A module keeps its layers under its own `internal/` folder. The package
  above it is the module's public face. The compiler then blocks imports of
  one module's layers by another module.
- Each module owns its HTTP routes. `cmd/server` mounts them and wires the
  modules together.
- Layer rules inside a module are not compiler-enforced. A linter for them
  is planned once the first module exists. Ask first.

## Shared code
- `internal/platform/<function>`: technical infrastructure only, such as
  database, config, logging and the HTTP server. No business rules. It never
  imports a module. Name packages by what they do, never `util`, `common`
  or `helpers`.
- Shared domain values: none until a second module truly needs the same one.
  Creating one needs the owner's approval. Keep it tiny and free of I/O.
- Never share another module's data through a shared package. The consuming
  module defines an outbound port. A small adapter in that module implements
  it by calling the other module's public face, which `cmd/server` passes in
  when it wires the modules.

## Design
- Keep it simple. Keep each module's public API minimal.
- No speculative abstractions inside a module. Interfaces at module
  boundaries are allowed, because they enable later extraction.
- Prefer immutable data: value types, no shared mutable state without a
  clear reason.

## Dependencies
- Do not add any library, framework, tool or Go dependency (including
  `go get`) without asking first. Prefer the standard library.

## Code documentation
- Comment only what needs more insight: non-obvious behavior, constraints,
  units, side effects or the reason for a choice. Do not comment every
  function, field or constant.
- A comment is at most 2 lines of at most 80 characters, in plain words.
- Start a doc comment with the name of the thing it describes.
- Comments mirror the code. When a change touches a commented element
  (function, method, type, field, constant), check its comment and update
  it if needed.

## Conventions
- Before saying work is done, run `go build ./...` and `go vet ./...` and
  show the output.
- Testing rules for this module are not defined yet. Ask before choosing a
  test approach.
- Do not document commands that do not exist yet. Add them when they exist.
