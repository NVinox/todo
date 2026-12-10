DEV_COMPOSE  := docker/dev/docker-compose.dev.yml
PROD_COMPOSE := docker/prod/docker-compose.prod.yml
DEV_ENV      := .env.development
PROD_ENV     := .env.production

DEV_FLAGS  := -f $(DEV_COMPOSE) --env-file $(DEV_ENV)
PROD_FLAGS := -f $(PROD_COMPOSE) --env-file $(PROD_ENV)

DEV_PROJECT  := todo-dev
PROD_PROJECT := todo-prod

COMPOSE := docker compose

.PHONY: dev-up dev-stop dev-down dev-logs \
        prod-up prod-stop prod-down prod-logs \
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

# ---------- Общее ----------
logs:
	$(COMPOSE) -p $(DEV_PROJECT)  $(DEV_FLAGS)  logs -f & \
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) logs -f & \
	wait

clean:
	$(COMPOSE) -p $(DEV_PROJECT)  $(DEV_FLAGS)  down --remove-orphans -v
	$(COMPOSE) -p $(PROD_PROJECT) $(PROD_FLAGS) down --remove-orphans -v

help:
	@echo "dev-up / dev-stop / dev-down / dev-logs"
	@echo "prod-up / prod-stop / prod-down / prod-logs"
	@echo "logs   — логи обоих проектов (если подняты)"
	@echo "clean  — down -v для обоих (УДАЛИТ данные БД!)"