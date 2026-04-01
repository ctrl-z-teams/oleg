# Быстрое тестирование за 5 минут

## Шаг 1: Запуск (30 секунд)

```bash
cd messanger/backend

# Запустить PostgreSQL
make docker-up

# Подождать 5 секунд
sleep 5

# Применить миграции
make migrate-up

# Запустить сервер (в отдельном терминале)
make run
```

## Шаг 2: Юнит-тесты (10 секунд)

```bash
# В другом терминале
make test
```

Ожидаемый результат:
```
PASS: TestNewConversation
PASS: TestNewTextMessage
PASS: TestNewFileMessage
PASS: TestNewUser
PASS: TestGenerateAndValidateToken
PASS: TestValidateTokenWithInvalidSecret
PASS: TestValidateTokenExpired
PASS: TestValidateCheckerJWT
PASS: TestValidateInvalidToken
PASS: TestValidateEmptyToken
PASS: TestNewFileStorage
PASS: TestSaveFile
PASS: TestSaveFileWithExtension
PASS: TestDeleteFile
PASS: TestGetFilePath

✓ Все 15 тестов прошли успешно
```

## Шаг 3: Интеграционные тесты (2 минуты)

```bash
# Установить grpcurl (если не установлен)
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Запустить тест-скрипт
./test_api.sh
```

Скрипт автоматически:
1. ✓ Регистрирует user1
2. ✓ Регистрирует user2
3. ✓ Тестирует логин
4. ✓ Получает профиль
5. ✓ Обновляет профиль
6. ✓ Ищет пользователей
7. ✓ Пытается отправить сообщение (покажет, что нужен checker JWT)
8. ✓ Получает список диалогов
9. ✓ Тестирует аутентификацию

## Шаг 4: Ручное тестирование (2 минуты)

### Регистрация
```bash
grpcurl -plaintext -d '{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123"
}' localhost:50051 messenger.MessengerService/Register
```

Сохраните `accessToken` из ответа.

### Поиск пользователей
```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"query": "user", "limit": 10}' \
  localhost:50051 messenger.MessengerService/SearchUsers
```

### Обновление профиля
```bash
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"display_name": "Test User", "bio": "Hello World"}' \
  localhost:50051 messenger.MessengerService/UpdateProfile
```

## Шаг 5: Проверка покрытия (30 секунд)

```bash
make coverage
```

Откроется HTML отчёт с покрытием кода тестами.

## ✅ Готово!

Если все шаги прошли успешно:
- ✓ Сервер работает
- ✓ Все тесты проходят
- ✓ API отвечает корректно
- ✓ Аутентификация работает
- ✓ База данных функционирует

## 🎯 Следующие шаги

1. Реализовать checker service
2. Получить checker JWT
3. Протестировать отправку сообщений с валидацией

## 🛑 Остановка

```bash
# Остановить сервер: Ctrl+C

# Остановить PostgreSQL
make docker-down
```

## 📊 Ожидаемые результаты

- **Юнит-тесты:** 15/15 ✓
- **Покрытие domain:** 100%
- **Покрытие JWT:** 42.3%
- **Покрытие storage:** 78.9%
- **API методов:** 11
- **Время запуска:** < 1 секунды
- **Время тестов:** ~2 секунды
