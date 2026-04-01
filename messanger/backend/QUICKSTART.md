# Messenger Backend - Quick Start

## Что реализовано

✅ **Архитектура**: Clean Architecture с разделением на слои
✅ **База данных**: PostgreSQL с миграциями
✅ **Аутентификация**: JWT токены для пользователей
✅ **Валидация сообщений**: Проверка JWT от чекера
✅ **API**: gRPC с 11 методами
✅ **Функционал**:
  - Регистрация и авторизация
  - Профили пользователей (имя, био, аватар)
  - Поиск пользователей
  - Диалоги 1-на-1
  - Отправка текстовых сообщений
  - История сообщений с пагинацией
  - Список диалогов

## Быстрый старт

```bash
# 1. Запустить PostgreSQL
make docker-up

# 2. Применить миграции
make migrate-up

# 3. Запустить сервер
make run
```

Сервер запустится на порту 50051.

## Ключевые особенности

### Валидация через чекер

Все сообщения должны быть подписаны чекером:

1. Клиент отправляет сообщение на чекер
2. Чекер возвращает подписанный JWT
3. Клиент отправляет сообщение с JWT на бэкенд
4. Бэкенд проверяет JWT и сохраняет сообщение

### Структура JWT от чекера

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

### Middleware

- **AuthInterceptor**: Проверяет JWT пользователя для всех методов кроме Register/Login
- **Checker Validation**: Проверяет JWT от чекера при отправке сообщений

## Тестирование

Используйте grpcurl или любой gRPC клиент:

```bash
# Регистрация
grpcurl -plaintext -d '{"username":"user1","email":"user1@example.com","password":"password123"}' \
  localhost:50051 messenger.MessengerService/Register

# Логин
grpcurl -plaintext -d '{"username":"user1","password":"password123"}' \
  localhost:50051 messenger.MessengerService/Login

# Отправка сообщения (требует JWT)
grpcurl -plaintext -H "authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"recipient_id":"uuid","text_content":"Hello","checker_jwt":"CHECKER_JWT"}' \
  localhost:50051 messenger.MessengerService/SendMessage
```

## Что осталось реализовать

- [ ] Загрузка файлов (SendFile, UploadAvatar)
- [ ] Real-time streaming сообщений
- [ ] Статусы прочтения
- [ ] Онлайн статусы
- [ ] Тесты
- [ ] Логирование
- [ ] Метрики

## Конфигурация

Основные переменные окружения:

- `JWT_SECRET` - секрет для JWT пользователей
- `CHECKER_JWT_SECRET` - общий секрет с чекером (важно!)
- `DB_*` - настройки PostgreSQL
- `STORAGE_PATH` - путь для хранения файлов

## Безопасность

- Пароли хешируются через bcrypt
- JWT токены с истечением
- Валидация всех входных данных
- Защита от SQL injection
- Проверка прав доступа к диалогам
