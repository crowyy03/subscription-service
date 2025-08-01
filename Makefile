.PHONY: help build run test clean docker-build docker-run docker-stop swagger migrate-up migrate-down

# Переменные
APP_NAME=subscription-service
MAIN_PATH=./cmd/server
DOCKER_IMAGE=subscription-service:latest

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

run: ## Запустить приложение локально
	go run $(MAIN_PATH)

test: ## Запустить тесты
	go test -v ./...

test-coverage: ## Запустить тесты с покрытием
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Очистить артефакты сборки
	rm -rf bin/
	rm -f coverage.out coverage.html

deps: ## Скачать зависимости
	go mod download
	go mod tidy

swagger: ## Генерировать Swagger документацию
	swag init -g $(MAIN_PATH)/main.go

docker-build: ## Собрать Docker образ
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Запустить с Docker Compose
	docker-compose up -d

docker-stop: ## Остановить Docker Compose
	docker-compose down

docker-logs: ## Показать логи Docker Compose
	docker-compose logs -f

migrate-up: ## Применить миграции
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/subscriptions?sslmode=disable" up

migrate-down: ## Откатить миграции
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/subscriptions?sslmode=disable" down

migrate-force: ## Принудительно установить версию миграции
	@read -p "Введите версию: " version; \
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/subscriptions?sslmode=disable" force $$version

lint: ## Запустить линтер
	golangci-lint run

fmt: ## Форматировать код
	go fmt ./...

vet: ## Проверить код
	go vet ./...

dev: ## Запустить в режиме разработки
	@echo "Запуск в режиме разработки..."
	@echo "1. Скачивание зависимостей..."
	$(MAKE) deps
	@echo "2. Генерация Swagger документации..."
	$(MAKE) swagger
	@echo "3. Запуск приложения..."
	$(MAKE) run

setup: ## Настройка проекта
	@echo "Настройка проекта..."
	@echo "1. Скачивание зависимостей..."
	$(MAKE) deps
	@echo "2. Генерация Swagger документации..."
	$(MAKE) swagger
	@echo "3. Сборка приложения..."
	$(MAKE) build
	@echo "Настройка завершена!"

install-tools: ## Установить инструменты разработки
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

check: ## Проверить код и запустить тесты
	@echo "Проверка кода..."
	$(MAKE) fmt
	$(MAKE) vet
	$(MAKE) lint
	@echo "Запуск тестов..."
	$(MAKE) test

# Команды для работы с базой данных
db-create: ## Создать базу данных
	createdb subscriptions

db-drop: ## Удалить базу данных
	dropdb subscriptions

db-reset: ## Сбросить базу данных
	$(MAKE) db-drop || true
	$(MAKE) db-create
	$(MAKE) migrate-up

# Команды для мониторинга
health: ## Проверить здоровье сервиса
	curl -f http://localhost:8080/health || echo "Сервис недоступен"

api-test: ## Тестирование API
	@echo "Тестирование API..."
	@echo "1. Health check..."
	curl -s http://localhost:8080/health | jq .
	@echo "2. Создание подписки..."
	curl -s -X POST http://localhost:8080/api/v1/subscriptions \
		-H "Content-Type: application/json" \
		-d '{"service_name":"Yandex Plus","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}' | jq . 