# syntax=docker/dockerfile:1

# 1. Build the React app. Its output is the same on every CPU type.
FROM --platform=$BUILDPLATFORM oven/bun:1.5-alpine AS web
WORKDIR /web
# Dependencies first, so they stay cached until the lockfile changes.
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN bun run build

# 2. Build a static Go binary.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY *.go ./
COPY gox/ gox/
COPY units/ units/
COPY hub/ hub/
ARG TARGETOS TARGETARCH
# CGO off: no C library needed. -s -w and -trimpath make the binary smaller.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/speedtest .

# 3. Only what is needed to run.
FROM scratch
# Root certificates, for HTTPS calls to speedtest.net.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
WORKDIR /app
COPY --from=build /out/speedtest ./
COPY --from=web /web/dist web/dist
# Run as an unprivileged user.
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/app/speedtest"]
CMD ["-addr", "0.0.0.0:8080"]
