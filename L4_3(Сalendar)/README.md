# Календарь событий

HTTP-сервис для управления событиями с напоминаниями, автоархивацией и асинхронным логгером.

## Запуск

make run

Или вручную:
go build -o calendar-server
./calendar-server -port 8080

## API

### Создать событие

POST /api/events
Content-Type: application/json

{
"title": "Встреча",
"description": "Обсуждение проекта",
"start_time": "2025-01-01T10:00:00Z",
"end_time": "2025-01-01T11:00:00Z",
"remind_at": "2025-01-01T09:45:00Z"
}

### Получить событие

GET /api/events/{id}

### Обновить событие

PUT /api/events/{id}
Content-Type: application/json

{
"title": "Новое название",
"description": "Обновлённое описание"
}

### Удалить событие

DELETE /api/events/{id}

### Список активных событий

GET /api/events

## Примеры использования

curl -X POST http://localhost:8080/api/events \
-H "Content-Type: application/json" \
-d '{"title":"Созвон","start_time":"2025-01-01T12:00:00Z","end_time":"2025-01-01T12:30:00Z","remind_at":"2025-01-01T11:55:00Z"}'

curl http://localhost:8080/api/events

curl http://localhost:8080/api/events/{id}

## Тесты

make test

## Архитектура

- models/event.go — структура события и in-memory хранилище с мьютексом
- api/handlers.go — HTTP-хендлеры (CRUD)
- worker/reminder.go — воркер напоминаний через канал
- cleaner/cleaner.go — фоновая горутина архивации старых событий
- logger/logger.go — асинхронный логгер через канал