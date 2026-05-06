# Multi-stage build for the IncidentIQ Go services.
# Build args:
#   BINARY  — which cmd/<binary> to compile (api | consumer | postmortem)
# Default builds the api server.

ARG GO_VERSION=1.23

# ---- builder ---------------------------------------------------------------
FROM golang:${GO_VERSION}-alpine AS builder

ARG BINARY=api
ENV CGO_ENABLED=0 GOOS=linux

WORKDIR /src

# Cache deps separately from source for fast iterative builds.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# Strip and trim for smaller binaries.
RUN go build -trimpath -ldflags="-s -w" -o /out/incidentiq ./cmd/${BINARY}

# ---- runtime ---------------------------------------------------------------
FROM alpine:3.20

# ca-certificates: TLS to api.anthropic.com and friends
# tzdata: correct timestamps in logs
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S app -G app

COPY --from=builder /out/incidentiq /usr/local/bin/incidentiq

USER app
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/incidentiq"]
