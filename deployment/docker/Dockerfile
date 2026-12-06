# Build from the repository root:
#   docker build -f deployment/docker/Dockerfile .
# The root .dockerignore keeps .git, .env and local volumes out of the context.

# ---------- Stage 1: build ----------
FROM golang:1.25-alpine AS builder

# The module proxy; override where the default is not reachable:
#   docker build --build-arg GOPROXY=https://goproxy.io,direct ...
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY} CGO_ENABLED=0

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# timetzdata embeds the zone database, so APP_TIMEZONE works without tzdata in
# the runtime image.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/app ./cmd/server

# ---------- Stage 2: run ----------
# alpine already carries the CA bundle and busybox wget (for the healthcheck).
FROM alpine:3.22

RUN addgroup -S app && adduser -S app -G app
WORKDIR /app

COPY --from=builder /out/app ./app
# read relative to the working directory at start-up
COPY migrations ./migrations
COPY public ./public

USER app:app
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${APP_PORT:-8080}/api/healthz" || exit 1
ENTRYPOINT ["./app"]
