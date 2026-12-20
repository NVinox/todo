DEV_COMPOSE  := docker/dev/docker-compose.dev.yml
PROD_COMPOSE := docker/prod/docker-compose.prod.yml
DEV_ENV      := .env.development
PROD_ENV     := .env.production

DEV_FLAGS  := -f $(DEV_COMPOSE) --env-file $(DEV_ENV)
PROD_FLAGS := -f $(PROD_COMPOSE) --env-file $(PROD_ENV)

DEV_PROJECT  := todo-dev
PROD_PROJECT := todo-prod
DEV_SERVICE := app
PROD_SERVICE := app

COMPOSE := docker compose

MIGRATIONS_DIR := migrations

.PHONY: dev-up dev-stop dev-down dev-logs \
        prod-up prod-stop prod-down prod-logs \
				migrate-create dev-migrate-up prod-migrate-up dev-migrate-down prod-migrate-down \
				tests \
        logs clean help

.DEFAULT_GOAL := help

# ---------- DEV ----------
dev-up:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) up --build -d

dev-stop:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) stop

dev-down:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) down

dev-logs:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) logs -f

# ---------- PROD ----------
prod-up:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) up --build -d

prod-stop:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) stop

prod-down:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) down

prod-logs:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) logs -f

# ---------- Migrations ----------
migrate-create:
ifndef name
	$(error Укажите имя миграции! Пример: make migrate-create name=create_users)
endif
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) exec --user $(shell id -u):$(shell id -g) $(DEV_SERVICE) migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

dev-migrate-up:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) exec $(DEV_SERVICE) sh -c 'migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" up'

prod-migrate-up:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) exec $(PROD_SERVICE) sh -c 'migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" up'

dev-migrate-down:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) exec $(DEV_SERVICE) sh -c 'migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" down 1'

prod-migrate-down:
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) exec $(PROD_SERVICE) sh -c 'migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" down 1'

# ---------- Tests ----------
tests:
	$(COMPOSE) -p $(DEV_PROJECT) $(DEV_FLAGS) exec $(DEV_SERVICE) sh -c 'go test -cover ./...'

# ---------- Общее ----------
logs:
	$(COMPOSE) -p $(DEV_PROJECT)  $(DEV_FLAGS)  logs -f & \
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) logs -f & \
	wait

clean:
	$(COMPOSE) -p $(DEV_PROJECT)  $(DEV_FLAGS)  down --remove-orphans -v
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) down --remove-orphans -v

help:
	@echo "dev-up                               — запуск в development режиме"
	@echo "prod-up                              — запуск в production режиме"
	@echo "dev-stop prod-stop                   — остановка сервиса"
	@echo "dev-down prod-down                   — удаление сервиса"
	@echo "dev-logs prod-logs                   — просмотр логов"
	@echo "migrate-create                       — создание файла миграции (только в development режиме)"
	@echo "dev-migrate-up prod-migrate-up       — накат миграций"
	@echo "dev-migrate-down prod-migrate-down   — откат последней миграции"
	@echo "tests                                — запуск тестов (только в development режиме)"
	@echo "logs                                 — логи обоих проектов (если подняты)"
	@echo "clean                                — down -v для обоих (УДАЛИТ данные БД!)"