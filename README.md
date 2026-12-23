# FSchedule — семейное расписание

Сервис для ведения общего и личного расписания членов семьи. В репозитории два приложения:
REST API на Go и простая веб-панель на Vue 3 для ручной проверки этого API.

## Идея

Практически все большие семьи используют для создания расписания обычные приложения
наподобие Google Calendar или, того хуже, делают его в Excel. Данный проект призван упростить
работу многодетным матерям и всем, исполняющим сходные функции. Функционал позволит как
организовывать общее расписание большой семьи, так и вести личное каждому из её членов.

### Планирующийся функционал

1. Добавление детей и взрослых в семейную группу (со специальными аккаунтами)
2. Добавление события (урока, кружка, повторяющегося или нет) в расписание конкретного ребёнка
3. Система будет формировать расписание в интерфейсе, файлы pdf и ics
4. Каждому событию в расписании ребёнка будет при необходимости присваиваться свободный в это время взрослый, который будет отвозить и забирать ребёнка

## Структура репозитория

```
.
├── backend/                  # Go-сервис
│   ├── api/                  # HTTP-обработчики, роутер, middleware
│   ├── database/             # репозитории и модели (pgx)
│   ├── migrations/           # SQL-миграции (golang-migrate)
│   ├── api.yml               # OpenAPI-описание API
│   ├── main.go               # точка входа
│   ├── tokens.go             # JWT (пока не подключён к роутеру)
│   ├── go.mod, go.sum
│   └── Dockerfile
├── frontend/                 # Vue 3 + Vite — панель проверки API
│   ├── src/components/       # вкладки «Пользователи», «Дети», «Семьи», «События», «Журнал»
│   ├── src/api.js            # fetch-клиент и журнал запросов
│   ├── nginx.conf            # проксирование /api на backend в Docker
│   ├── Dockerfile
│   └── package.json
├── docker-compose.yml        # db, migrate, app (backend), frontend
├── .github/workflows/go.yml  # CI: backend + frontend
└── .env.example              # пример переменных окружения
```

Go-модуль по-прежнему называется `FSchedule`, поэтому импорты `FSchedule/api` и
`FSchedule/database` менять не пришлось. Все пути в `docker-compose.yml` и CI обновлены
под новое расположение.

## Запуск через Docker

```bash
cp .env.example .env    # при необходимости измените DB_USER, DB_PASSWORD, DB_NAME
docker compose up -d --build
```

После старта:

| Сервис | Адрес |
| --- | --- |
| Веб-панель (frontend) | http://localhost:3000 |
| REST API (backend) | http://localhost:8081/api/v1 |

Сервис `migrate` накатывает миграции из `backend/migrations`, затем стартует `app`
(собран из `backend/`). `frontend` — nginx: отдаёт собранный Vue и проксирует `/api` на
`app:8080`.

На хост API публикуется на порту `APP_HOST_PORT` (по умолчанию `8081`): порт `8080` на
хосте часто занят другими сервисами. Если он свободен, задайте `APP_HOST_PORT=8080` в
`.env` и перезапустите `docker compose up -d`. Внутри docker-сети backend всё равно
слушает `8080`, поэтому фронтенд и nginx работают независимо от этого параметра.

```bash
docker compose down       # остановить
docker compose down -v    # остановить и удалить данные PostgreSQL
```

## Локальный запуск

### Backend

Нужен запущенный PostgreSQL с применёнными миграциями из `backend/migrations`.

```bash
cd backend
export DATABASE_URL="postgres://go_user:machine_banana@localhost:5432/f_schedule?sslmode=disable"
go run .
```

Сервер слушает `:8080` (порт можно переопределить через `APP_PORT`). Если `DATABASE_URL`
не задан, используется значение по умолчанию для локальной БД.

### Frontend

```bash
cd frontend
npm ci
npm run dev
```

Vite откроет http://localhost:5173 и проксирует `/api` на `http://localhost:8080`.
Если backend запущен в Docker (хост-порт 8081), укажите
`VITE_PROXY_TARGET=http://localhost:8081`. Переменные для dev-режима можно задать в
`frontend/.env.local`:

- `VITE_PROXY_TARGET` — куда проксировать `/api` (по умолчанию `http://localhost:8080`);
- `VITE_API_BASE` — базовый путь API, если фронтенд обращается к нему напрямую
  (по умолчанию `/api/v1`).

Production-сборка: `npm run build` (результат в `frontend/dist`).

## Что умеет frontend

Простая панель для проверки работоспособности API без Postman/curl:

- **Пользователи** — список (с точным фильтром `username`), получение по ID, создание,
  переименование (PATCH) и удаление.
- **Дети** — список с фильтрами `name`, `user_id`, `family_id`, получение по ID, создание,
  изменение и удаление.
- **Семьи** — список с фильтрами `name`, `admin_id`, получение по ID, создание,
  переименование, смена администратора и удаление.
- **События** — список с фильтрами `name`, `child_id`, `repeat`, получение по ID, создание
  (дата/время вводятся в локальном формате и отправляются в RFC3339), изменение и удаление.
  Коды `repeat`: `0` — без повторения, `1` — год, `2` — месяц, `3` — неделя, `4` — день.
- **Журнал** — последние 100 запросов: метод, путь, статус, длительность, тело запроса и
  ответа; ошибки показываются и на самой вкладке.
- Индикатор доступности API в шапке.

Типичный сценарий проверки: создать пользователя → создать семью с его `admin_id` →
создать ребёнка с его `user_id` и `family_id` → создать событие с `child_id` →
изменить/удалить сущности. Кнопка «Изменить» в строке таблицы заполняет форму
редактирования.

## API

Базовый префикс — `/api/v1`. Подробное описание лежит в `backend/api.yml`.

| Ресурс | Запросы |
| --- | --- |
| Пользователи | `GET /users?username=`, `GET /users/{id}`, `POST /users`, `PATCH /users/{id}`, `DELETE /users/{id}` |
| Дети | `GET /children?name=&user_id=&family_id=`, `GET /children/{id}`, `POST /children`, `PATCH /children/{id}`, `DELETE /children/{id}` |
| Семьи | `GET /families?name=&admin_id=`, `GET /families/{id}`, `POST /families`, `PATCH /families/{id}`, `DELETE /families/{id}` |
| События | `GET /events?name=&child_id=&repeat=&start_at=&end_at=`, `GET /events/{id}`, `POST /events`, `PATCH /events/{id}`, `DELETE /events/{id}` |

Примеры тел запросов:

```json
{ "username": "alice" }
```

```json
{ "name": "Маша", "user_id": 1, "family_id": 1 }
```

```json
{ "name": "Ивановы", "admin_id": 1 }
```

```json
{
  "name": "Футбол",
  "child_id": 1,
  "start_at": "2026-12-23T18:00:00+03:00",
  "end_at": "2026-12-23T19:00:00+03:00",
  "repeat": 3
}
```

`family_id` у ребёнка необязателен (сохраняется как `NULL`); он ссылается на семью из
`/families`. `admin_id` семьи — ID пользователя-администратора. Удаление семьи каскадно
удаляет её детей и их события. `POST /users` принимает
`{"username": "..."}` в JSON-теле; для совместимости со старым кодом поддерживается и
`?username=`. Фильтры списков — точное совпадение; без фильтров возвращаются все записи.

## Тесты и сборка

```bash
cd backend
go build ./...
go vet ./...
go test ./api -count=1   # endpoint-тесты с моками, без БД и Docker
go test ./...            # плюс тесты database на testcontainers
```

Endpoint-тесты лежат в `backend/api/handlers_*_test.go`. Они поднимают настоящий
chi-роутер через `httptest` и подменяют репозитории моками (`backend/api/mock`) через
интерфейсы из `backend/api/store.go`, поэтому не требуют PostgreSQL и Docker.

Тесты `database` используют testcontainers, поэтому для полного `go test ./...` нужен
запущенный Docker (скачается образ `postgres:16-alpine`).

```bash
cd frontend
npm ci
npm run build
```

## Используемые библиотеки

- **Backend:** chi (router), pgx (PostgreSQL), golang-migrate, testify + testcontainers (тесты),
  golang-jwt (JWT, пока не подключён).
- **Frontend:** Vue 3 (Composition API), Vite.

## Примечания по изменениям

При переносе сервиса в `backend/` попутно исправлены баги, мешавшие проверять API из
интерфейса:

- `main.go` читал `DATABASEq_URL` вместо `DATABASE_URL`, из-за чего Docker-запуск не
  подключался к БД; добавлена поддержка `APP_PORT`.
- добавлен обработчик `GET /api/v1/users` (был описан в `api.yml`, но не зарегистрирован
  в роутере);
- `GET /api/v1/events` без фильтров теперь возвращает все события, а не `400`;
- `children.family_id` корректно читается при `NULL`, а ребёнка можно создать без семьи;
  исправлен фильтр по `family_id`;
- для несуществующих/некорректных ID возвращаются JSON-ошибки с `404`/`400`;
- коды ответов `PATCH` (200) и `DELETE` (204) приведены к `api.yml`;
- `POST /api/v1/users` дополнительно понимает JSON-тело из `api.yml`.
- при нарушении внешнего ключа (`user_id`, `family_id`, `child_id`, `admin_id`) API
  возвращает `400` с сообщением `... does not exist` вместо `500`;
- во вкладке «Дети» `family_id` выбирается из списка существующих семей.
