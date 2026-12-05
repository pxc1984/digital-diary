# Digital Diary backend

Go API с SQLite по умолчанию и поддержкой Postgres.

## Запуск

```sh
cp .env.example .env
# Задайте JWT_SECRET в .env или окружении; пустое значение запрещено.
set -a; . ./.env; set +a
go run . web
```

Команды: `web` запускает сервер и миграции, `migrate` только применяет миграции, `healthcheck` проверяет `/api/health`.

Для Postgres:

```sh
export DB_TYPE=postgres
export DB_DSN='postgres://user:password@localhost:5432/diary?sslmode=disable'
```

Не добавляйте реальные DSN и `JWT_SECRET` в репозиторий.

## API

- `POST /api/v1/auth/register` — `201`, `{"token":"..."}`; дубликат логина — `409`.
- `POST /api/v1/auth/login` — `200`, `{"token":"..."}`; неверные учётные данные — `401`.
- `GET /api/v1/state` — сырой JSON или `404` до первого сохранения.
- `PUT /api/v1/state` — сырой JSON, `204`; невалидный дневник — `422`.
- `GET /api/health` — состояние API и БД.

Для state нужен `Authorization: Bearer <token>`. Максимальный размер тела — 12 MiB. JWT использует HS256, `JWT_TTL` задаётся в формате Go duration и по умолчанию равен `720h`.

## Проверка

```sh
go fmt ./...
go vet ./...
go test ./...
```

Тесты используют временную SQLite БД. Для Postgres миграции и upsert используют совместимый SQL; параметры подключения берутся из `DB_TYPE` и `DB_DSN`.
