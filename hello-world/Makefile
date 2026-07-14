# Variables
IMAGE_NAME := hello-world-server
IMAGE_TAG := 1.0.0
PLATFORM := linux/amd64
HELM_CHART := helm/hes
HELM_VERSION := $(shell grep '^version:' $(HELM_CHART)/Chart.yaml | awk '{print $$2}')

# Default target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  docker-build    - Build Docker image for amd64"
	@echo "  docker-save     - Save Docker image to tar file"
	@echo "  docker-load     - Load Docker image from tar file"
	@echo "  docker-push     - Push Docker image to registry"
	@echo "  helm-package    - Package Helm chart to .tgz"
	@echo "  helm-install    - Install Helm chart to k3s cluster"
	@echo "  helm-uninstall  - Uninstall Helm chart from k3s cluster"
	@echo "  helm-upgrade    - Upgrade Helm chart in k3s cluster"
	@echo "  k3s-load        - Load Docker image into k3s"
	@echo "  all             - Build Docker image and package Helm chart"
	@echo "  clean           - Remove generated files"
	@echo "  run             - Run the Go server locally"
	@echo "  test            - Test the Go code"

# Run the Go server locally
.PHONY: run
run:
	go run main.go

# Test the Go code
.PHONY: test
test:
	go test -v ./...

# Build Docker image for target platform
.PHONY: docker-build
docker-build:
	docker buildx build --platform $(PLATFORM) -t $(IMAGE_NAME):$(IMAGE_TAG) --load .

# Save Docker image to tar file
.PHONY: docker-save
docker-save: docker-build
	docker save -o hello-world-server.tar $(IMAGE_NAME):$(IMAGE_TAG)

# Load Docker image from tar file
.PHONY: docker-load
docker-load:
	docker load -i hello-world-server.tar

# Push Docker image to registry (requires REGISTRY env var)
.PHONY: docker-push
docker-push: docker-build
ifndef REGISTRY
	@echo "Error: REGISTRY environment variable is not set"
	@echo "Usage: REGISTRY=registry.example.com make docker-push"
	@exit 1
endif
	docker tag $(IMAGE_NAME):$(IMAGE_TAG) $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)
	docker push $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)

# Package Helm chart
.PHONY: helm-package
helm-package:
	helm package $(HELM_CHART)

# Install Helm chart to k3s cluster
.PHONY: helm-install
helm-install:
	helm install hes $(HELM_CHART)

# Uninstall Helm chart from k3s cluster
.PHONY: helm-uninstall
helm-uninstall:
	helm uninstall hes

# Upgrade Helm chart in k3s cluster
.PHONY: helm-upgrade
helm-upgrade:
	helm upgrade hes $(HELM_CHART)

# Load Docker image into k3s (requires sudo)
.PHONY: k3s-load
k3s-load: docker-build
	docker save $(IMAGE_NAME):$(IMAGE_TAG) | sudo k3s ctr images import -

# Build everything
.PHONY: all
all: docker-save helm-package

# Clean generated files
.PHONY: clean
clean:
	rm -f hello-world-server.tar
	rm -f $(IMAGE_NAME)-$(HELM_VERSION).tgz
