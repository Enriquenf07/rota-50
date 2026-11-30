.PHONY: run build test fmt vet docker-build docker-run

# Carrega o .env (se existir) e exporta as variáveis para os comandos abaixo
-include .env
export

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

docker-build:
	docker build -t rota50-api .

docker-run:
	docker run --rm -p 8080:8080 --env-file .env rota50-api
