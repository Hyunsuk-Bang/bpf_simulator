# Simple Makefile for a Go project

# Docker image coordinates. Override on the command line, e.g.
#   make docker-build IMAGE_TAG=0.1.4
#   make docker-build DOCKER_PLATFORM=linux/arm64
IMAGE_NAME ?= banghsk99/bpf-simulator
IMAGE_TAG ?= 0.1.3
DOCKER_PLATFORM ?= linux/amd64
IMAGE ?= $(IMAGE_NAME):$(IMAGE_TAG)

# Build the application
all: build

build:
	@echo "Building..."
	
	@go build -o main cmd/api/main.go

# Run the application
run:
	@go run cmd/api/main.go

# Test the application
test:
	@echo "Testing..."
	@go test ./tests -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main

# Live Reload
watch:
	@if command -v air > /dev/null; then \
	    air; \
	    echo "Watching...";\
	else \
	    read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
	    if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
	        go install github.com/air-verse/air@latest; \
	        air; \
	        echo "Watching...";\
	    else \
	        echo "You chose not to install air. Exiting..."; \
	        exit 1; \
	    fi; \
	fi

# Build the container image. Defaults to linux/amd64 for deployment; on an
# Apple Silicon machine that stage is emulated and takes a while.
docker-build:
	@echo "Building $(IMAGE) for $(DOCKER_PLATFORM)..."
	@docker build --platform $(DOCKER_PLATFORM) -t $(IMAGE) -f Dockerfile .
	@echo "Built $(IMAGE)"

# Run the image locally on port 8080.
docker-run:
	@echo "Running $(IMAGE) on http://localhost:8080 ..."
	@docker run --rm -p 8080:8080 $(IMAGE)

# Push to the registry. Requires `docker login` first.
docker-push:
	@echo "Pushing $(IMAGE)..."
	@docker push $(IMAGE)
	@echo "Pushed $(IMAGE)"

# Build and push in one step.
docker-release: docker-build docker-push

# Remove the locally built image.
docker-clean:
	@echo "Removing $(IMAGE)..."
	@docker rmi $(IMAGE) 2>/dev/null || true

.PHONY: all build run test clean watch docker-build docker-run docker-push docker-release docker-clean
