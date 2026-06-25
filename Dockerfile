FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o caching-proxy ./cmd/caching-proxy/main.go

FROM alpine:3.23

WORKDIR /app

COPY --from=builder /app/cachin-proxy /usr/local/bin/caching-proxy

ENTRYPOINT [ "caching-proxy" ]