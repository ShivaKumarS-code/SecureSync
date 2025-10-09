# Distributed Backup & Recovery System Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
COORDINATOR_BINARY=bin/coordinator
STORAGE_NODE_BINARY=bin/storage-node
CLIENT_BINARY=bin/client

# Build targets
.PHONY: all build clean test deps proto

all: deps build

build: build-coordinator build-storage-node build-client

build-coordinator:
	$(GOBUILD) -o $(COORDINATOR_BINARY) ./cmd/coordinator

build-storage-node:
	$(GOBUILD) -o $(STORAGE_NODE_BINARY) ./cmd/storage-node

build-client:
	$(GOBUILD) -o $(CLIENT_BINARY) ./cmd/client

clean:
	$(GOCLEAN)
	rm -rf bin/

test:
	$(GOTEST) -v ./...

deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Protocol buffer generation (for future use)
proto:
	protoc --go_out=. --go-grpc_out=. api/proto/*.proto

# Development helpers
run-coordinator: build-coordinator
	./$(COORDINATOR_BINARY)

run-storage-node: build-storage-node
	NODE_ID=dev-node STORAGE_PORT=9091 ./$(STORAGE_NODE_BINARY)

# Docker targets (for future use)
docker-build:
	docker build -t backup-coordinator -f docker/Dockerfile.coordinator .
	docker build -t backup-storage-node -f docker/Dockerfile.storage-node .

# Install development tools
install-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest