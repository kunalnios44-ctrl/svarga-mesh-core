# Build the existing local HTTP daemon as a static Linux binary.
FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd/svargad ./cmd/svargad

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /out/svargad ./cmd/svargad

# Minimal runtime; the daemon runs as an unprivileged user.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/svargad /svargad

# Persist consensus metadata and WAL as the unprivileged runtime user.
USER root
RUN mkdir -p /var/lib/svarga && chown nonroot:nonroot /var/lib/svarga
USER nonroot
ENV SVARGA_HTTP_ADDR=0.0.0.0:8080
EXPOSE 8080
ENTRYPOINT ["/svargad"]
