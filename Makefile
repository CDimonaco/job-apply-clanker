BIN := bin/clanker

.PHONY: lint fmt test build snapshot evals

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

build:
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/clanker

snapshot:
	goreleaser release --snapshot --clean

# Calls a model and costs money: run by hand, never in CI. CASE=<glob> runs some of them.
evals: build
	PATH="$(CURDIR)/bin:$$PATH" claude plugin eval . --scaffold --trust-plugin --ablation none --runs $(or $(RUNS),1) -j 4 \
		--model sonnet --max-cost-usd 5 --no-publish --case "$(or $(CASE),*)" --allow-tools Write Edit
