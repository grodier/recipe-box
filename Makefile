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

## check: fast pre-push checks, seconds when warm: format, vet, lint, commit messages, cached Go tests, and the frontend's checks when its files changed; CI runs everything
.PHONY: check
check: check/go check/git web/node_modules/.checked

.PHONY: check/go
check/go: assets
	@out=$$(gofmt -l $$(git ls-files -co --exclude-standard '*.go')); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }
	go mod tidy -diff
	go vet ./...
	go tool staticcheck ./...
	$(GOLANGCI_LINT) run
	go test ./...

# CI's commit-message rule, against the origin/main this branch was last rebased on.
.PHONY: check/git
check/git:
	@git rev-parse -q --verify origin/main >/dev/null || git fetch -q --no-tags origin main:refs/remotes/origin/main 2>/dev/null || true
	@if ! git merge-base origin/main HEAD >/dev/null 2>&1; then echo "note: no merge base with origin/main, so the commit-message check is skipped"; exit 0; fi; \
	if git log --format=%B origin/main..HEAD | grep -nE 'claude\.ai/code/session_|^Claude-Session:'; then \
		echo "Commit messages link a Claude session; this repository is public. Reword them, e.g.:"; \
		echo "  git rebase origin/main --exec 'git log -1 --format=%B | grep -v \"^Claude-Session:\" | git commit --amend -q -F -'"; \
		exit 1; fi

# The frontend's checks, again only when one of its files changes (npm ci
# rewrites node_modules, so a fresh install checks again).
web/node_modules/.checked: $(wildcard $(shell git ls-files -co --exclude-standard web)) web/node_modules/.package-lock.json
	npm --prefix web run typecheck && npm --prefix web run format:check && npm --prefix web run lint && npm --prefix web test
	@touch $@

## test/web: run the frontend tests
.PHONY: test/web
test/web: web/node_modules/.package-lock.json
	npm --prefix web test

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
