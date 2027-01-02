# syntax=docker/dockerfile:1

# Build context is the repository root, so the web app is reachable:
#   docker build -f server/Dockerfile .

FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    corepack pnpm install --frozen-lockfile
COPY web/ ./
RUN corepack pnpm build

# The build stage runs on the builder's own architecture and cross-compiles,
# so a multi-platform image needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src

COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY server/ ./
# The SPA is embedded into the binary, so the final image carries no assets.
COPY --from=web /web/dist ./internal/web/dist

ARG TARGETOS TARGETARCH
ARG APP_VERSION=dev
ARG APP_COMMIT=
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath \
      -ldflags="-s -w -X 'eventin/internal/lib/buildinfo.Version=${APP_VERSION:-dev}' -X 'eventin/internal/lib/buildinfo.Commit=${APP_COMMIT}'" \
      -o /out/ ./cmd/api ./cmd/migrate && \
    mkdir -p /out/uploads

# Static image with CA certificates and tzdata, no shell, running as nonroot.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=build /out/api /out/migrate ./
# Ensure fresh named volumes mounted at /app/uploads inherit nonroot ownership.
COPY --from=build --chown=65532:65532 /out/uploads /app/uploads

EXPOSE 8080
ENTRYPOINT ["/app/api"]
