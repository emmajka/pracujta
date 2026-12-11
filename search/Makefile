.PHONY: run test check

run:
	cargo run

test:
	cargo test

# The checks that must pass before work is done. It stops at the first failure.
check:
	cargo fmt --check
	cargo clippy --all-targets -- -D warnings
	cargo test
