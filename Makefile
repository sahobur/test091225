SERVICE_NAME=url_processor

help: ## Show this help
	@sed -ne '/@sed/!s/## //p' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build service 
	go build -o bin/$(SERVICE_NAME) main.go