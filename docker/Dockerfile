# syntax=docker/dockerfile:1
#
# One Dockerfile for both services. Pick the service with --build-arg APP:
#   docker build -f docker/Dockerfile --build-arg APP=modbusmqtt -t modbusmqtt .
#   docker build -f docker/Dockerfile --build-arg APP=rtuserver  -t rtuserver  .
#
# Multi-arch: the build stage always runs on the build host and
# cross-compiles (no QEMU), so linux/amd64, linux/arm64 and linux/arm/v7
# images are cheap to produce:
#   docker buildx build --platform linux/amd64,linux/arm64 ...

ARG GO_VERSION=1.22

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
ARG APP
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev
WORKDIR /src/go
# Dependencies first, so they stay cached while the code changes.
COPY go/go.work go/go.work.sum ./
COPY go/pkg/go.mod ./pkg/
COPY go/src/modbusmqtt/go.mod go/src/modbusmqtt/go.sum ./src/modbusmqtt/
COPY go/src/rtuserver/go.mod go/src/rtuserver/go.sum ./src/rtuserver/
RUN --mount=type=cache,target=/go/pkg/mod go mod download -x 2>/dev/null || true
COPY go/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    test -n "${APP}" || { echo "set --build-arg APP=modbusmqtt|rtuserver"; exit 1; }; \
    GOARM="${TARGETVARIANT#v}" CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    go build -trimpath -ldflags="-s -w" -o /out/app ./src/${APP}

FROM alpine:3.20
ARG APP
ARG VERSION=dev
LABEL org.opencontainers.image.title="${APP}" \
      org.opencontainers.image.description="Modbus-InfluxDB-MQTT telemetry pipeline: ${APP}" \
      org.opencontainers.image.source="https://github.com/mtilocca/Modbus-InfluxDB-Mqtt-Telemetry-Pipeline" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}"
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 app \
 && mkdir -p /app/config /app/data \
 && chown -R app /app
WORKDIR /app
COPY --from=build /out/app /usr/local/bin/app
# Default register maps; mount your own over /app/data to replace them.
COPY data/segment1.csv /app/data/segment1.csv
USER app
# Config is mounted at /app/config/config.json (see deploy/docker/).
ENTRYPOINT ["/usr/local/bin/app"]
CMD ["-config", "/app/config/config.json"]
