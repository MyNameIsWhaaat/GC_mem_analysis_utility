# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gc-mem-server ./cmd/server

FROM alpine:3.21
WORKDIR /app

RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /out/gc-mem-server /usr/local/bin/gc-mem-server

USER app
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/gc-mem-server"]
