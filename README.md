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

Production работает на https://diary.ysapunova.ru. GitHub Actions проверяет сборку для pull request, а при пуше в `main` собирает образ в GHCR и обновляет его тег в `pxc1984/homelab`; дальше Argo CD выкатывает новую версию в k3s.

Локальная проверка production-образа:

```sh
docker build -t digital-diary frontend
docker run --rm -p 8080:8080 digital-diary
```

## Данные

`frontend/src/store.js` предоставляет приложению интерфейс `load/save`. По умолчанию адаптер пишет в `localStorage`. Записи привязаны к браузеру и адресу сайта. Для переноса используются экспорт и импорт в настройках дневника. Расписание можно добавить из файла `.ics` во вкладке «Неделя».

`backend/Dockerfile` собирает базовый образ для будущего отдельного сервера. Для работы дневника сейчас достаточно статического сайта.
