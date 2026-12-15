BIN := bin/clanker
# Read from git here: in a worktree inside the main checkout Go stamps the commit of the main checkout.
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null)
COMMIT = $(shell git rev-parse --short HEAD 2>/dev/null)
DATE = $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
# The browser the e2e tests drive, the same one here and in CI.
CHROME_VERSION := 159.0.8154.59

.PHONY: lint fmt test e2e build snapshot evals

node_modules: package-lock.json
	@command -v npm >/dev/null 2>&1 || { echo "Node is required for the frontend checks"; exit 1; }
	npm ci
	@touch node_modules

lint: node_modules
	golangci-lint run
	npm run lint

fmt: node_modules
	golangci-lint fmt
	npm run fmt

test: node_modules
	go test -race ./...
	npm test

# Drives the built binary in a real headless Chrome. Set E2E_SHOTS to a folder to keep screenshots.
e2e: node_modules build
	chrome="$$(npx browsers install chrome@$(CHROME_VERSION) --path e2e/.chrome --format '{{path}}')" && \
		CHROME="$$chrome" npm run e2e

build:
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)" -o $(BIN) ./cmd/clanker

snapshot:
	goreleaser release --snapshot --clean

# Calls a model and costs money: run by hand, never in CI. CASE=<glob> runs some of them.
evals: build
	PATH="$(CURDIR)/bin:$$PATH" claude plugin eval . --scaffold --trust-plugin --ablation none --runs $(or $(RUNS),1) -j 4 \
		--model sonnet --max-cost-usd 5 --no-publish --case "$(or $(CASE),*)" --allow-tools Write Edit
