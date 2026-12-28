# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH

ENV CGO_ENABLED=0 \
	GOTOOLCHAIN=local \
	GOWORK=off \
	GOMODCACHE=/go/pkg/mod \
	GOCACHE=/tmp/go-build

WORKDIR /src

# Download dependencies first to make better use of the layer cache.
COPY --chown=65532:65532 go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod,uid=65532,gid=65532 \
	go mod download && go mod verify

# Build as an unprivileged user with no network access.
RUN mkdir -p /out /tmp/go-build && chown 65532:65532 /out /tmp/go-build
COPY --chown=65532:65532 . .
USER 65532:65532

RUN --mount=type=cache,target=/go/pkg/mod,uid=65532,gid=65532 \
	--mount=type=cache,target=/tmp/go-build,uid=65532,gid=65532 \
	--network=none \
	GOOS=$TARGETOS GOARCH=$TARGETARCH \
	go build -trimpath -buildvcs=false -ldflags "-s -w -X github.com/mxssl/dns/cmd.version=${VERSION}" -o /out/dns .

# Minimal runtime image: no shell, no package manager, runs as non-root.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=builder --chmod=0555 /out/dns /usr/local/bin/dns

USER nonroot:nonroot

CMD ["dns", "--help"]
