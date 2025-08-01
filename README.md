# Subscription Service

REST-сервис для агрегации данных об онлайн-подписках пользователей, реализованный на Go с использованием Gin framework и PostgreSQL.

## Архитектура

Проект построен по принципу Clean Architecture с разделением на слои:

- **Models** - модели данных и структуры запросов/ответов
- **Repository** - слой доступа к базе данных
- **Service** - бизнес-логика приложения
- **Handlers** - HTTP-обработчики
- **Main** - точка входа и настройка приложения

## Технологии

- **Go 1.21** - основной язык программирования
- **Gin** - веб-фреймворк
- **PostgreSQL** - база данных
- **Swagger** - документация API
- **Docker & Docker Compose** - контейнеризация
- **Logrus** - структурированное логирование

## API Endpoints

### CRUD операции с подписками

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Получить список подписок
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку

### Подсчет стоимости

- `GET /api/v1/cost/calculate` - Подсчитать общую стоимость подписок за период

### Дополнительные endpoints

- `GET /health` - Health check
- `GET /swagger/*` - Swagger UI

## Структура данных

### Подписка (Subscription)

```json
{
  "id": "uuid",
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "2025-07-01T00:00:00Z",
  "end_date": "2025-12-01T00:00:00Z",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
}
```

### Создание подписки

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```

## Запуск проекта

### Требования

- Docker и Docker Compose
- Go 1.21+ (для локальной разработки)

### Быстрый запуск с Docker Compose

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd subscription-service
```

2. Скопируйте файл конфигурации:
```bash
cp env.example .env
```

3. Запустите проект:
```bash
docker-compose up -d
```

4. Проверьте, что сервис запущен:
```bash
curl http://localhost:8080/health
```

5. Откройте Swagger UI:
```
http://localhost:8080/swagger/index.html
```

### Локальная разработка

1. Установите зависимости:
```bash
go mod download
```

2. Настройте базу данных PostgreSQL

3. Скопируйте конфигурацию:
```bash
cp env.example .env
```

4. Отредактируйте `.env` файл под ваши настройки

5. Запустите миграции:
```bash
migrate -path migrations -database "postgres://postgres:password@localhost:5432/subscriptions?sslmode=disable" up
```

6. Запустите сервер:
```bash
go run cmd/server/main.go
```

## Конфигурация

Основные переменные окружения:

- `PORT` - порт сервера (по умолчанию: 8080)
- `DB_HOST` - хост базы данных
- `DB_PORT` - порт базы данных
- `DB_USER` - пользователь базы данных
- `DB_PASSWORD` - пароль базы данных
- `DB_NAME` - название базы данных
- `LOG_LEVEL` - уровень логирования

## Тестирование API

### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Получение списка подписок

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

### Подсчет стоимости

```bash
curl "http://localhost:8080/api/v1/cost/calculate?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_date=2025-01-01&end_date=2025-12-31"
```

## Логирование

Сервис использует структурированное логирование с помощью Logrus. Логи включают:

- HTTP запросы с метаданными
- Операции с базой данных
- Ошибки и предупреждения
- Бизнес-события

## Безопасность

- Использование непривилегированного пользователя в Docker
- Валидация входных данных
- Подготовленные SQL запросы для предотвращения SQL инъекций
- Логирование всех операций

## Производительность

- Индексы в базе данных для оптимизации запросов
- Пагинация для больших списков
- Подготовленные запросы для повторного использования
- Минимальный размер Docker образа

## Разработка

### Добавление новых endpoints

1. Добавьте модель в `internal/models/`
2. Создайте метод в `internal/repository/`
3. Добавьте бизнес-логику в `internal/service/`
4. Создайте обработчик в `internal/handlers/`
5. Добавьте роут в `cmd/server/main.go`
6. Обновите Swagger документацию

### Запуск тестов

```bash
go test ./...
```

### Генерация Swagger документации

```bash
swag init -g cmd/server/main.go
```

## Лицензия

MIT License 