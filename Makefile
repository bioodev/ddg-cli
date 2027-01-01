# Tareas de desarrollo de ddg-cli. Requiere Go 1.26+.
BIN     := bin/ddg-cli
PKG     := github.com/bioodev/ddg-cli
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X $(PKG)/internal/cli.buildVersion=$(VERSION)

.PHONY: all build test race cover lint vuln fmt shellcheck clean

all: lint test build

build: ## Compila bin/ddg-cli
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) .

test: ## Pruebas offline
	go test -count=1 ./...

race: ## Pruebas con detector de carreras
	go test -race -count=1 ./...

cover: ## Cobertura por paquete y reporte en coverage.out
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

lint: ## go vet y gofmt
	go vet ./...
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: archivos sin formato"; exit 1; }

vuln: ## Vulnerabilidades conocidas (módulos y biblioteca estándar)
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

fmt: ## Formatea el código
	gofmt -w .

shellcheck: ## Revisa install.sh
	shellcheck install.sh

clean:
	rm -rf bin dist coverage.out
