# fusion-orm — development tasks
#
# Go library targets run from the repo root; docs targets shell into
# docs-site/ and use Bun (https://bun.sh). `make help` lists everything.

SHELL := /bin/sh
DOCS_DIR := docs-site

.DEFAULT_GOAL := help
.PHONY: help test test-race vet lint bench golden build docs-install docs-dev \
        docs-build docs-start docs-check docs-clean check all clean

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ \
		{ printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# --- Go library -------------------------------------------------------------

test: ## Run the full Go test suite
	go test ./...

test-race: ## Run the test suite under the race detector
	go test -race ./...

vet: ## Static analysis
	go vet ./...

lint: ## golangci-lint (install: https://golangci-lint.run)
	golangci-lint run

golden: ## Golden SQL checks for both dialects
	go test ./clause/... -run TestGolden

bench: ## Run benchmarks with allocation counts
	go test -run '^$$' -bench . -benchmem ./...

build: ## Compile sanity check
	go build ./...

# --- Documentation site (docs-site/, Bun) -----------------------------------

docs-install: ## Install docs-site dependencies
	cd $(DOCS_DIR) && bun install

docs-dev: ## Docs dev server at http://localhost:3000/docs
	cd $(DOCS_DIR) && bun run dev

docs-build: ## Production build of the docs site
	cd $(DOCS_DIR) && bun run build

docs-start: ## Serve the production build
	cd $(DOCS_DIR) && bun run start

docs-check: ## Docs gates: types, internal links, API drift guard
	cd $(DOCS_DIR) && bun run check

docs-clean: ## Remove docs build artifacts
	cd $(DOCS_DIR) && rm -rf .next .source out

# --- Combined ---------------------------------------------------------------

check: test vet golden docs-check ## Everything CI runs, plus docs gates

all: check docs-build ## check + docs production build

clean: docs-clean ## Remove build artifacts
	go clean ./...
