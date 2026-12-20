# Менеджер задач REST API

REST API для управления списком задач. Написан на Go.

[Стек](#стек)<br>
[Выполняемые функции](#выполняемые-функции)<br>
[Быстрый старт](#быстрый-старт)<br>
[API методы](#api-методы)<br>
[Makefile](#makefile)

## Стек

- Go 1.27.5
- PostgreSQL 18
- Docker
- Makefile
- [OpenAPI](docs/openapi.yml) для документации
- `log/slog` для логирования
- `golang-migrate` для миграций
- `go-playground/validator` для валидации входных параметров

## Выполняемые функции

- Полноценный CRUD для списка задач
- Метод `health` для информации о состоянии сервиса
- Валидация входных параметров
- Unit тесты на `services` и `handlers`
- Структурированное логирование
- Graceful shutdown

## Быстрый старт

1. Клонировать репозиторий

```bash
git clone https://github.com/NVinox/todo.git && cd todo/
```

2. Установить переменные окружения

```bash
cp .env.example .env.development && cp .env.example .env.production
```

3. Запустить сервис

```bash
make dev-up // Для development режима
make prod-up // Для production режима
```

4. Накатить миграции

```bash
make dev-migrate-up // Для development режима
make prod-migrate-up // Для production режима
```

Сервис готов к работе.

## API методы

Основные API методы для работы с сервисом

### Задачи

1. Создание задачи

```bash
curl -X POST http://localhost:${PORT}/todos/create \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","description":"2 liters"}'
```

2. Получение списка задач

```bash
curl http://localhost:${PORT}/todos
```

3. Получение одной задачи

```bash
curl http://localhost:${PORT}/todos/{id}
```

4. Обновление задачи

```bash
curl -X PATCH http://localhost:${PORT}/todos/{id} \
  -H "Content-Type: application/json" \
  -d '{"is_completed":true}'
```

5. Удаление задачи

```bash
curl -X DELETE http://localhost:${PORT}/todos/{id}
```

### Системные

1. Состояние сервиса

```bash
curl http://localhost:${PORT}/health
```

## Makefile

Основные команды `Makefile`

- `dev-up` (`prod-up`) - запуск сервиса в соответствующем режиме
- `dev-stop` (`prod-stop`) - остановка сервиса
- `migrate-create` - создание файла миграции (только для `development` режима)
- `dev-migrate-up` (`prod-migrate-up`) - накат миграций
- `dev-migrate-down` (`prod-migrate-down`) - откат последней миграций
- `tests` - запуск тестов
- `help` - вызов справки
