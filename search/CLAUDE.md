# Search service

A spike in Rust, not a decision. Whether search is a separate service, and
whether it is written in Rust, is open (backlog entry 44). Nothing is built
yet except a hello world.

## Read first
- `docs/design/search-service-contract.md`: the API this service must keep.
- `docs/research/search.md`: how competitors search, engine facts, speed and
  caching rules.
- `docs/ideas/rust-search-service-with-colocated-engine.md`: why Rust is on
  trial, and the questions the spike must answer.

## Rules
- Edit only `search/`. Propose changes to `docs/` and `api/` in your report.
- Never edit the contract. If it cannot meet a need, stop and report.
- Ask before adding a crate (`cargo add`, or a dependency in `Cargo.toml`)
  and before using Docker or a database.
- A speed claim comes with the measurement: the command, the data size and the
  numbers. Without one it is an estimate, and says so.
- There is no Rust coding guide yet. The first design step proposes one.

## Before saying done
From `search/`, run `make check` and show the output. It runs:
- `cargo fmt --check`
- `cargo clippy --all-targets -- -D warnings`
- `cargo test`

`make run` starts the program and `make test` runs the tests.
