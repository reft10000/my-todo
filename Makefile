include .env
export

.PHONY: run build test lint fmt clean tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-v:
	go test -v ./...

# バージョンを上げたときに再インストールされるよう、バイナリ名にバージョンを含める
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)

$(GOLANGCI_LINT):
	GOBIN=$(CURDIR)/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	mv bin/golangci-lint $(GOLANGCI_LINT)

lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin/

tidy:
	go mod tidy

.PHONY: ent-generate
ent-generate:
	go generate ./internal/infra/ent/...

.PHONY: atlas-diff atlas-apply
atlas-diff:
	atlas migrate diff --env local

atlas-apply:
	atlas migrate apply --env local
