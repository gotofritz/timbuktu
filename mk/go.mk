# Shared by every Go repository. Managed by frip: change it only when
# every repository should get the change, then run `frip adopt make go --pr`. A
# repository's own targets go in its Makefile.
#
# Settings, given in the Makefile above the include line:
#   BIN           the binary's name (needed by build and install)
#   CMD           its package, ./cmd/$(BIN) unless set
#   VERSION_VAR   the variable that holds the version, internal/cli.version
#                 in the module unless set
#   COVERAGE_MIN  the lowest coverage test-cov accepts, in percent

.PHONY: build install test test-verbose test-race test-cov coverage-html lint lint-install vet fmt tidy clean \
	 audit qa release release-snapshot release-patch release-minor release-major _bump

BIN ?= $(error BIN is not set: give the binary's name in the Makefile, above "include mk/go.mk")
CMD ?= ./cmd/$(BIN)
COVERAGE_MIN ?= 85

# Version derived from git (matches the tag goreleaser stamps at release time).
# Falls back to "dev" outside a git checkout.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
VERSION_VAR ?= $(shell awk '/^module / {print $$2}' go.mod)/internal/cli.version
LDFLAGS = -X $(VERSION_VAR)=$(VERSION)

# golangci-lint is installed into $GOPATH/bin by mk/go/install-golangci-lint.sh
# (built with the module's Go toolchain). Call it by absolute path so `make lint`
# works even when $GOPATH/bin is not on PATH.
GOLANGCI_LINT := $(shell go env GOPATH)/bin/golangci-lint

build: ## Build the binary into bin/
	mkdir -p bin && go build -ldflags "$(LDFLAGS)" -o bin/$(BIN) $(CMD)

# `go install` would name the binary after its folder, or after the module when
# CMD is the root package; this uses BIN, in the same place.
install: ## Install the binary to $GOPATH/bin
	@dir="$$(go env GOBIN)"; dir="$${dir:-$$(go env GOPATH)/bin}"; mkdir -p "$$dir"; \
	echo "installing $$dir/$(BIN)"; \
	go build -ldflags "$(LDFLAGS)" -o "$$dir/$(BIN)" $(CMD)

# Extra go test arguments, e.g. make test ARGS="./internal/cli -run TestRoot -v"
ARGS ?= ./...

test: ## Run all tests (narrow with ARGS="<package> -run <name>")
	go test -count=1 $(ARGS)

test-verbose: ## Run all tests with per-test output (-v)
	go test ./... -v -count=1

# CI runs this target too, so the local and CI gates cannot drift.
test-cov: ## Run all tests and fail under COVERAGE_MIN, in total or in a package
	@COVERAGE_MIN=$(COVERAGE_MIN) bash mk/go/check-coverage.sh

coverage-html: ## Open HTML coverage report
	go test ./... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out

test-race: ## Run tests with the race detector
	go test -race ./... -count=1

fmt: ## Format all Go files
	gofmt -w .

vet: ## Run go vet
	go vet ./...

lint-install: ## Install the pinned golangci-lint (built with the module's Go toolchain)
	@bash mk/go/install-golangci-lint.sh

# Lint with the Go version in go.mod, the one the linter was built with: it
# cannot read the standard library of a newer local Go.
lint: lint-install ## Run golangci-lint (auto-installs the pinned version first)
	GOTOOLCHAIN=go$$(awk '/^go / {print $$2}' go.mod) $(GOLANGCI_LINT) run ./...

tidy: ## Tidy go.mod and go.sum
	go mod tidy

clean: ## Remove built binaries
	rm -rf bin/

# Not part of qa: its answer changes when a vulnerability is published.
audit: ## Check the dependencies for known vulnerabilities the code calls (needs jq)
	@bash mk/go/audit.sh

# No recipe here, so a repository can add its own checks: `qa: scenarios`.
qa: lint build test-cov ## Everything that must pass before a PR; changes no file

# Cut a release from an already-pushed tag (CI does this automatically on tag
# push; run manually only for a local/off-CI release). Requires goreleaser and
# GITHUB_TOKEN in env.
release: ## Run goreleaser against an already-pushed tag (normally CI does this)
	goreleaser release --clean

# Dry-run the release locally: builds all archives into dist/ without tagging,
# pushing, or publishing. Use to sanity-check the goreleaser config.
release-snapshot: ## Dry-run a release locally into dist/ (no tag, no push)
	goreleaser release --snapshot --clean

# Latest semver tag (v-prefixed), or v0.0.0 if none exists yet.
LATEST_TAG := $(shell git describe --tags --abbrev=0 --match='v[0-9]*' 2>/dev/null || echo v0.0.0)

# Tag the next version and push it, which triggers the Release workflow.
# Usage: make release-patch | release-minor | release-major
release-patch: ## Bump patch (v0.1.0 -> v0.1.1) and push tag
	@$(MAKE) --no-print-directory _bump BUMP=patch
release-minor: ## Bump minor (v0.1.1 -> v0.2.0) and push tag
	@$(MAKE) --no-print-directory _bump BUMP=minor
release-major: ## Bump major (v0.2.0 -> v1.0.0) and push tag
	@$(MAKE) --no-print-directory _bump BUMP=major

# Internal: compute the next tag from LATEST_TAG + BUMP, then tag and push it.
_bump:
	@if [ -n "$$(git status --porcelain)" ]; then \
	  echo "working tree is dirty — commit or stash before releasing"; exit 1; fi
	@branch=$$(git rev-parse --abbrev-ref HEAD); \
	if [ "$$branch" != "main" ]; then \
	  echo "releases must be cut from main (on '$$branch')"; exit 1; fi
	@cur='$(LATEST_TAG)'; v=$${cur#v}; \
	case "$$v" in \
	  [0-9]*.[0-9]*.[0-9]*) ;; \
	  *) echo "cannot parse latest tag '$$cur' as vMAJOR.MINOR.PATCH"; exit 1;; \
	esac; \
	major=$$(echo "$$v" | cut -d. -f1); \
	minor=$$(echo "$$v" | cut -d. -f2); \
	patch=$$(echo "$$v" | cut -d. -f3); \
	case "$(BUMP)" in \
	  major) major=$$((major+1)); minor=0; patch=0;; \
	  minor) minor=$$((minor+1)); patch=0;; \
	  patch) patch=$$((patch+1));; \
	  *) echo "BUMP must be patch|minor|major"; exit 1;; \
	esac; \
	next="v$$major.$$minor.$$patch"; \
	echo "Current: $$cur  ->  Next: $$next"; \
	printf "Tag and push %s? [y/N] " "$$next"; read ans; \
	[ "$$ans" = "y" ] || { echo "aborted"; exit 1; }; \
	git tag -a "$$next" -m "Release $$next" && \
	git push origin "$$next" && \
	echo "Pushed $$next — the Release workflow will build and publish it."
