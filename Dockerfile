FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o caching-proxy ./cmd/caching-proxy

FROM alpine:3.23

RUN adduser -D -u 10001 appuser
USER appuser

COPY --from=builder /app/caching-proxy /usr/local/bin/caching-proxy

ENTRYPOINT ["caching-proxy"]
