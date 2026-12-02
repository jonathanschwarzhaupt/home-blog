include .envrc

.PHONY: help
help: ## print this help message
	@echo 'Usage:'
	@echo
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_\/-]+:.*##/ {printf "  %-30s %s\n", $$1, substr($$0, index($$0, "##")+3)}' $(MAKEFILE_LIST) | sort

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

run/blog: addr ?= :8080
run/blog: features ?=
run/blog-admin: addr ?= :4001

.PHONY: run/blog
run/blog: templ/generate ## run blog (public mode by default; e.g. make run/blog features=admin addr=:4001)
	go run ./cmd/blog -db-dsn=${BLOG_DB_DSN} -addr=${addr} -features=${features}

.PHONY: run/blog-admin
run/blog-admin: templ/generate ## run blog in admin mode (shortcut for run/blog features=admin addr=:4001; override port: make run/blog-admin addr=:4002)
	go run ./cmd/blog -db-dsn=${BLOG_DB_DSN} -addr=${addr} -features=admin

.PHONY: dev/blog
dev/blog: ## run blog in public mode with hot reload (air)
	mise exec -- air -c .air.blog.toml

.PHONY: dev/blog-admin
dev/blog-admin: ## run blog in admin mode with hot reload (air)
	mise exec -- air -c .air.blog-admin.toml

.PHONY: db/migrations/up
db/migrations/up: confirm ## apply all up migrations
	go run ./cmd/migrate -db-dsn=${BLOG_DB_DSN} up

.PHONY: db/migrations/down
db/migrations/down: confirm ## revert the most recently applied migration (goose down reverts one step, not all)
	go run ./cmd/migrate -db-dsn=${BLOG_DB_DSN} down

.PHONY: db/migrations/status
db/migrations/status: ## show migration status
	go run ./cmd/migrate -db-dsn=${BLOG_DB_DSN} status

.PHONY: sqlc/generate
sqlc/generate: ## regenerate internal/database from sql/queries + sql/schema
	go tool sqlc generate

.PHONY: templ/generate
templ/generate: ## regenerate _templ.go files from ui/templ/**/*.templ
	go tool templ generate

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

.PHONY: audit
audit: templ/generate ## run quality control checks
	go mod tidy -diff
	go mod verify
	go vet ./...
	go tool staticcheck ./...
	go test -race -vet=off ./...

.PHONY: tidy
tidy: ## tidy modfiles and format .go files
	go mod tidy
	go fix ./...
	go fmt ./...

# ==================================================================================== #
# BUILD
# ==================================================================================== #

# version comes from runtime/debug.ReadBuildInfo (internal/vcs.Version()), not ldflags -X
linker_flags = '-s'

.PHONY: build/blog
build/blog: templ/generate ## build the blog binary (runs in either mode via -features)
	go build -ldflags=${linker_flags} -o=./bin/blog ./cmd/blog

.PHONY: build/migrate
build/migrate: ## build the migrate binary (used as the Kubernetes init container image)
	go build -ldflags=${linker_flags} -o=./bin/migrate ./cmd/migrate
