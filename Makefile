.DEFAULT_GOAL := build
BINARY ?= $(notdir $(shell go list -m))
VERSION ?= dev
REVISION := $(shell git rev-parse --verify HEAD 2>/dev/null | cut -c1-7)
LDFLAGS := -X github.com/tobias-/paper-sprint/internal/cli.version=$(VERSION) -X github.com/tobias-/paper-sprint/internal/cli.revision=$(or $(REVISION),unknown)
.PHONY: build clean fmt-check lint test vet vuln check tools release

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o bin/$(BINARY) ./cmd/paper-sprint

clean:
	rm -rf bin dist

fmt-check:
	@files=$$(gofmt -l .) || exit 1; \
	if test -n "$$files"; then printf 'Run gofmt on:\n%s\n' "$$files"; exit 1; fi
	go mod tidy -diff

lint:
	golangci-lint run ./...

test:
	go test -race -cover ./...

vet:
	go vet ./...

vuln:
	govulncheck ./...

check: fmt-check vet lint test build vuln

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
	go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

release:
	bash .github/scripts/release.sh "$(BINARY)" "$(VERSION)" "$(REVISION)"
