# .make/quality.mk - Code quality targets

##@ Code Quality

.PHONY: fmt fmt-check lint vet validate

fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "✅ Formatted"

fmt-check: ## Check formatting without rewriting source files
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then echo "Code is not formatted. Run: make fmt"; printf '%s\n' "$$files"; exit 1; fi

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOVET) ./...
	@echo "✅ Vet passed"

lint: ## Run linter
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install the version pinned in .github/workflows/ci.yml" >&2; \
		exit 1; \
	fi

validate: ## Run all quality checks with DVA
	dva ci check
	@echo "✅ All quality checks passed"
