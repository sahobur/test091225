help: ## Show this help
	@sed -ne '/@sed/!s/## //p' $(MAKEFILE_LIST)


protogen: ## Generate rpc service
	protoc -I ./api \
	--go_out=./pkg/gen \
	--go_opt=paths=source_relative \
	--go-grpc_out=./pkg/gen \
	--go-grpc_opt=paths=source_relative ./api/api.proto

build: ## Build service 
	go build  -o bin/apiservice main.go


run-checker: ## Run checker
	go run . checker

run-apiserver: ## Run api server
	go run . server

check: ## curl test data
	curl -XPOST -d '{"links": ["google.com","mail.ru","yandex.ru","badsite.bad","dzen.ru","habr.com","hh.ru"]}' 0.0.0.0:8080/check
