# Subscription Service

REST API сервис для управления подписками с поддержкой PostgreSQL, Docker и автоматическими миграциями.  

---

## Структура проекта

```

.
├── cmd/app/main.go          # Точка входа
├── internal/
│   ├── api/v1/              # HTTP роутеры и обработчики
│   ├── core/                # Сущности, валидаторы, конфиги
│   ├── repositories/        # Репозитории для работы с БД
│   ├── services/            # Бизнес-логика
│   ├── utils/               # Вспомогательные функции
│   └── app_logger/          # Логирование
├── migrations/              # SQL миграции
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── .env.example                     # Пример переменных окружения

````

---

## Требования

- Go 1.23+
- Docker
- Docker Compose
- PostgreSQL (автоматически поднимается через Docker)

---

## Установка

1. Клонируем репозиторий:

```bash
git clone <repo_url>
cd TaskTestEffectiveMobileSecond
````

2. Создаем файл `.env` с параметрами окружения:

```env
DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=Subscription

SERVER_PORT=8080

LOG_LEVEL=debug
```

---

## Запуск через Docker

```bash
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

Swagger UI: `http://localhost:8080/swagger/index.html`

> Все миграции выполняются автоматически при старте приложения.

---

## Локальный запуск (без Docker)

```bash
go run cmd/app/main.go
```

---

## API Endpoints

| Метод  | Путь                                               | Описание                                   |
| ------ | -------------------------------------------------- | ------------------------------------------ |
| GET    | `/api/v1/subscription/test`                        | Тестовый эндпоинт, проверка работы сервиса |
| POST   | `/api/v1/subscription/create-subscription`         | Создание новой подписки                    |
| GET    | `/api/v1/subscription/get-subscription`            | Получение подписки по UUID                 |
| DELETE | `/api/v1/subscription/delete-subscription`         | Удаление подписки по UUID                  |
| PUT    | `/api/v1/subscription/update-subscription`         | Обновление подписки                        |
| GET    | `/api/v1/subscription/get-subscriptions-paginated` | Получение списка подписок с пагинацией     |
| GET    | `/api/v1/subscription/calc-subscriptions`          | Расчет суммы подписок по фильтрам          |

Swagger UI предоставляет документацию с примерами запросов и ответов.

---

## Формат даты

* Все даты указываются в формате `MM-YYYY`.
* Если `end_date` не указан, используется значение `start_date`.

---

## Логирование

Используется `zap.Logger`. Уровень логирования задается через переменную окружения `LOG_LEVEL`:

* `debug`
* `info`
* `warn`
* `error`

---

## Стандарты кода

* `go fmt` и `goimports` для форматирования

---

