# --- Build RESTful API binary ---
FROM golang:1.24-alpine AS rest-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o 7hunter-test-rest ./cmd/rest/main_rest.go


FROM alpine:3.19
WORKDIR /app
COPY --from=rest-builder /app/7hunter-test-rest .
COPY --from=grpc-builder /app/7hunter-test-grpc .
COPY config ./config

ENV CONFIG_PATH=config/config.yaml
ENV SECRET_PATH=config/secret.env

CMD ["./7hunter-test-rest"]
