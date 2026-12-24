include .env

export

export PROJECT_ROOT=$(shell pwd)

env-up:
	@docker compose up -d env-postgres

env-down:
	@docker compose down env-postgres

port-forwarder:
	@docker compose up -d port-forward

port-close:
	@docker compose down port-forward

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр 'seq'. Например: make migrate-create seq=init."; \
		exit 1; \
	fi; \
	docker compose run --rm postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-up:
	@make migrate-action action=up
migrate-down:
	@make migrate-action action=down
migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует обязательный параметр 'action'. Пример: make migrate-action action=2"; \
		exit 1; \
	fi;
	@docker compose run --rm postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@env-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"

env-cleanup:
	@read -p "Опасность потери данных. Вы действительно хотите очистить файлы окружения? [y/N]:" ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down env-postgres port-forward && \
		rm -rf ${PROJECT_ROOT}/pgdata && \
		echo "Файлы окружения были удалены."; \
	else \
		echo "Отмена очистки файлов окружения."; \
	fi

logs-cleanup:
	@read -p "Опасность потери данных. Вы действительно хотите очистить лог-файлы? [y/N]:" ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Лог файлы удалены."; \
	else \
		echo "Отмена очистки лог-файлов."; \
	fi

todoapp-run:
	@export POSTGRES_HOST=localhost && \
	export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

todoapp-deploy:
	@docker compose up -d  --build todoapp

todoapp-undeploy:
	@docker compose down todoapp

ps:
	@docker compose ps



