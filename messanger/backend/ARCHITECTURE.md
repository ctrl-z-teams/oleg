# Architecture Overview

## Слои приложения

### 1. Domain Layer (`internal/domain/`)
Бизнес-сущности без зависимостей:
- `User` - пользователь системы
- `Message` - сообщение (текст или файл)
- `Conversation` - диалог между пользователями

### 2. Use Case Layer (`internal/usecase/`)
Бизнес-логика приложения:
- `AuthUseCase` - регистрация, логин
- `UserUseCase` - управление профилем, поиск
- `MessageUseCase` - отправка/получение сообщений, валидация через чекер
- `ConversationUseCase` - управление диалогами

### 3. Repository Layer (`internal/repository/`)
Интерфейсы для работы с данными:
- `UserRepository`
- `MessageRepository`
- `ConversationRepository`

Реализация PostgreSQL в `internal/repository/postgres/`

### 4. Delivery Layer (`internal/delivery/grpc/`)
gRPC handlers:
- `AuthHandler` - Register, Login
- `UserHandler` - GetUser, SearchUsers, UpdateProfile
- `MessageHandler` - SendMessage, GetMessages
- `ConversationHandler` - GetConversations, GetConversation

Middleware:
- `AuthInterceptor` - JWT аутентификация пользователей

### 5. Infrastructure Layer (`internal/infrastructure/`)
Внешние сервисы:
- `database` - подключение к PostgreSQL
- `jwt` - генерация и валидация JWT (пользователи + чекер)
- `storage` - локальное хранилище файлов

## Поток данных

### Регистрация пользователя
```
Client -> gRPC -> AuthHandler -> AuthUseCase -> UserRepository -> PostgreSQL
                                              -> JWT Manager
```

### Отправка сообщения
```
Client -> gRPC -> AuthInterceptor (проверка JWT пользователя)
              -> MessageHandler -> MessageUseCase
                                -> JWT Manager (валидация checker JWT)
                                -> ConversationRepository (получить/создать диалог)
                                -> MessageRepository (сохранить сообщение)
                                -> PostgreSQL
```

## Безопасность

### JWT для пользователей
- Генерируется при регистрации/логине
- Содержит: user_id, username, exp, iat
- Проверяется через AuthInterceptor для всех методов кроме Register/Login

### JWT от чекера
- Генерируется чекером при валидации сообщения
- Содержит: message_id, checker_id, sender_id, recipient_id, content, comment
- Проверяется в MessageUseCase при отправке сообщения
- Валидация:
  - Подпись (shared secret)
  - sender_id совпадает с текущим пользователем
  - recipient_id совпадает с получателем
  - Токен не истёк
  - Issuer = "checker-service"

## База данных

### Таблицы
- `users` - пользователи
- `conversations` - диалоги
- `conversation_participants` - участники диалогов (many-to-many)
- `messages` - сообщения

### Индексы
- `users`: username, email
- `conversation_participants`: user_id, conversation_id
- `messages`: conversation_id + created_at, sender_id

## Конфигурация

Конфигурация загружается из переменных окружения через `internal/config/config.go`:
- Server (порт)
- Database (подключение)
- JWT (секреты, время жизни)
- Storage (путь к файлам)

## Тестируемость

Архитектура позволяет легко тестировать:
- Domain модели - чистые структуры
- Use cases - можно мокировать repositories
- Repositories - можно тестировать с тестовой БД
- Handlers - можно мокировать use cases

## Расширяемость

Легко добавить:
- Новые методы API (добавить в handler + use case)
- Новые хранилища (реализовать интерфейс repository)
- Новые типы аутентификации (добавить interceptor)
- Кеширование (добавить в infrastructure)
- Очереди сообщений (добавить в infrastructure)
