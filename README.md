# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}/schedule?from=YYYY-MM-DD&to=YYYY-MM-DD`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Периодичность задач

Для `POST /api/v1/tasks` и `PUT /api/v1/tasks/{id}` можно передать объект `recurrence`.

Поддерживаемые типы:
- `daily` — каждый `daily_every`-й день.
- `monthly_day` — на указанное `monthly_day` число месяца (от 1 до 30).
- `specific_dates` — только на даты из `specific_dates` (`YYYY-MM-DD`).
- `even_odd_days` — только четные или нечетные дни месяца (`day_parity`: `even`/`odd`).

Пример:

```json
{
  "title": "Ежедневный обзвон",
  "description": "Проверить статус заявок",
  "status": "new",
  "recurrence": {
    "type": "daily",
    "daily_every": 1
  }
}
```

Маршрут `GET /api/v1/tasks/{id}/schedule` возвращает сгенерированные даты задачи в указанном диапазоне.
Расчет периодичности выполняется в таймзоне `UTC+3`.

## Принятые допущения

- **Модель хранения:** настройки периодичности сохраняются в поле `recurrence` (тип `JSONB`) в записи задачи.
- **Область ответственности сервиса:** API отвечает за прием и валидацию настроек, а также за расчет дат в заданном диапазоне. Автоматическое создание задач по расписанию (cron/worker) в текущую версию не включено.
- **Формат даты:** во входных и выходных данных используется формат `YYYY-MM-DD`, без времени суток.
- **Поведение `specific_dates`:** даты обрабатываются в том виде, в котором переданы клиентом; автоматическая дедупликация списка в текущей версии не применяется.
- **Поведение `even_odd_days`:** четность определяется по числу месяца (1, 2, 3, ...), без учета дня недели.
- **Задачи без периодичности:** если `recurrence` не задан, задача считается непериодической; запрос расписания для такой задачи возвращает пустой список дат.
