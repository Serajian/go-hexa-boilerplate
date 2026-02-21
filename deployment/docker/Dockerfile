# ---------- Stage 1: Builder ----------
FROM golang:1.25-alpine AS builder

LABEL author="MOHSEN_SERAJIAN"

WORKDIR /app

# Install Git (needed for go mod download)
RUN apk add --no-cache git ca-certificates

# Use a proxy (your network can reach these) and fallback to direct
ENV GOPROXY=https://goproxy.cn,https://goproxy.io,direct
ENV GOSUMDB=off

# Copy Go module files and download deps
COPY go.mod go.sum ./
RUN go mod download

# Copy full source
COPY . .

# Build binary (static build for Distroless)
RUN CGO_ENABLED=0 go build -o app -ldflags="-s -w" ./main.go


# ---------- Stage 2: Runtime ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget
RUN addgroup -S nonroot && adduser -S nonroot -G nonroot

WORKDIR /app
COPY --from=builder /app/app ./app
COPY --from=builder /app/infrastructure/database/migrations ./infrastructure/database/migrations
COPY --from=builder /app/public ./public

USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["./app"]