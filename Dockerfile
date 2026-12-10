# Frontend: Vite + React + Inertia → static/build/
FROM oven/bun:1.3.11-slim AS web

WORKDIR /app/web

COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile

COPY web/ ./
RUN bun run build

# Paquetes JS: widget → static/widget/
WORKDIR /app

COPY package.json bun.lock ./
COPY packages/ ./packages/
# El workspace raíz incluye examples/*; hace falta el package.json para
# que bun install --frozen-lockfile coincida con bun.lock.
COPY examples/astro-basic/package.json ./examples/astro-basic/package.json

RUN bun install --frozen-lockfile && bun run build:packages

# Go API + migrate
FROM golang:1.26 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web /app/static/build ./static/build
COPY --from=web /app/static/widget ./static/widget

RUN CGO_ENABLED=0 go build -o /api ./cmd/api \
	&& CGO_ENABLED=0 go build -o /migrate ./cmd/migrate \
	&& CGO_ENABLED=0 go build -o /seed-tenant-demo ./cmd/seed-tenant-demo \
	&& CGO_ENABLED=0 go build -o /platform-admin ./cmd/platform-admin

# Runtime (alpine for HEALTHCHECK wget)
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=build /api /api
COPY --from=build /migrate /migrate
COPY --from=build /seed-tenant-demo /seed-tenant-demo
COPY --from=build /platform-admin /platform-admin
COPY --from=build /app/go.mod ./go.mod
COPY --from=build /app/static ./static

RUN mkdir -p /app/data/uploads/avatars && chown -R nobody:nobody /app/data

EXPOSE 8080

ENV PORT=8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
	CMD /bin/sh -c 'wget -q -O /dev/null http://127.0.0.1:${PORT:-8080}/health || exit 1'

USER nobody

ENTRYPOINT ["/api"]
