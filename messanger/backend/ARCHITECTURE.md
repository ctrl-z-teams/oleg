# Architecture Overview - Service Layer

## 📐 Новая упрощённая архитектура

Проект переписан с **Clean Architecture** на **Service Layer** для упрощения и улучшения читаемости.

### Было (Clean Architecture):
```
internal/
├── domain/          # Entities
├── usecase/         # Business logic
├── repository/      # Data access interfaces
│   └── postgres/    # PostgreSQL implementation
├── delivery/grpc/   # gRPC handlers
│   └── middleware/
└── infrastructure/  # External services
```

**Проблемы:**
- ❌ Слишком много слоёв абстракции
- ❌ Интерфейсы используются только в одном месте
- ❌ Сложно понять flow данных
- ❌ Много файлов для простого CRUD

### Стало (Service Layer):
```
internal/
├── models/          # Data models (User, Message, Conversation)
├── services/        # Business logic
├── store/           # Database access (без интерфейсов)
├── handlers/        # Thin gRPC handlers
├── middleware/      # Auth middleware
├── jwt/             # JWT manager
├── storage/         # File storage
├── database/        # DB connection
└── config/          # Configuration
```

**Преимущества:**
- ✅ Проще понять структуру
- ✅ Меньше файлов (24 вместо 29)
- ✅ Меньше кода (~2200 строк вместо ~2500)
- ✅ Нет лишних абстракций
- ✅ Легче найти нужный код
- ✅ Быстрее разработка

---

## 🏗️ Слои приложения

### 1. Models (`internal/models/`)
Простые структуры данных без логики:
- `User` - пользователь
- `Message` - сообщение
- `Conversation` - диалог
- `errors.go` - общие ошибки

### 2. Store (`internal/store/`)
Прямая работа с базой данных (без интерфейсов):
- `UserStore` - CRUD для users
- `MessageStore` - CRUD для messages
- `ConversationStore` - CRUD для conversations

### 3. Services (`internal/services/`)
Бизнес-логика приложения:
- `AuthService` - регистрация, логин
- `UserService` - управление профилем
- `MessageService` - отправка/получение сообщений + валидация через checker
- `ConversationService` - управление диалогами

### 4. Handlers (`internal/handlers/`)
Тонкие gRPC handlers (только валидация + вызов service):
- `AuthHandler` - Register, Login
- `UserHandler` - GetUser, SearchUsers, UpdateProfile
- `MessageHandler` - SendMessage, GetMessages
- `ConversationHandler` - GetConversations, GetConversation

### 5. Middleware (`internal/middleware/`)
- `AuthInterceptor` - проверка JWT токенов

### 6. Infrastructure
- `jwt/` - генерация и валидация JWT
- `storage/` - локальное хранилище файлов
- `database/` - подключение к PostgreSQL
- `config/` - конфигурация

---

## 🔄 Поток данных

### Регистрация пользователя
```
Client → AuthHandler → AuthService → UserStore → PostgreSQL
                     → JWT Manager
```

### Отправка сообщения
```
Client → Middleware (проверка JWT)
      → MessageHandler → MessageService
                       → JWT Manager (валидация checker JWT)
                       → ConversationStore
                       → MessageStore → PostgreSQL
```

---

## 🎯 Сравнение с Clean Architecture

| Аспект | Clean Architecture | Service Layer |
|--------|-------------------|---------------|
| Слоёв | 5 | 3 |
| Файлов | 29 | 24 |
| Строк кода | ~2500 | ~2200 |
| Интерфейсов | Много | Нет |
| Сложность | Высокая | Средняя |

---

## 📦 Зависимости между слоями

```
handlers → services → store → database
    ↓         ↓
middleware   jwt
```

**Правила:**
- Handlers зависят только от services
- Services зависят от store и infrastructure (jwt, storage)
- Store зависит только от database
- Models не зависят ни от чего

---

## 🧪 Тестирование

Архитектура позволяет легко тестировать:
- Models - чистые структуры
- Services - можно мокировать store
- Store - можно тестировать с тестовой БД
- Handlers - можно мокировать services

---

## 💡 Когда использовать Service Layer

**Подходит для:**
- ✅ Средние проекты (как этот мессенджер)
- ✅ Команды 1-5 разработчиков
- ✅ Быстрая разработка MVP

**Не подходит для:**
- ❌ Очень большие проекты (100+ endpoints)
- ❌ Микросервисы с множеством интеграций
