BINARY  := sailcast
MODULE  := github.com/geomark27/sailcast
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X $(MODULE)/internal/build.Version=$(VERSION)"
DIST    := dist

.PHONY: help build build-all clean run lint tidy release release-minor release-major

# ── General ──────────────────────────────────────────────────────────────────

help: ## Muestra los comandos disponibles
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Compila para el OS actual
	go build $(LDFLAGS) -o $(BINARY) .
	@echo "Binario: ./$(BINARY)  ($(VERSION))"

build-all: clean ## Compila para todas las plataformas → dist/
	@mkdir -p $(DIST)
	@echo "Compilando $(VERSION)..."
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/sailcast-linux-amd64   .
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/sailcast-linux-arm64   .
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/sailcast-darwin-amd64  .
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o $(DIST)/sailcast-darwin-arm64  .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST)/sailcast-windows-amd64.exe .
	@echo ""
	@ls -lh $(DIST)/

clean: ## Elimina binarios compilados
	rm -rf $(DIST) $(BINARY)

run: ## Ejecuta sin compilar: make run ARGS='collect --days 7'
	go run . $(ARGS)

lint: ## Formatea y analiza el código
	go fmt ./...
	go vet ./...

tidy: ## Actualiza dependencias
	go mod tidy

# ── Release ──────────────────────────────────────────────────────────────────
# Uso:
#   make release        → v1.0.0 → v1.0.1  (bug fix)
#   make release-minor  → v1.0.0 → v1.1.0  (feature nueva)
#   make release-major  → v1.0.0 → v2.0.0  (breaking change)

_release:
	@git diff --quiet HEAD 2>/dev/null || (echo "Hay cambios sin commitear. Haz commit primero." && exit 1)
	@NEW_TAG=$$(bash -c '\
		CURRENT=$$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0"); \
		MAJOR=$$(echo $$CURRENT | cut -d. -f1 | tr -d v); \
		MINOR=$$(echo $$CURRENT | cut -d. -f2); \
		PATCH=$$(echo $$CURRENT | cut -d. -f3); \
		case "$(BUMP)" in \
			patch) echo "v$$MAJOR.$$MINOR.$$((PATCH+1))";; \
			minor) echo "v$$MAJOR.$$((MINOR+1)).0";; \
			major) echo "v$$((MAJOR+1)).0.0";; \
		esac'); \
	echo "Creando tag $$NEW_TAG..."; \
	git tag -a $$NEW_TAG -m "Release $$NEW_TAG"; \
	git push origin $$NEW_TAG; \
	echo ""; \
	echo "Tag $$NEW_TAG publicado. GitHub Actions compilará y publicará los binarios."

release: ## Bump patch (v1.0.1) + tag + push
	@$(MAKE) _release BUMP=patch

release-minor: ## Bump minor (v1.1.0) + tag + push
	@$(MAKE) _release BUMP=minor

release-major: ## Bump major (v2.0.0) + tag + push
	@$(MAKE) _release BUMP=major
