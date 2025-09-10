# --- Build RESTful API binary ---
FROM golang:1.24-alpine AS rest-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o 7hunter-test-rest ./cmd/rest/main_rest.go

# --- Build gRPC API binary ---
FROM golang:1.24-alpine AS grpc-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o 7hunter-test-grpc ./cmd/grpc/main_grpc.go

# --- Minimal runtime image ---
FROM alpine:3.19
WORKDIR /app
COPY --from=rest-builder /app/7hunter-test-rest .
COPY --from=grpc-builder /app/7hunter-test-grpc .
COPY config ./config

ENV CONFIG_PATH=config/config.yaml
ENV SECRET_PATH=config/secret.env

# default, can be overridden by docker-compose
CMD ["./7hunter-test-rest"]
