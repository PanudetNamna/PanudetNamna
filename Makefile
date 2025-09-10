# Makefile

APP_NAME_REST = 7hunter-rest
APP_NAME_GRPC = 7hunter-grpc
DOCKER_IMAGE_REST = 7hunter-rest
DOCKER_IMAGE_GRPC = 7hunter-grpc
DOCKER_TAG = latest

# ===== Go targets =====
.PHONY: build build-rest build-grpc run run-rest run-grpc test tidy lint clean

build: build-rest build-grpc

build-rest:
	go build -o $(APP_NAME_REST) ./cmd/rest

build-grpc:
	go build -o $(APP_NAME_GRPC) ./cmd/grpc

run: run-rest

run-rest: build-rest
	./$(APP_NAME_REST)

run-grpc: build-grpc
	./$(APP_NAME_GRPC)

test:
	go test -v ./...

tidy:
	go mod tidy

lint:
	golangci-lint run

clean:
	rm -f $(APP_NAME_REST) $(APP_NAME_GRPC)
	go clean

# ===== Docker targets =====
.PHONY: docker-build-rest docker-build-grpc docker-run-rest docker-run-grpc docker-push-rest docker-push-grpc

docker-build-rest:
	docker build -t $(DOCKER_IMAGE_REST):$(DOCKER_TAG) -f Dockerfile.rest .

docker-build-grpc:
	docker build -t $(DOCKER_IMAGE_GRPC):$(DOCKER_TAG) -f Dockerfile.grpc .

docker-run-rest: docker-build-rest
	docker run --rm -p 8080:8080 $(DOCKER_IMAGE_REST):$(DOCKER_TAG)

docker-run-grpc: docker-build-grpc
	docker run --rm -p 50051:50051 $(DOCKER_IMAGE_GRPC):$(DOCKER_TAG)

docker-push-rest:
	docker push $(DOCKER_IMAGE_REST):$(DOCKER_TAG)

docker-push-grpc:
	docker push $(DOCKER_IMAGE_GRPC):$(DOCKER_TAG)

# ===== Docker Compose targets =====
.PHONY: up down logs

up:
	docker-compose up --build

down:
	docker-compose down

logs:
	docker-compose logs -f

# ===== Mockery =====
.PHONY: genmockery

genmockery:
	mockery --all --config .mockery.yaml

# ===== Protobuf =====
.PHONY: proto

proto:
	protoc --go_out=./internal/pb --go-grpc_out=./internal/pb internal/proto/user.proto

# ===== Help =====
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build             Build both REST & gRPC binaries"
	@echo "  build-rest        Build REST binary"
	@echo "  build-grpc        Build gRPC binary"
	@echo "  run-rest          Run REST binary"
	@echo "  run-grpc          Run gRPC binary"
	@echo "  test              Run unit tests"
	@echo "  tidy              Run go mod tidy"
	@echo "  lint              Run linter"
	@echo "  clean             Clean up"
	@echo "  docker-build-rest Build REST Docker image"
	@echo "  docker-build-grpc Build gRPC Docker image"
	@echo "  docker-run-rest   Run REST Docker container"
	@echo "  docker-run-grpc   Run gRPC Docker container"
	@echo "  docker-push-rest  Push REST Docker image"
	@echo "  docker-push-grpc  Push gRPC Docker image"
	@echo "  up                Docker Compose up"
	@echo "  down              Docker Compose down"
	@echo "  logs              Docker Compose logs"
	@echo "  genmockery        Generate mocks"
	@echo "  proto             Generate protobuf Go code"
