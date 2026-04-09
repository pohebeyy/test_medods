# Task Service

Сервис управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск

```bash
docker compose down -v
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Важно: SQL-файлы из `migrations/*.up.sql` подключаются в `docker-entrypoint-initdb.d` и применяются только при инициализации пустого volume. Поэтому для применения новой схемы нужен `down -v`.

## Swagger

- UI: `http://localhost:8080/swagger/`
- OpenAPI JSON: `http://localhost:8080/swagger/openapi.json`

## API

Базовый префикс:

```text
/api/v1
```

Маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks?on_date=YYYY-MM-DD`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Периодичность задач

Поле `recurrence` поддерживает режимы:

- `none` - без периодичности (по умолчанию)
- `daily` - каждый `n`-й день
- `monthly` - каждый месяц в указанное число (1-30)
- `specific_dates` - только в указанные даты
- `month_day_parity` - только в четные или нечетные дни месяца

Пример `POST /api/v1/tasks`:

```json
{
  "title": "Обход пациентов",
  "description": "Утренний обход",
  "status": "new",
  "recurrence": {
    "type": "daily",
    "daily_interval": 2,
    "start_date": "2026-04-01"
  }
}
```

Пример фильтрации задач на дату:

```text
GET /api/v1/tasks?on_date=2026-04-10
```

## Принятые предположения

- Если `recurrence` не передан, используется `type=none`.
- Для `daily`:
  - `daily_interval` обязателен и должен быть `> 0`.
  - `start_date` опционален; если не задан, используется текущая дата сервера (UTC).
- Для `monthly` разрешены только значения `monthly_day` от 1 до 30.
- Для `specific_dates` список дат обязателен, дубликаты автоматически удаляются.
- Для `month_day_parity` обязательное значение: `even` или `odd`.
- Фильтрация `on_date` в `GET /tasks` возвращает только задачи, расписание которых активно на эту дату.

