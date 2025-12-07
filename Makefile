SERVICE_NAME=checker

help: ## Show this help
	@sed -ne '/@sed/!s/## //p' $(MAKEFILE_LIST)


.PHONY: run
api-server: ## Generate rpc service
	protoc -I ./api \
	--go_out=./pkg/gen \
	--go_opt=paths=source_relative \
	--go-grpc_out=./pkg/gen \
	--go-grpc_opt=paths=source_relative ./api/api.proto

.PHONY: build
build: ## Build service 
	go build -o bin/$(SERVICE_NAME) main.go

check:
	curl -XPOST -d '{"links": ["google.com","mail.ru","yandex.ru","badsite.bad"]}' 0.0.0.0:8080/check