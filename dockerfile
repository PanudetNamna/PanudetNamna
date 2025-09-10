# Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o 7hunter-test ./cmd/main.go

# --- Minimal runtime image ---
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/7hunter-test .
COPY config ./config

EXPOSE 8080

ENV CONFIG_PATH=config/config.yaml
ENV SECRET_PATH=config/secret.env

CMD ["./7hunter-test"]
