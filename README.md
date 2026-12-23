# FSchedule — семейное расписание

REST API на Go и минимальный Vue 3 + Vite фронтенд для ведения расписания детей семьи.

## Структура

- `backend/` — Go-сервис: chi, pgx/PostgreSQL, миграции golang-migrate, JWT.
  - `api/auth.go` — регистрация, вход, проверка JWT;
  - `api/access.go` — ограничение данных семьёй текущего администратора;
  - `api/handlers_*.go` — HTTP-обработчики семей, детей и событий;
  - `api/*_test.go` — endpoint-тесты с моками репозиториев;
  - `api.yml` — OpenAPI-описание;
  - `migrations/` — SQL-миграции, включая `000003_add_auth`;
  - `Dockerfile`.
- `frontend/` — Vue 3 + Vite:
  - `src/App.vue` — вход/регистрация, расписание и управление семьёй;
  - `src/schedule.js` — периоды месяц/неделя/день и разворачивание повторов;
  - `src/api.js` — API-клиент с JWT в `Authorization: Bearer ...`;
  - `Dockerfile`, `nginx.conf`.
- `docker-compose.yml` — PostgreSQL, миграции, backend, frontend.
- `.env.example` — пример переменных окружения.

## Запуск

```bash
cp .env.example .env
docker compose up -d --build
```

- Веб-интерфейс: http://localhost:3000
- API: http://localhost:8081/api/v1 (хост-порт задаётся `APP_HOST_PORT` в `.env`)
- `JWT_SECRET` — секрет подписи токенов (обязательно замените в production).
- Миграции применяются сервисом `migrate` перед запуском backend.

Локально: `cd backend && go run .` (нужен PostgreSQL и применённые миграции) и
`cd frontend && npm ci && npm run dev` (Vite проксирует `/api` на `localhost:8080`).

## Авторизация

```http
POST /api/v1/auth/register   {"username":"alice","password":"secret"}
POST /api/v1/auth/login      {"username":"alice","password":"secret"}
```

Оба возвращают `201`/`200` и JSON `{"token":"<jwt>","user":{"id":1,"username":"alice"}}`.
Пароль хранится как bcrypt-хеш. Токен — HS256 JWT, срок действия 24 часа.

Все остальные запросы `/api/v1/*` требуют заголовок
`Authorization: Bearer <token>`; без него — `401`.

Доступ ограничен семьёй, в которой текущий пользователь является администратором:

- `GET /families` возвращает только его семью (или `[]`);
- `POST /families {"name":"..."}` создаёт семью; вторая семья — `409`;
- `children` и `events` возвращают/изменяют только детей и события его семьи;
  `user_id`, `family_id` при создании ребёнка и `child_id` события проверяются на сервере;
- чужой ресурс по ID отвечает `404`.

## Основные запросы

| Метод | Путь | Назначение |
| --- | --- | --- |
| POST | `/auth/register`, `/auth/login` | регистрация / JWT |
| GET | `/families` | семья текущего администратора |
| POST | `/families` | создать семью (только одну) |
| GET, POST | `/children` | дети своей семьи / добавить ребёнка `{"name":"Маша"}` |
| PATCH, DELETE | `/children/{id}` | переименовать / удалить ребёнка |
| GET, POST | `/events` | события своей семьи / создать событие |
| PATCH, DELETE | `/events/{id}` | изменить / удалить событие |
| GET | `/events/{id}`, `/children/{id}` | получить запись по ID |

```json
{
  "name": "Футбол",
  "child_id": 1,
  "start_at": "2026-12-23T18:00:00+03:00",
  "end_at": "2026-12-23T19:00:00+03:00",
  "repeat": 3
}
```

`repeat`: `0` — нет, `1` — год, `2` — месяц, `3` — неделя, `4` — день.
Фильтры `GET /events`: `name`, `child_id`, `repeat`, `start_at`, `end_at`.
Подробности — в `backend/api.yml`.

## Frontend

- вход и регистрация;
- после входа — таблица расписания семьи на **месяц / неделю / день**
  (с разворачиванием повторяющихся событий), навигация по датам;
- создание единственной семьи, если её ещё нет;
- добавление, переименование и удаление детей;
- добавление, изменение и удаление событий.

Токен хранится в `localStorage`; при `401` пользователь выходит на экран входа.

## База данных (GoLand / psql)

С этой машины PostgreSQL доступен на `127.0.0.1:5433` (порт задаёт `DB_HOST_PORT`,
внутри Docker — `db:5432`). Для GoLand: окно Database → `+` → Data Source →
PostgreSQL и параметры:

- Host: `localhost`, Port: `5433`
- User: `go_user`, Password: `machine_banana`, Database: `f_schedule`
- JDBC URL: `jdbc:postgresql://localhost:5433/f_schedule`

Затем Download missing driver files → Test Connection → OK. Таблицы — в схеме `public`.
Быстро из терминала: `PGPASSWORD=machine_banana psql -h 127.0.0.1 -p 5433 -U go_user -d f_schedule`.

## Тесты

```bash
cd backend
go test ./api -count=1   # endpoint-тесты с моками, без БД/Docker
go test ./...            # плюс database-тесты на testcontainers
```

API-тесты поднимают настоящий chi-роутер через `httptest` и подменяют репозитории
моками (`backend/api/mock`). Покрыты JWT register/login, middleware, ограничение данных
семьёй, CRUD детей/событий/семьи. Database-тесты проверяют хеш пароля, уникальность
семьи на администратора и остальные репозитории.

```bash
cd frontend
npm run build
```
