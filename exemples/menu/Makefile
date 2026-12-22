# Le service du menu (chapitre VII.7).
CONTAINER_USER := $(if $(shell docker --version 2>/dev/null | grep -i podman),--userns=keep-id) --user $(shell id -u):$(shell id -g)
SQLC_IMAGE := docker.io/sqlc/sqlc:1.31.1
LINT_IMAGE := docker.io/golangci/golangci-lint:v2.15.0

.PHONY: generate openapi test lint

## generate : régénère internal/postgres/db à partir des migrations et des requêtes
generate:
	docker run --rm --volume "$(CURDIR):/src" --workdir /src $(CONTAINER_USER) $(SQLC_IMAGE) generate

## openapi : régénère le contrat api/openapi.yaml à partir du code
openapi:
	UPDATE_OPENAPI=1 go test -count=1 -run TestOpenAPISpec ./internal/httpapi

## test : les tests, PostgreSQL compris (Testcontainers)
test:
	go test -count=1 ./...

## lint : golangci-lint, dans un conteneur
lint:
	docker run --rm -v "$(CURDIR)":/src:Z -w /src -e GOWORK=off -e GOFLAGS=-buildvcs=false $(LINT_IMAGE) golangci-lint run ./...
