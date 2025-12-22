# Makefile for Linkerd Outbound Drop Investigation
NAMESPACE ?= default
LINKERD_VERSION ?= stable-2.14.2

# Components that can be installed
COMPONENTS := vector hello-world

# Colors for output
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m # No Color

.PHONY: help install clean

help: ## Show this help message
	@echo 'Usage: make [target] [component=<name>]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-30s$(NC) %s\n", $$1, $$2}'
	@echo ''
	@echo 'Available components:'
	@echo '  vector       - Vector agent for log collection'
	@echo '  hello-world  - Simple hello-world pod for testing'
	@echo ''
	@echo 'Examples:'
	@echo '  make install component=vector'
	@echo '  make install component=hello-world'
	@echo '  make clean component=vector'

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
	else \
		echo "$(YELLOW)Error: Unknown component '$(component)'$(NC)"; \
		echo "Available components: $(COMPONENTS)"; \
		exit 1; \
	fi

