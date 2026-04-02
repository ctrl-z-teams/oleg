# Guardian Messenger - Frontend

Desktop клиент для Guardian Messenger на Go с использованием Fyne UI.

## Архитектура

Frontend полностью написан на Go и использует:
- **Fyne v2** - кроссплатформенный UI фреймворк
- **gRPC** - для связи с backend и checker сервисами
- **Protocol Buffers** - для сериализации данных

## Интеграция с сервисами

### Backend (localhost:50051)
- Регистрация и авторизация пользователей
- Отправка и получение сообщений
- Управление чатами и профилем

### Checker (localhost:50052)
- Валидация сообщений перед отправкой
- Проверка на мат и оскорбления
- Подпись сообщений JWT токеном

## Поток отправки сообщения

1. Пользователь вводит текст сообщения
2. Frontend вызывает `Checker.CheckMsg` с JWT токеном пользователя
3. Checker проверяет сообщение:
   - **SUCCESS**: возвращает подписанный JWT
   - **FAILED**: возвращает ошибку с комментарием
4. Если валидация успешна, frontend отправляет сообщение на `Backend.SendMessage` с подписанным JWT
5. Если валидация провалилась, показывается диалог с ошибкой

## Требования

- Go 1.22+
- Запущенные backend и checker сервисы

## Запуск

### 1. Запустить backend и checker через docker-compose

```bash
cd /home/zevsus/hack/oleg
docker-compose up -d backend checker
```

### 2. Запустить frontend локально

```bash
cd messanger/frontend
go run cmd/app/main.go
```

## Конфигурация

Адреса сервисов можно настроить через переменные окружения:

```bash
export BACKEND_ADDR=localhost:50051
export CHECKER_ADDR=localhost:50052
go run cmd/app/main.go
```

По умолчанию используются:
- Backend: `localhost:50051`
- Checker: `localhost:50052`

## Структура проекта

```
frontend/
├── cmd/app/              # Точка входа
├── internal/
│   ├── app/             # Инициализация приложения
│   ├── auth/            # Управление сессиями
│   ├── config/          # Конфигурация
│   ├── domain/          # Доменные модели
│   ├── grpc/            # gRPC клиенты (backend, checker)
│   ├── repository/      # Хранилище данных
│   ├── services/        # Бизнес-логика
│   │   ├── auth_real.go        # Реальный auth service
│   │   └── messenger_real.go   # Реальный messenger service с checker
│   ├── state/           # Управление состоянием UI
│   └── ui/              # UI компоненты (Fyne)
└── proto/               # Сгенерированные proto файлы
```

## Основные компоненты

### gRPC клиенты

- **BackendClient** (`internal/grpc/backend_client.go`)
  - Register, Login
  - SendMessage, GetMessages
  - GetConversations, SearchUsers

- **CheckerClient** (`internal/grpc/checker_client.go`)
  - CheckMessage - валидация сообщений

### Сервисы

- **RealAuthService** (`internal/services/auth_real.go`)
  - Интеграция с backend для авторизации
  - Управление JWT токенами

- **RealMessengerService** (`internal/services/messenger_real.go`)
  - Интеграция с checker для валидации
  - Отправка сообщений на backend
  - Обработка ValidationError

### UI

- **AuthScreen** - экран авторизации/регистрации
- **MessengerScreen** - основной экран чата
  - Список чатов
  - История сообщений
  - Composer для ввода сообщений
  - Диалог с ошибками валидации

## Обработка ошибок валидации

При отправке сообщения:

1. Если checker возвращает `VALIDATION_FAILED`, создается `ValidationError`
2. Ошибка передается в state и отображается в UI
3. Показывается диалог с текстом ошибки от checker (на русском языке)
4. Сообщение НЕ отправляется на backend

Пример ошибки от checker:
```
Сообщение отклонено: обнаружены признаки обсценная лексика. 
Скорректируйте формулировку и повторите отправку.
```

## Сборка

```bash
# Сборка бинарника
go build -o guardian-messenger cmd/app/main.go

# Запуск
./guardian-messenger
```

## Разработка

### Регенерация proto файлов

Если изменились proto файлы:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/checker.proto proto/messenger.proto
```

### Зависимости

```bash
go mod tidy
```

## Известные ограничения

1. Пока не реализовано:
   - Редактирование сообщений
   - Удаление сообщений
   - Отправка файлов
   - Real-time обновления (WebSocket/SSE)

2. TODO в коде:
   - Получение access token из сессии в MessengerServiceWrapper
   - Получение recipient_id из выбранного чата
   - Refresh token механизм

## Тестирование

Для тестирования валидации попробуйте отправить сообщение с матом:
- "бля" - должно быть отклонено
- "привет" - должно пройти валидацию
