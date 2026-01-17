## Запуск

go run ./cmd/server

Сервер будет доступен по адресу:

http://localhost:8080

## Эндпоинты

|  Метод | Путь        | Описание                   |
|-------:|-------------|----------------------------|
|    GET | /tasks      | Получить список задач      |
|   POST | /tasks      | Создать задачу             |
|    GET | /tasks/{id} | Получить задачу по id      |
|    PUT | /tasks/{id} | Обновить задачу целиком    |
| DELETE | /tasks/{id} | Удалить задачу             |
|    GET | /health     | Проверка состояния сервиса |

## Формат данных

{
"id": 1,
"title": "Buy milk",
"done": false,
"created_at": "2026-01-17T09:12:01Z"
}

## Примеры запросов

### Создание задачи

curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"title":"Buy milk","done":false}'

### Получение списка задач

curl http://localhost:8080/tasks

### Получение задачи по id

curl http://localhost:8080/tasks/1

### Обновление задачи

curl -X PUT http://localhost:8080/tasks/1 \
-H "Content-Type: application/json" \
-d '{"title":"Buy milk (updated)","done":true}'

### Удаление задачи

curl -X DELETE http://localhost:8080/tasks/1

## Ошибки

Все ошибки возвращаются в формате JSON:

{
"error": "message"
}