# FSchedule frontend

Простая панель на Vue 3 + Vite для ручной проверки REST API FSchedule.

## Запуск в dev-режиме

```bash
npm ci
npm run dev
```

Откройте http://localhost:5173. Запросы к `/api` проксируются Vite на
`http://localhost:8080`, поэтому backend должен быть запущен.

## Сборка

```bash
npm run build
npm run preview
```

## Переменные окружения

Скопируйте `.env.example` в `.env.local` при необходимости:

| Переменная | По умолчанию | Назначение |
| --- | --- | --- |
| `VITE_API_BASE` | `/api/v1` | Базовый путь API (используется клиентом) |
| `VITE_PROXY_TARGET` | `http://localhost:8080` | Цель проксирования `/api` в dev-режиме |

## Docker

Из корня репозитория: `docker compose up -d --build`, панель будет доступна на
http://localhost:3000. Nginx отдаёт `dist` и проксирует `/api` на `app:8080`.
