ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /source

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -o /binaries/ ./cmd/...

# Minimal runtime
FROM gcr.io/distroless/static-debian13:nonroot AS scraper
COPY --from=builder /binaries/scraper /scraper
ENTRYPOINT ["/scraper"]

FROM gcr.io/distroless/static-debian13:nonroot AS api
COPY --from=builder /binaries/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]