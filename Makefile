# Makefile for Linkerd Outbound Drop Investigation
NAMESPACE ?= default
LINKERD_VERSION ?= stable-2.14.2

# Image Registry Configuration
# IMAGE_REGISTRY should include the registry domain and optionally namespace/username
# Examples:
#   - Docker Hub: IMAGE_REGISTRY=myusername (becomes myusername/client:tag)
#   - GCR: IMAGE_REGISTRY=gcr.io/myproject (becomes gcr.io/myproject/client:tag)
#   - ECR: IMAGE_REGISTRY=123456789.dkr.ecr.us-east-1.amazonaws.com/myproject
#   - Private registry: IMAGE_REGISTRY=registry.example.com/namespace
# Leave empty to skip pushing (useful for local Minikube development)
IMAGE_REGISTRY ?=

# All services
SERVICES := client server http-server-p1-skip-port http-server-p2-proxy-port https-server-p3-skip-port https-server-p4-proxy-port grpc-server-p5-skip-port grpc-server-p6-proxy-port

# Components that can be installed
COMPONENTS := vector hello-world $(SERVICES)

# Colors for output
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m # No Color


.PHONY: help build push install upgrade clean install-linkerd upgrade-linkerd-destination

help: ## Show this help message
	@echo 'Usage: make [target] [component=<name>]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-30s$(NC) %s\n", $$1, $$2}'
	@echo ''
	@echo 'Available components:'
	@echo '  vector       - Vector agent for log collection'
	@echo '  hello-world  - Simple hello-world pod for testing'
	@for svc in $(SERVICES); do \
		echo "  $$svc"; \
	done
	@echo ''
	@echo 'Examples:'
	@echo '  make build                              # Build all services'
	@echo '  make build component=client             # Build specific service'
	@echo '  make push IMAGE_REGISTRY=myusername           # Push all to Docker Hub (myusername/client:tag)'
	@echo '  make push IMAGE_REGISTRY=gcr.io/myproject     # Push all to GCR (gcr.io/myproject/client:tag)'
	@echo '  make push LOAD_MINIKUBE=true            # Load into Minikube (skips pushing to image registry)'
	@echo '  make install component=client          # Install specific service'
	@echo '  make install                           # Install all services'

build: ## Build Docker image(s) (optionally: component=<name>)
	@if [ -z "$(component)" ]; then \
		echo "$(YELLOW)Building all services...$(NC)"; \
		for svc in $(SERVICES); do \
			version=$$(grep -A 1 "$$svc:" version.yaml | tail -1 | sed 's/.*"\(.*\)".*/\1/'); \
			echo "$(YELLOW)Building $$svc:$$version...$(NC)"; \
			docker build -t $$svc:$$version -f internal/$$svc/Dockerfile internal/$$svc/ || exit 1; \
		done; \
		echo "$(GREEN)All services built successfully$(NC)"; \
	else \
		if echo "$(SERVICES)" | grep -q "$$(component)"; then \
			version=$$(grep -A 1 "$(component):" version.yaml | tail -1 | sed 's/.*"\(.*\)".*/\1/'); \
			echo "$(YELLOW)Building $(component):$$version...$(NC)"; \
			docker build -t $(component):$$version -f internal/$(component)/Dockerfile internal/$(component)/ || exit 1; \
			echo "$(GREEN)$(component) built successfully$(NC)"; \
		else \
			echo "$(YELLOW)Error: Unknown service '$(component)'$(NC)"; \
			echo "Available services: $(SERVICES)"; \
			exit 1; \
		fi; \
	fi

push: ## Push Docker image(s) (optionally: component=<name> IMAGE_REGISTRY=<registry> LOAD_MINIKUBE=true)
	@if [ -z "$(component)" ]; then \
		echo "$(YELLOW)Processing all services...$(NC)"; \
		for svc in $(SERVICES); do \
			version=$$(grep -A 1 "$$svc:" version.yaml | tail -1 | sed 's/.*"\(.*\)".*/\1/'); \
			if [ "$(LOAD_MINIKUBE)" = "true" ]; then \
				echo "$(YELLOW)Loading $$svc:$$version into Minikube...$(NC)"; \
				minikube image load $$svc:$$version || exit 1; \
			elif [ -n "$(IMAGE_REGISTRY)" ]; then \
				image_registry="$(IMAGE_REGISTRY)/$$svc:$$version"; \
				echo "$(YELLOW)Tagging $$svc:$$version as $$image_registry...$(NC)"; \
				docker tag $$svc:$$version $$image_registry || exit 1; \
				echo "$(YELLOW)Pushing $$image_registry to image registry...$(NC)"; \
				docker push $$image_registry || exit 1; \
			else \
				echo "$(YELLOW)Skipping push (no IMAGE_REGISTRY specified). Use IMAGE_REGISTRY=<registry> to push images or LOAD_MINIKUBE=true to load into Minikube.$(NC)"; \
			fi; \
		done; \
		echo "$(GREEN)All services processed successfully$(NC)"; \
	else \
		if echo "$(SERVICES)" | grep -q "$$(component)"; then \
			version=$$(grep -A 1 "$(component):" version.yaml | tail -1 | sed 's/.*"\(.*\)".*/\1/'); \
			if [ "$(LOAD_MINIKUBE)" = "true" ]; then \
				echo "$(YELLOW)Loading $(component):$$version into Minikube...$(NC)"; \
				minikube image load $(component):$$version || exit 1; \
			elif [ -n "$(IMAGE_REGISTRY)" ]; then \
				image_registry="$(IMAGE_REGISTRY)/$(component):$$version"; \
				echo "$(YELLOW)Tagging $(component):$$version as $$image_registry...$(NC)"; \
				docker tag $(component):$$version $$image_registry || exit 1; \
				echo "$(YELLOW)Pushing $$image_registry to image registry...$(NC)"; \
				docker push $$image_registry || exit 1; \
			else \
				echo "$(YELLOW)Skipping push (no IMAGE_REGISTRY specified). Use IMAGE_REGISTRY=<registry> to push images or LOAD_MINIKUBE=true to load into Minikube.$(NC)"; \
			fi; \
			echo "$(GREEN)$(component) processed successfully$(NC)"; \
		else \
			echo "$(YELLOW)Error: Unknown service '$(component)'$(NC)"; \
			echo "Available services: $(SERVICES)"; \
			exit 1; \
		fi; \
	fi

install: ## Install a component (requires component=<name>)
	@if [ -z "$(component)" ]; then \
		echo "$(YELLOW)Error: component argument is required$(NC)"; \
		echo "Usage: make install component=<name>"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi
	@if [ "$(component)" = "vector" ]; then \
		echo "$(YELLOW)Adding Vector Helm repository...$(NC)"; \
		helm repo add vector https://helm.vector.dev 2>/dev/null || true; \
		helm repo update vector; \
		echo "$(YELLOW)Installing Vector...$(NC)"; \
		helm upgrade --install vector vector/vector \
			--version 0.28.0 \
			-f ./deployment/vector/values.yaml \
			--namespace vector-system --create-namespace; \
		echo "$(GREEN)Vector installed successfully$(NC)"; \
	elif [ "$(component)" = "hello-world" ]; then \
		echo "$(YELLOW)Installing hello-world...$(NC)"; \
		helm upgrade --install hello-world ./deployment/hello-world/chart \
			-f ./deployment/hello-world/values/values.yaml \
			--namespace $(NAMESPACE); \
		echo "$(GREEN)Hello-world installed successfully$(NC)"; \
	elif echo "$(SERVICES)" | grep -q "$$(component)"; then \
		echo "$(YELLOW)Installing $(component)...$(NC)"; \
		helm upgrade --install $(component) ./deployment/$(component)/chart \
			-f ./deployment/$(component)/values/values.yaml \
			--namespace $(NAMESPACE); \
		echo "$(GREEN)$(component) installed successfully$(NC)"; \
	else \
		echo "$(YELLOW)Error: Unknown component '$(component)'$(NC)"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi

upgrade: ## Upgrade a component (requires component=<name>)
	@if [ -z "$(component)" ]; then \
		echo "$(YELLOW)Error: component argument is required$(NC)"; \
		echo "Usage: make upgrade component=<name>"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi
	@if [ "$(component)" = "vector" ]; then \
		echo "$(YELLOW)Upgrading Vector...$(NC)"; \
		helm upgrade vector vector/vector \
			--version 0.28.0 \
			-f ./deployment/vector/values.yaml \
			--namespace vector-system; \
		echo "$(GREEN)Vector upgraded successfully$(NC)"; \
	elif [ "$(component)" = "hello-world" ]; then \
		echo "$(YELLOW)Upgrading hello-world...$(NC)"; \
		helm upgrade hello-world ./deployment/hello-world/chart \
			-f ./deployment/hello-world/values/values.yaml \
			--namespace $(NAMESPACE); \
		echo "$(GREEN)Hello-world upgraded successfully$(NC)"; \
	elif echo "$(SERVICES)" | grep -q "$$(component)"; then \
		echo "$(YELLOW)Upgrading $(component)...$(NC)"; \
		helm upgrade $(component) ./deployment/$(component)/chart \
			-f ./deployment/$(component)/values/values.yaml \
			--namespace $(NAMESPACE); \
		echo "$(GREEN)$(component) upgraded successfully$(NC)"; \
	else \
		echo "$(YELLOW)Error: Unknown component '$(component)'$(NC)"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi

clean: ## Remove a component (requires component=<name>)
	@if [ -z "$(component)" ]; then \
		echo "$(YELLOW)Error: component argument is required$(NC)"; \
		echo "Usage: make clean component=<name>"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi
	@if [ "$(component)" = "vector" ]; then \
		echo "$(YELLOW)Removing Vector...$(NC)"; \
		helm uninstall vector --namespace vector-system || true; \
		echo "$(GREEN)Vector removed$(NC)"; \
	elif [ "$(component)" = "hello-world" ]; then \
		echo "$(YELLOW)Removing hello-world...$(NC)"; \
		helm uninstall hello-world --namespace $(NAMESPACE) || true; \
		echo "$(GREEN)Hello-world removed$(NC)"; \
	elif echo "$(SERVICES)" | grep -q "$$(component)"; then \
		echo "$(YELLOW)Removing $(component)...$(NC)"; \
		helm uninstall $(component) --namespace $(NAMESPACE) || true; \
		echo "$(GREEN)$(component) removed$(NC)"; \
	else \
		echo "$(YELLOW)Error: Unknown component '$(component)'$(NC)"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi

install-linkerd: ## Install Linkerd control plane (optionally: SCENARIO=<scenario>)
	@if [ -z "$(SCENARIO)" ]; then \
		echo "$(YELLOW)Installing Linkerd with default configuration...$(NC)"; \
		linkerd install | kubectl apply -f -; \
	else \
		echo "$(YELLOW)Installing Linkerd with scenario: $(SCENARIO)...$(NC)"; \
		linkerd install -f ./deployment/linkerd/values_$(SCENARIO).yaml | kubectl apply -f -; \
	fi
	@echo "$(GREEN)Linkerd installed successfully$(NC)"

upgrade-linkerd-destination: ## Upgrade Linkerd destination service (optionally: SCENARIO=<scenario>)
	@if [ -z "$(SCENARIO)" ]; then \
		echo "$(YELLOW)Upgrading Linkerd destination with default configuration...$(NC)"; \
		linkerd upgrade -f ./deployment/linkerd/values.yaml | kubectl apply -f -; \
	else \
		echo "$(YELLOW)Upgrading Linkerd destination with scenario: $(SCENARIO)...$(NC)"; \
		linkerd upgrade -f ./deployment/linkerd/values_$(SCENARIO).yaml | kubectl apply -f -; \
	fi
	@kubectl rollout restart deployment/linkerd-destination -n linkerd
	@echo "$(GREEN)Linkerd destination upgrade initiated$(NC)"

