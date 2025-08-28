# Nome do app e caminhos principais
APP_NAME = banking-api
CMD_API_PATH = ./cmd/api
CMD_TERN_PATH = ./cmd/tools/terndotenv
BUILD_PATH = ./bin
SQLC_CONFIG = ./sqlc.yaml
MIGRATIONS_PATH = ./database/migrations

# Carrega variáveis do .env
include .env
export

# Comando de ajuda
.PHONY: help
help:
	@echo "Comandos disponíveis:"
	@echo " make run                    - Roda a aplicação (main.go)"
	@echo " make build                  - Compila o binário para ./bin"
	@echo " make clean                  - Remove o binário gerado"
	@echo " make test                   - Roda os testes"
	@echo " make fmt                    - Formata o código Go"
	@echo " make lint                   - Roda 'go vet'"
	@echo " make sqlc                   - Gera código SQL com sqlc"
	@echo " make migrate                - Aplica todas as migrations com tern"
	@echo " make create_migration name=nome - Cria nova migration com tern"

# Roda o app
.PHONY: run
run:
	go run $(CMD_API_PATH)/main.go

# Remove arquivos gerados
.PHONY: clean
clean:
	rm -rf $(BUILD_PATH)

# Executa migrations com tern
.PHONY: migrate
migrate:
	go run $(CMD_TERN_PATH)/main.go

# Cria nova migration com nome informado
.PHONY: create_migration
create_migration:
ifndef name
	$(error "Use: make create_migration name=nome_da_migration")
endif
	tern new -m $(MIGRATIONS_PATH) $(name)

# Gera código com sqlc
.PHONY: sqlc
sqlc:
	sqlc generate -f $(SQLC_CONFIG)

