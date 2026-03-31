FROM golang:1.26.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY local-deps/ ./local-deps/

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY docs/ ./docs/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./bin64/app ./cmd/api/main.go

FROM scratch

WORKDIR /lumina-platform

COPY --from=builder /app/bin64/app ./

CMD ["./app"]
