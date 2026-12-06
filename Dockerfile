# syntax=docker/dockerfile:1
#
# Build locally with:
#   docker build -t kubeassistant:dev .

ARG GO_VERSION=1.27

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-trixie AS build

# Runs on BUILDPLATFORM and cross-compiles via TARGETOS/TARGETARCH (set by
# buildx from the requested --platform), so building an arm64 image on an
# amd64 runner needs no QEMU.
ARG TARGETOS
ARG TARGETARCH

ENV CGO_ENABLED=0

WORKDIR /src

# Dependencies resolve from go.mod/go.sum alone, so this layer survives every
# source edit.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# Builds every binary under cmd/: the controller (cmd/kubeassistant) and the
# codegen tool (cmd/generate) that derives the platform surface from
# homeassistant-go (the Makefile's generate-platforms target). Both ship in the
# image; the ENTRYPOINT below says which one runs by default.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags "-s -w" \
      -o /out/ ./cmd/...

# static-debian13 carries ca-certificates and /etc/passwd and nothing else --
# no shell, no package manager. A static binary needs no libc, so the runtime
# base need not match the trixie build image.
FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/kubeassistant /out/generate /usr/local/bin/

# The metrics and health-probe endpoints cmd/kubeassistant binds by default
# (see flag.StringVar for metrics-bind-address / health-probe-bind-address).
EXPOSE 8080 8081

USER 65532:65532

# ENTRYPOINT is the controller (cmd/kubeassistant), the only binary this image
# is deployed to run. cmd/generate is a one-shot codegen tool, not a service;
# it ships here so `kubectl exec` or a CI job with no Go toolchain can reach it.
ENTRYPOINT ["/usr/local/bin/kubeassistant"]
