.PHONY: run build test fmt vet docker-build docker-run create-admin reset-senha

# Carrega o .env (se existir) e exporta as variáveis para os comandos abaixo
-include .env
export

# aceita também nome=/email= em minúsculas
NOME ?= $(nome)
EMAIL ?= $(email)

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

# Cria um usuário do painel. A senha é pedida no terminal.
#   make create-admin NOME="Daniella" EMAIL=daniella@exemplo.com
create-admin:
	@test -n "$(NOME)" -a -n "$(EMAIL)" || (echo 'uso: make create-admin NOME="Nome" EMAIL=email@exemplo.com' && exit 2)
	@go run ./cmd/create-admin -nome "$(NOME)" -email "$(EMAIL)"

# Redefine a senha de um usuário existente.
#   make reset-senha EMAIL=daniella@exemplo.com
reset-senha:
	@test -n "$(EMAIL)" || (echo 'uso: make reset-senha EMAIL=email@exemplo.com' && exit 2)
	@go run ./cmd/create-admin -email "$(EMAIL)" -redefinir
