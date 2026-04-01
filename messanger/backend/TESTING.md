# Testing Guide

## Юнит-тесты

### Запуск всех тестов

```bash
go test ./... -v
```

### Запуск тестов с покрытием

```bash
go test ./... -cover
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Запуск тестов по пакетам

```bash
# Domain тесты
go test ./internal/domain/... -v

# Infrastructure тесты
go test ./internal/infrastructure/... -v

# JWT тесты
go test ./internal/infrastructure/jwt/... -v

# Storage тесты
go test ./internal/infrastructure/storage/... -v
```

## Интеграционное тестирование

### Подготовка

1. Запустите PostgreSQL:
```bash
make docker-up
```

2. Примените миграции:
```bash
make migrate-up
```

3. Запустите сервер:
```bash
make run
```

### Ручное тестирование через grpcurl

#### Установка grpcurl

```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

#### Автоматический тест-скрипт

```bash
./test_api.sh
```

Этот скрипт автоматически:
- Регистрирует двух пользователей
- Тестирует логин
- Получает профили
- Обновляет профиль
- Ищет пользователей
- Тестирует аутентификацию
- Получает список диалогов

#### Ручные тесты

**1. Регистрация пользователя**

```bash
grpcurl -plaintext -d '{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123"
}' localhost:50051 messenger.MessengerService/Register
```

Ответ:
```json
{
  "accessToken": "eyJhbGc...",
  "user": {
    "id": "uuid",
    "username": "testuser",
    "email": "test@example.com",
    ...
  }
}
```

Сохраните `accessToken` для дальнейших запросов.

**2. Логин**

```bash
grpcurl -plaintext -d '{
  "username": "testuser",
  "password": "password123"
}' localhost:50051 messenger.MessengerService/Login
```

**3. Получить профиль пользователя**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"user_id": "USER_UUID"}' \
  localhost:50051 messenger.MessengerService/GetUser
```

**4. Обновить профиль**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "display_name": "John Doe",
    "bio": "Software Developer"
  }' localhost:50051 messenger.MessengerService/UpdateProfile
```

**5. Поиск пользователей**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "query": "john",
    "limit": 10
  }' localhost:50051 messenger.MessengerService/SearchUsers
```

**6. Отправить сообщение (требует checker JWT)**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "recipient_id": "RECIPIENT_UUID",
    "text_content": "Hello!",
    "checker_jwt": "CHECKER_JWT_TOKEN"
  }' localhost:50051 messenger.MessengerService/SendMessage
```

**7. Получить сообщения**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "conversation_id": "CONVERSATION_UUID",
    "limit": 50,
    "before_timestamp": 0
  }' localhost:50051 messenger.MessengerService/GetMessages
```

**8. Получить список диалогов**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "limit": 20,
    "offset": 0
  }' localhost:50051 messenger.MessengerService/GetConversations
```

**9. Получить конкретный диалог**

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "conversation_id": "CONVERSATION_UUID"
  }' localhost:50051 messenger.MessengerService/GetConversation
```

## Тестирование с Checker Service

Для полного тестирования отправки сообщений нужен работающий checker service.

### Процесс:

1. **Запустите checker service** (должен быть реализован отдельно)

2. **Получите checker JWT**:
   - Отправьте сообщение на checker service
   - Получите подписанный JWT

3. **Отправьте сообщение на messenger backend**:
```bash
grpcurl -plaintext \
  -H "authorization: Bearer USER_JWT" \
  -d '{
    "recipient_id": "RECIPIENT_UUID",
    "text_content": "Hello!",
    "checker_jwt": "CHECKER_SIGNED_JWT"
  }' localhost:50051 messenger.MessengerService/SendMessage
```

### Структура Checker JWT

Checker JWT должен содержать:
```json
{
  "message_id": "uuid",
  "checker_id": "uuid",
  "sender_id": "uuid",
  "recipient_id": "uuid",
  "content": {...},
  "comment": "validation comment",
  "iat": 1234567890,
  "exp": 1234567890,
  "iss": "checker-service"
}
```

## Проверка ошибок

### Тест без токена (должен вернуть ошибку)

```bash
grpcurl -plaintext \
  -d '{"user_id": "some-uuid"}' \
  localhost:50051 messenger.MessengerService/GetUser
```

Ожидаемая ошибка:
```
ERROR:
  Code: Unauthenticated
  Message: missing metadata
```

### Тест с невалидным токеном

```bash
grpcurl -plaintext \
  -H "authorization: Bearer invalid_token" \
  -d '{"user_id": "some-uuid"}' \
  localhost:50051 messenger.MessengerService/GetUser
```

Ожидаемая ошибка:
```
ERROR:
  Code: Unauthenticated
  Message: invalid token
```

### Тест отправки сообщения без checker JWT

```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "recipient_id": "uuid",
    "text_content": "Hello",
    "checker_jwt": ""
  }' localhost:50051 messenger.MessengerService/SendMessage
```

Ожидаемая ошибка:
```
ERROR:
  Code: InvalidArgument
  Message: checker JWT is required
```

## Список доступных методов

Посмотреть все доступные методы:

```bash
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 list messenger.MessengerService
grpcurl -plaintext localhost:50051 describe messenger.MessengerService
```

## Отладка

### Включить подробный вывод

```bash
grpcurl -v -plaintext ...
```

### Посмотреть proto определения

```bash
grpcurl -plaintext localhost:50051 describe messenger.User
grpcurl -plaintext localhost:50051 describe messenger.Message
```

## Производительность

### Нагрузочное тестирование

Используйте ghz для нагрузочного тестирования:

```bash
# Установка
go install github.com/bojand/ghz/cmd/ghz@latest

# Тест регистрации
ghz --insecure \
  --proto proto/messenger.proto \
  --call messenger.MessengerService.Register \
  -d '{
    "username": "user{{.RequestNumber}}",
    "email": "user{{.RequestNumber}}@example.com",
    "password": "password123"
  }' \
  -n 100 \
  -c 10 \
  localhost:50051
```

## CI/CD

### GitHub Actions пример

```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15-alpine
        env:
          POSTGRES_DB: messenger
          POSTGRES_USER: messenger
          POSTGRES_PASSWORD: messenger_pass
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      - run: go test ./... -v -cover
```

## Troubleshooting

### Сервер не запускается

```bash
# Проверить, что PostgreSQL запущен
docker ps | grep postgres

# Проверить логи PostgreSQL
docker logs messenger_postgres

# Проверить подключение к БД
PGPASSWORD=messenger_pass psql -h localhost -U messenger -d messenger -c "SELECT 1"
```

### Миграции не применяются

```bash
# Проверить текущее состояние БД
PGPASSWORD=messenger_pass psql -h localhost -U messenger -d messenger -c "\dt"

# Откатить миграции и применить заново
make migrate-down
make migrate-up
```

### grpcurl не работает

```bash
# Проверить, что сервер слушает на порту
netstat -an | grep 50051

# Проверить, что grpcurl установлен
which grpcurl
grpcurl --version
```
