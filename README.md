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

## MCP для ИИ-агента

MCP Server доступен по адресу `https://diary.ysapunova.ru/mcp` через Streamable HTTP. После подключения агент получает инструкции и схемы через `initialize` и `tools/list`; руководство также доступно инструментом `diary_get_documentation` и ресурсами `diary://guide` и `diary://schema`.

Агент вызывает `diary_login` с логином и паролем пользователя, затем передаёт полученный JWT аргументом `access_token` в остальные инструменты. Для планирования есть чтение, создание, изменение и удаление задач и целей. `diary_get_state` и `diary_replace_state` охватывают остальные разделы дневника; записи проверяются серверным валидатором и используют версию состояния для защиты от конкурентного перезаписывания.
