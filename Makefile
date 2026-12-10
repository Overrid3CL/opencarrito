.PHONY: dev dev-web build run test migrate lint lint-web lint-all seed seed-tenant-demo seed-shop-demo e2e-shop feature onboard-tenant platform-admin

dev-web:
	cd web && bun dev

dev:
	@echo "Run API: go run ./cmd/api"
	@echo "Run Vite: make dev-web"

build:
	bun run build:packages
	cd web && bun run build
	go build -o bin/api ./cmd/api

run: build
	go run ./cmd/api

test:
	go test ./...

migrate:
	go run ./cmd/migrate

dev-air:
	air

lint:
	golangci-lint run

lint-web:
	cd web && bun run lint

lint-all: lint lint-web

seed-tenant-demo:
	go run ./cmd/seed-tenant-demo

seed-shop-demo:
	go run ./cmd/seed-shop-demo

e2e-shop:
	cd examples/astro-basic && bun run e2e

seed: seed-tenant-demo

onboard-tenant:
	go run ./cmd/onboard-tenant $(ARGS)

# Rol de plataforma (panel /admin): make platform-admin ARGS="grant --email=ops@example.com"
# (también revoke y list). Ver docs/admin-plataforma.md.
platform-admin:
	go run ./cmd/platform-admin $(ARGS)

feature:
	@test -n "$(NAME)" || (echo "usage: make feature NAME=myfeature" && exit 1)
	go run ./cmd/scaffold $(NAME)
