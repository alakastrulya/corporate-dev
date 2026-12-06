# Habit Tracker API (Go) — midterm

REST API для трекера привычек на **Go**: регистрация и вход по JWT, защита от CSRF, роли `user` / `admin`, учёт выполнения привычек. Есть мониторинг (**Prometheus + Grafana**) и централизованные логи (**ELK: Elasticsearch + Logstash + Kibana**).

## Технологии

| Что | Чем |
|---|---|
| Язык | Go 1.25 |
| Роутинг | gorilla/mux |
| База данных | PostgreSQL + GORM (таблицы создаются через `AutoMigrate`) |
| Аутентификация | JWT (golang-jwt), пароли — bcrypt |
| Защита | CSRF (cookie + заголовок `X-CSRF-Token`), CORS, recovery от паник |
| Валидация | go-playground/validator |
| Логи | `log/slog` в JSON → `logs/app.log` (ротация lumberjack) → Logstash → Elasticsearch → Kibana |
| Метрики | expvar → `/metrics` в формате Prometheus → Grafana, правила алертов |

## Структура

```
main.go             # запуск: .env, БД, миграции, middleware, сервер :8080
config/db.go        # подключение к PostgreSQL
models/             # User, Habit, HabitLog, AdminLog (GORM)
controllers/        # auth, habits, admin, логи
routes/routes.go    # все маршруты
middleware/         # JWT, AdminOnly, CSRF, CORS, логирование, recovery, метрики
utils/              # JWT, логгер, JSON-ответы
validation/         # валидация входных данных
docker-compose.yml  # Elasticsearch, Logstash, Kibana, Prometheus, Grafana
prometheus.yml      # сбор метрик с приложения
alert.rules.yml     # алерты: высокий процент ошибок, высокая задержка
logstash/           # пайплайн Logstash: app.log → Elasticsearch
```

## API

Базовый адрес: `http://localhost:8080`

**Публичные**

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/csrf-token` | получить CSRF-токен (ставит cookie `csrf_token`) |
| POST | `/api/auth/register` | регистрация: `username`, `email`, `password` (мин. 8) |
| POST | `/api/auth/login` | вход: `email`, `password` → JWT-токен |
| GET | `/metrics` | метрики для Prometheus |
| GET | `/debug/vars` | метрики expvar |

**Для вошедших** — заголовок `Authorization: Bearer <token>`; для POST/PUT/DELETE ещё `X-CSRF-Token` (тот же, что в cookie)

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/habits` | мои привычки |
| POST | `/api/habits` | создать привычку |
| PUT | `/api/habits/{id}` | изменить |
| DELETE | `/api/habits/{id}` | удалить |
| POST | `/api/habits/{id}/complete` | отметить выполнение (`date`) |
| POST | `/api/logs` | записать действие в журнал |

**Только для админа** (`role = admin`)

| Метод | Путь | Описание |
|---|---|---|
| GET | `/api/admin/logs` | журнал действий |
| GET | `/api/admin/users` | все пользователи |
| GET | `/api/admin/users/{id}` | пользователь по id |
| POST | `/api/admin/users` | создать пользователя |
| PUT | `/api/admin/users/{id}` | изменить пользователя |
| DELETE | `/api/admin/users/{id}` | удалить пользователя |
| POST | `/api/admin/promote/{id}` | сделать пользователя админом |

## Запуск

1. Создать базу PostgreSQL (например, `habitdb`).
2. Скопировать `.env.example` в `.env` и вписать свои значения:
   ```bash
   cp .env.example .env
   ```
3. Запустить API:
   ```bash
   go mod download
   go run .
   ```
   Сервер поднимется на `http://localhost:8080`, таблицы создадутся сами.
4. Мониторинг и логи (нужен Docker):
   ```bash
   docker compose up -d
   ```

| Сервис | Адрес |
|---|---|
| API | http://localhost:8080 |
| Prometheus | http://localhost:9090 (собирает метрики с `host.docker.internal:8080`) |
| Grafana | http://localhost:3000 (логин `admin` / `admin`) |
| Kibana | http://localhost:5601 (индекс `go-logs-*`) |
| Elasticsearch | http://localhost:9200 |

## Метрики и алерты

Приложение считает через expvar и отдаёт на `/metrics`:
- `requests_total` — всего запросов;
- `requests_errors_total` — запросов с ошибкой;
- `response_time_ms_avg` — среднее время ответа, мс.

Правила в `alert.rules.yml`:
- **HighErrorRate** — `rate(requests_errors_total[5m]) > 0.1` дольше 2 минут (critical);
- **HighLatency** — `response_time_ms_avg > 200` дольше 5 минут (warning).

## Заметки

- Файл `.env` с настоящими паролями в репозиторий не добавлен — только шаблон `.env.example`.
- Чтобы Prometheus загружал `alert.rules.yml`, его нужно подключить в `prometheus.yml` (`rule_files`) и смонтировать в контейнер — сейчас файл лежит отдельно.
- CORS разрешает фронтенд на `http://localhost:3000`, а Grafana по умолчанию тоже на порту 3000 — при одновременном запуске одному из них нужен другой порт.
