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
RUN mkdir -p /out/svarga-data

# Minimal runtime; the daemon runs as an unprivileged user.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/svargad /svargad

# Create the writable data directory without running shell commands in distroless.
COPY --from=build --chown=65532:65532 /out/svarga-data /var/lib/svarga
ENV SVARGA_HTTP_ADDR=0.0.0.0:8080
EXPOSE 8080
ENTRYPOINT ["/svargad"]
