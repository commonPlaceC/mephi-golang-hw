# RuBank — банковский REST API

Учебный backend-сервис на Go для работы со счетами, картами, кредитами и финансовой аналитикой. Проект реализует многослойную архитектуру и интеграции с ЦБ РФ (SOAP) и SMTP.

## Стек

- Go 1.23+
- PostgreSQL 17 + pgcrypto
- gorilla/mux, JWT, logrus
- PGP + HMAC + bcrypt для защиты данных

## Запуск

### 1. База данных

```bash
docker compose up -d
```

PostgreSQL поднимается на порту **5433** (чтобы не конфликтовать с другими проектами).

### 2. Конфигурация

```bash
chmod +x tools/init_env.sh
./tools/init_env.sh
```

Скрипт создаст `.env` и сгенерирует PGP-ключи в `pgpkeys/`.

### 3. Сервер

```bash
go run ./cmd/server/
```

По умолчанию API доступен на `http://localhost:8081`.

## Документация API

- Swagger UI: http://localhost:8081/docs/index.html
- OpenAPI JSON: http://localhost:8081/docs/doc.json

Для защищённых методов: **Authorize** → `Bearer <токен>`.

Перегенерация Swagger после изменения аннотаций:

```bash
swag init -g cmd/server/main.go -o apidocs --parseDependency --parseInternal
```

## Основные эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/register` | Регистрация |
| POST | `/login` | Получение JWT |
| POST | `/accounts` | Создание счёта |
| POST | `/accounts/{id}/deposit` | Пополнение |
| POST | `/transfer` | Перевод |
| POST | `/cards` | Выпуск карты |
| POST | `/credits` | Оформление кредита |
| GET | `/analytics` | Аналитика |
| GET | `/accounts/{id}/predict` | Прогноз баланса |
| GET | `/rates/central` | Ставка ЦБ РФ + маржа |

Формат ответа: `{"payload": ...}` при успехе, `{"message": "..."}` при ошибке.

## Структура проекта

```
cmd/server/           — точка входа
internal/
  adapters/           — внешние интеграции (ЦБ РФ, SMTP)
  jobs/               — фоновые задачи (списание кредитов)
  security/           — JWT, PGP, HMAC, bcrypt
  handler/            — HTTP-слой (разбит по доменам)
  service/            — бизнес-логика
  repository/         — работа с PostgreSQL
  models/             — сущности, DTO, валидация
dbschema/             — SQL-схема
apidocs/              — Swagger
tools/                — вспомогательные скрипты
```

## Безопасность

- Пароли и CVV: bcrypt
- Номер и срок карты: PGP + HMAC-SHA256
- Доступ к счетам и картам проверяется по владельцу
