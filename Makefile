BIN := bin/clanker

.PHONY: lint fmt test build snapshot

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

test:
	go test -race ./...

build:
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/clanker

snapshot:
	goreleaser release --snapshot --clean
