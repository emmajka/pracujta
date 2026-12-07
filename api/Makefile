# Module that owns the new migration. Override with MODULE=<module>.
MODULE ?= jobs

# Usage: make migration name=create_job_postings
.PHONY: migration
migration:
	@test -n "$${name}" || { echo "usage: make migration name=create_job_postings"; exit 1; }
	@printf '%s' "$${name}" | grep -Eq '^[a-z][a-z0-9_]*$$' || { echo "name must be snake_case: lowercase letters, digits and underscores"; exit 1; }
	@test -d "internal/$(MODULE)/migrations" || { echo "no such directory: internal/$(MODULE)/migrations"; exit 1; }
	@dir="internal/$(MODULE)/migrations"; \
	last=$$(ls "$$dir" | sed -n -E 's/^([0-9]+)_.*\.sql$$/\1/p' | sort -n | tail -n 1); \
	next=$$(printf '%s\n' "$$last" | awk '{printf "%05d", $$1 + 1}'); \
	file="$$dir/$${next}_$${name}.sql"; \
	test ! -e "$$file" || { echo "already exists: $$file"; exit 1; }; \
	printf -- '-- +goose Up\n' > "$$file"; \
	echo "created $$file"
