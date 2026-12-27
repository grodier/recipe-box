-include .env
export

# golangci-lint, pinned here and in CI.
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

.PHONY: help
help:
	@echo "Usage:"
	@sed -n 's/^##//p' Makefile | column -t -s ':' |  sed -e 's/^/ /'

## run: run the app (http://localhost:8080)
.PHONY: run
run: assets
	go run ./cmd/www

## build: build the app into bin/www
.PHONY: build
build: assets
	go build -o bin/www ./cmd/www

## test: run the Go and frontend tests
.PHONY: test
test: assets test/web
	go test ./...

## check: fast pre-push checks, seconds when warm: format, vet, lint, migrations, commit messages, cached Go tests, and the frontend's checks when its files changed; CI runs everything
.PHONY: check
check: check/go check/git web/node_modules/.checked

.PHONY: check/go
check/go: assets
	@out=$$(gofmt -l $$(git ls-files -co --exclude-standard '*.go')); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }
	go mod tidy -diff
	go vet ./...
	go tool staticcheck ./...
	$(GOLANGCI_LINT) run
	@if [ -n "$$RECIPEBOX_TEST_DB_DSN" ]; then go run ./cmd/www migrate -db-dsn "$$RECIPEBOX_TEST_DB_DSN"; \
	else echo "note: RECIPEBOX_TEST_DB_DSN is unset, so migrations aren't applied and database tests are skipped (CI runs them)"; fi
	go test ./...

# CI's migration and commit-message rules, against the origin/main this branch was last rebased on.
.PHONY: check/git
check/git:
	@dups=$$(ls migrations/*.sql | sed -E 's#^migrations/0*([0-9]+)_.*#\1#' | sort | uniq -d); \
	test -z "$$dups" || { echo "Migration version used twice: $$dups (the later one takes the next free number)"; exit 1; }
	@git rev-parse -q --verify origin/main >/dev/null || git fetch -q --no-tags origin main:refs/remotes/origin/main 2>/dev/null || true
	@if ! git merge-base origin/main HEAD >/dev/null 2>&1; then echo "note: no merge base with origin/main, so the migrations-on-main and commit-message checks are skipped"; exit 0; fi; \
	edited=$$(git diff --diff-filter=MDR --name-only origin/main...HEAD -- migrations/); \
	test -z "$$edited" || { echo "Migrations on main are never edited; add a new one: $$edited"; exit 1; }; \
	if git log --format=%B origin/main..HEAD | grep -nE 'claude\.ai/code/session_|^Claude-Session:'; then \
		echo "Commit messages link a Claude session; this repository is public. Reword them, e.g.:"; \
		echo "  git rebase origin/main --exec 'git log -1 --format=%B | grep -v \"^Claude-Session:\" | git commit --amend -q -F -'"; \
		exit 1; fi

# The frontend's checks, again only when one of its files changes (npm ci
# rewrites node_modules, so a fresh install checks again).
web/node_modules/.checked: $(wildcard $(shell git ls-files -co --exclude-standard web)) web/node_modules/.package-lock.json
	npm --prefix web run typecheck && npm --prefix web run format:check && npm --prefix web run lint && npm --prefix web test
	@touch $@

## test/db: run all tests, including database tests, against the local database
.PHONY: test/db
test/db: assets db/check
	RECIPEBOX_TEST_DB_DSN=$${RECIPEBOX_DB_DSN} go test -count=1 ./...

## screenshots: save a PNG of every page at 390px and 1280px wide into screenshots/, using the test database
.PHONY: screenshots
screenshots: screenshots/check-dsn build web/node_modules/.package-lock.json
	node web/scripts/screenshots.ts

.PHONY: screenshots/check-dsn
screenshots/check-dsn:
	@test -n "$$RECIPEBOX_TEST_DB_DSN" || { echo "Error: RECIPEBOX_TEST_DB_DSN is unset. Set it to a test database (see .env.example); screenshots sign up a sample account there."; exit 1; }

## test/web: run the frontend tests
.PHONY: test/web
test/web: web/node_modules/.package-lock.json
	npm --prefix web test

## docker/build: build the container image, tagged recipebox, with the current commit as its version
.PHONY: docker/build
docker/build:
	docker build --build-arg VERSION=$$(git rev-parse HEAD) -t recipebox .

## lint: check the project's conventions: golangci-lint for Go, oxlint for the frontend
.PHONY: lint
lint: assets web/node_modules/.package-lock.json
	$(GOLANGCI_LINT) run
	npm --prefix web run lint

## clean: delete the binary and the frontend build
.PHONY: clean
clean:
	rm -rf bin web/dist

# ==================================================================================== #
# DATABASE
# ==================================================================================== #

## db/start: start the database container, and the S3 server the storage test uses
.PHONY: db/start
db/start:
	docker compose up -d

## db/stop: stop the containers db/start started
.PHONY: db/stop
db/stop:
	docker compose down

## db/migrate: apply the migrations to the local database
.PHONY: db/migrate
db/migrate: assets db/check
	go run ./cmd/www migrate

.PHONY: db/check
db/check:
	@docker compose ps --status running | grep -q postgres || { echo "Error: the database isn't running. Run make db/start first."; exit 1; }

## db/psql: connect to the local database with psql
.PHONY: db/psql
db/psql: db/check
	psql $${RECIPEBOX_DB_DSN}

## db/migrations/new name=$$1: create a new migration
.PHONY: db/migrations/new
db/migrations/new:
	go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 -s -dir ./migrations create $${name} sql

# ==================================================================================== #
# FRONTEND
# ==================================================================================== #

# npm ci, again only when package-lock.json changes (npm writes this file).
web/node_modules/.package-lock.json: web/package-lock.json
	npm --prefix web ci

# The build, again only when its sources change, so an unchanged build is instant.
web/dist/.vite/manifest.json: $(shell find web/src -type f) web/vite.config.ts web/node_modules/.package-lock.json
	npm --prefix web run build

## assets: build the frontend into web/dist
.PHONY: assets
assets: web/dist/.vite/manifest.json

## assets/watch: rebuild the frontend on every change (restart go run to pick it up)
.PHONY: assets/watch
assets/watch: web/node_modules/.package-lock.json
	npm --prefix web run watch
