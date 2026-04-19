FROM golang:1.26.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY local-deps/ ./local-deps/

RUN go mod download

RUN apt-get update \
 && apt-get install -y curl \
 && rm -rf /var/lib/apt/lists/*

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/
COPY docs/ ./docs/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./bin/app ./cmd/lumina-platform/main.go

FROM scratch

WORKDIR /lumina-platform

COPY --from=builder /app/bin/app ./

CMD ["./app"]
