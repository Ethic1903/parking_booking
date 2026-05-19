APP_NAME := parking_booking
BIN_DIR := bin
MAIN := ./cmd/parking_booking
COMPOSE ?= docker compose

DB_HOST ?= localhost
DB_PORT ?= 5432
DB_NAME ?= parking
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_DSN ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
MIGRATIONS_DIR := migrations
GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.21.1


.PHONY: deps run build test fuzz migrate-up \
	up down logs psql db-init db-reset

# --- Основные команды ---
deps:
	# Установка и обновление зависимостей
	go mod tidy

run:
	# Локальный запуск приложения
	go run $(MAIN)

build:
	# Сборка бинарника в bin/
	go build -o $(BIN_DIR)/$(APP_NAME) $(MAIN)

test:
	# Запуск всех тестов
	go test ./...

fuzz:
	# Запуск fuzz-тестов (10 секунд)
	go test -fuzz=Fuzz -fuzztime=10s ./...

# --- Миграции ---
migrate-up:
# Применить все миграции
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_DSN)" up

# --- Docker Compose ---
up:
	# Поднять postgres и приложение в Docker
	$(COMPOSE) up --build -d

down:
# Остановить контейнеры без удаления томов
	$(COMPOSE) down

logs:
# Логи всех контейнеров
	$(COMPOSE) logs -f

psql:
	# Подключиться к Postgres внутри контейнера
	$(COMPOSE) exec db psql -U $(DB_USER) $(DB_NAME)

db-init:
	# Создать БД (если нет) и применить миграции
	$(MAKE) migrate-up

db-reset:
	# Пересоздать БД и применить миграции
	$(COMPOSE) exec -T db dropdb -U $(DB_USER) $(DB_NAME) || true
	$(MAKE) db-init
