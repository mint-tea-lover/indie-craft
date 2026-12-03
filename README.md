# Indie Craft

Indie Craft – API для поиска участников в небольшие игровые проекты. Владелец публикует вакансии и рассматривает отклики. Кандидат может найти вакансию по специальности, доступным часам в неделю и навыкам из профиля. При подборе API показывает совпавшие навыки и сортирует вакансии по числу совпадений.

Стек – Go, PostgreSQL, Goose и Swagger UI.

## Запуск

Понадобится запущенный Docker с Compose и поддержкой Linux-контейнеров. Для первой сборки и загрузки Swagger UI нужен интернет.

```sh
git clone https://github.com/mint-tea-lover/indie-craft.git
cd indie-craft
docker compose up --build -d
```

Compose запускает PostgreSQL, применяет миграции, заполняет справочники и запускает API.

Откройте [Swagger UI](http://localhost:8080/docs/). Для быстрой проверки выполните `GET /positions` через **Try it out -> Execute**. Для защищённых запросов зарегистрируйтесь через `POST /auth/register` и войдите через `POST /auth/login` в той же вкладке. [Спецификация OpenAPI](http://localhost:8080/openapi.yaml)

Чтобы остановить контейнеры с сохранением данных, выполните `docker compose down`.
