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

# コードから構造（エンドポイントごとの能力と DB 操作など）を抽出する。PR ではこのファイルの差分を確認する
.PHONY: structure
structure:
	@mkdir -p docs
	go run ./tools/structure . > docs/structure.md.tmp && mv docs/structure.md.tmp docs/structure.md || (rm -f docs/structure.md.tmp; exit 1)

.PHONY: ent-generate
ent-generate:
	go generate ./internal/infra/ent/...

.PHONY: atlas-diff atlas-apply
atlas-diff:
	atlas migrate diff --env local

atlas-apply:
	atlas migrate apply --env local

# PR前に、ツールで判定できるものをまとめて確かめる。ent の生成とマイグレーションの比較はコミット済みの状態が前提
BASE ?= main
MIGRATIONS_DIR := internal/infra/ent/migrate/migrations

.PHONY: check
check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt の差分があります:"; gofmt -l .; exit 1)
	@# ent の生成は go run -mod=mod で ent コマンドの依存を go.sum に足すが、tidy 済みの go.sum には不要なので元に戻す
	@cp go.sum go.sum.bak; $(MAKE) --no-print-directory ent-generate; status=$$?; mv go.sum.bak go.sum; exit $$status
	@test -z "$$(git status --porcelain -- internal/infra/ent)" || (echo "ent の生成物が schema と一致しません:"; git status --porcelain -- internal/infra/ent; exit 1)
	@test -z "$$(git diff --name-only --diff-filter=MDR $(BASE)...HEAD -- $(MIGRATIONS_DIR) ':!$(MIGRATIONS_DIR)/atlas.sum')" || (echo "既存のマイグレーションファイルが変更されています:"; git diff --name-status --diff-filter=MDR $(BASE)...HEAD -- $(MIGRATIONS_DIR) ':!$(MIGRATIONS_DIR)/atlas.sum'; exit 1)
	@atlas migrate validate --env local
	@echo "check: OK"
