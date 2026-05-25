.PHONY: help up down build logs ps clean nuke dev prod shell-gateway shell-web \
        test lint migrate psql redis-cli

COMPOSE      := docker compose
DEV_FILES    := -f docker-compose.yml
PROD_FILES   := -f docker-compose.yml -f docker-compose.prod.yml
SHELL_CMD    ?= sh

# ── Help ──────────────────────────────────────────────────────────────────────

help: ## Show this help
	@awk 'BEGIN{FS=":.*##"} /^[a-zA-Z_-]+:.*##/{printf "  \033[36m%-20s\033[0m %s\n",$$1,$$2}' $(MAKEFILE_LIST)

# ── Development ───────────────────────────────────────────────────────────────

up: ## Start all services (dev)
	$(COMPOSE) $(DEV_FILES) up -d

up-build: ## Build images then start (dev)
	$(COMPOSE) $(DEV_FILES) up -d --build

down: ## Stop all services (dev)
	$(COMPOSE) $(DEV_FILES) down

build: ## Build all Docker images (dev)
	$(COMPOSE) $(DEV_FILES) build

logs: ## Follow logs for all services (dev)
	$(COMPOSE) $(DEV_FILES) logs -f

logs-gateway: ## Follow api-gateway logs
	$(COMPOSE) $(DEV_FILES) logs -f api-gateway

logs-web: ## Follow web logs
	$(COMPOSE) $(DEV_FILES) logs -f web

logs-auth: ## Follow auth-service logs
	$(COMPOSE) $(DEV_FILES) logs -f auth-service

ps: ## Show running containers
	$(COMPOSE) $(DEV_FILES) ps

restart: ## Restart all services
	$(COMPOSE) $(DEV_FILES) restart

restart-%: ## Restart a specific service (e.g. make restart-api-gateway)
	$(COMPOSE) $(DEV_FILES) restart $*

# ── Production ────────────────────────────────────────────────────────────────

prod-up: ## Start production stack
	$(COMPOSE) $(PROD_FILES) up -d

prod-down: ## Stop production stack
	$(COMPOSE) $(PROD_FILES) down

prod-build: ## Build and push production images (requires REGISTRY set)
	$(COMPOSE) $(PROD_FILES) build
	$(COMPOSE) $(PROD_FILES) push

prod-logs: ## Follow logs (prod)
	$(COMPOSE) $(PROD_FILES) logs -f

# ── Database ──────────────────────────────────────────────────────────────────

psql-auth: ## Open psql in auth-db
	$(COMPOSE) $(DEV_FILES) exec auth-db psql -U $${DB_USER:-postgres} -d auth_db

psql-chamber: ## Open psql in chamber-db
	$(COMPOSE) $(DEV_FILES) exec chamber-db psql -U $${DB_USER:-postgres} -d chamber_db

psql-case: ## Open psql in case-db
	$(COMPOSE) $(DEV_FILES) exec case-db psql -U $${DB_USER:-postgres} -d case_db

psql-billing: ## Open psql in billing-db
	$(COMPOSE) $(DEV_FILES) exec billing-db psql -U $${DB_USER:-postgres} -d billing_db

psql-document: ## Open psql in document-db
	$(COMPOSE) $(DEV_FILES) exec document-db psql -U $${DB_USER:-postgres} -d document_db

psql-ai: ## Open psql in ai-db
	$(COMPOSE) $(DEV_FILES) exec ai-db psql -U $${DB_USER:-postgres} -d ai_db

redis-cli: ## Open redis-cli
	$(COMPOSE) $(DEV_FILES) exec redis redis-cli -a $${REDIS_PASSWORD:-redispass}

# ── Shells ────────────────────────────────────────────────────────────────────

shell-gateway: ## Shell into api-gateway container
	$(COMPOSE) $(DEV_FILES) exec api-gateway $(SHELL_CMD)

shell-web: ## Shell into web container
	$(COMPOSE) $(DEV_FILES) exec web $(SHELL_CMD)

shell-auth: ## Shell into auth-service container
	$(COMPOSE) $(DEV_FILES) exec auth-service $(SHELL_CMD)

# ── Testing ───────────────────────────────────────────────────────────────────

test: ## Run Go tests for all services
	@for svc in api-gateway auth-service chamber-service case-service billing-service document-service ai-assistant-service; do \
		echo "==> Testing $$svc"; \
		(cd $$svc && go test ./... -count=1 -timeout 60s) || exit 1; \
	done

test-%: ## Run tests for a specific service (e.g. make test-auth-service)
	cd $* && go test ./... -count=1 -timeout 60s -v

# ── Lint ──────────────────────────────────────────────────────────────────────

lint: ## Run golangci-lint for all Go services
	@for svc in api-gateway auth-service chamber-service case-service billing-service document-service ai-assistant-service; do \
		echo "==> Linting $$svc"; \
		(cd $$svc && golangci-lint run ./...) || exit 1; \
	done

# ── Environment ───────────────────────────────────────────────────────────────

env: ## Copy .env.example to .env (if .env does not already exist)
	@test -f .env && echo ".env already exists — skipping" || (cp .env.example .env && echo ".env created from .env.example")

# ── Cleanup ───────────────────────────────────────────────────────────────────

clean: ## Stop containers and remove images
	$(COMPOSE) $(DEV_FILES) down --rmi local --remove-orphans

nuke: ## Stop containers and remove ALL volumes (WARNING: deletes all data)
	@echo "WARNING: This will delete all database volumes. Press Ctrl-C to abort."
	@sleep 3
	$(COMPOSE) $(DEV_FILES) down -v --remove-orphans

# ── Health check ─────────────────────────────────────────────────────────────

health: ## Check health of api-gateway
	@curl -sf http://localhost:8000/health && echo " api-gateway OK" || echo " api-gateway UNHEALTHY"
	@curl -sf http://localhost/nginx-health && echo " nginx OK" || echo " nginx UNHEALTHY"

# ── Default ───────────────────────────────────────────────────────────────────

.DEFAULT_GOAL := help
