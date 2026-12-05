# Мой ритм

Личный планер для учёбы, творчества, вокала и повседневных дел.

## Запуск

С Node.js 24:

```sh
cd frontend
npm ci
npm run dev
```

Команда `npm run build` создаёт статический сайт в `frontend/dist`.

Production работает на https://diary.ysapunova.ru. GitHub Actions проверяет frontend и Go API для pull request, а при пуше в `main` собирает оба образа в GHCR и обновляет их теги в `pxc1984/homelab`; дальше Argo CD выкатывает новую версию в k3s.

Локальная проверка production-образа:

```sh
docker build -t digital-diary frontend
docker run --rm -p 8080:8080 digital-diary
```

## Данные

После входа или регистрации `frontend/src/store.js` загружает и сохраняет состояние через Go API. JWT передаётся в `Authorization: Bearer`; дневник каждого аккаунта хранится отдельно в PostgreSQL. При первом входе существующее локальное состояние один раз переносится в пустой серверный дневник. Расписание можно добавить из файла `.ics` во вкладке «Неделя».

Backend находится в `backend` и использует слоистую структуру `backend-rest-go`. Его API и переменные окружения описаны в `backend/README.md` и `backend/.env.example`.
