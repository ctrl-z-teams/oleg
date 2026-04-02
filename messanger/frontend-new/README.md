# Guardian Messenger - Frontend (Wails + React)

Новый фронтенд для Guardian Messenger на базе Wails v2 + React + TypeScript + Tailwind CSS.

## Быстрый старт

```bash
# 1. Убедитесь что backend и checker запущены
docker-compose up -d backend checker

# 2. Запустите фронтенд
cd messanger/frontend-new
./run.sh
```

## Архитектура

- **Backend**: Go с gRPC клиентами для backend и checker
- **Frontend**: React 18 + TypeScript + Tailwind CSS
- **Bridge**: Wails v2 bindings для связи Go ↔ React

## Логи

Приложение выводит подробные логи в консоль:
- `[STARTUP]` - инициализация подключений
- `[LOGIN]` / `[REGISTER]` - авторизация
- `[SEND]` - отправка сообщений
- `[VALIDATION FAILED]` - ошибки валидации от checker
- `[ERROR]` - ошибки подключения/выполнения

## Основной флоу

### Отправка сообщения:
1. Пользователь вводит текст в React UI
2. React вызывает `SendMessage(recipientId, text)` через Wails binding
3. Go код вызывает `CheckerClient.CheckMessage()` с JWT пользователя
4. Если валидация успешна (`VALIDATION_SUCCESS`):
   - Получаем signed JWT от checker
   - Вызываем `BackendClient.SendMessage()` с signed JWT
   - Возвращаем сообщение в React
5. Если валидация провалилась (`VALIDATION_FAILED`):
   - Возвращаем ValidationError с комментарием checker
   - React показывает красное сообщение с ошибкой

## Запуск

### Production (рекомендуется):
```bash
cd messanger/frontend-new
./run.sh
```

### Development mode:
```bash
cd messanger/frontend-new
~/go/bin/wails dev
```

### Пересборка:
```bash
cd messanger/frontend-new
~/go/bin/wails build
```

## Переменные окружения

- `BACKEND_ADDR` - адрес backend (default: `localhost:50051`)
- `CHECKER_ADDR` - адрес checker (default: `localhost:50052`)

## Методы доступные из React

- `Login(username, password)` - авторизация
- `Register(username, email, password)` - регистрация
- `Logout()` - выход
- `GetCurrentUser()` - получить текущего пользователя
- `SendMessage(recipientId, text)` - отправить сообщение (с валидацией через checker)
- `GetConversations()` - получить список чатов
- `GetMessages(conversationId)` - получить сообщения из чата
- `SearchUsers(query)` - поиск пользователей

## Troubleshooting

### Не подключается к серверу
Проверьте логи в консоли:
```
[STARTUP] Connecting to backend at localhost:50051
[ERROR] Failed to connect to backend: connection refused
```

Решение:
```bash
# Проверьте что backend и checker запущены
docker ps | grep oleg

# Если нет - запустите
docker-compose up -d backend checker

# Проверьте порты
netstat -tlnp | grep -E "50051|50052"
```

### Ошибка авторизации
Проверьте логи:
```
[LOGIN] Attempting login for user: testuser
[LOGIN ERROR] rpc error: code = Unauthenticated desc = invalid credentials
```

Сначала зарегистрируйтесь через форму Register.

## Бинарник

Расположение: `messanger/frontend-new/build/bin/frontend-new`
Размер: ~13 MB

## MVP готов! 🎉
