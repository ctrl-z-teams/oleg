# Oleg - Безопасный Мессенджер

Государство Z решило, что нужен новый БЕЗОПАСНЫЙ мессенджер, и тут понислось...

## Архитектура

Проект состоит из компонентов:

- **Backend** (Go) - gRPC сервер мессенджера с подробным логированием
- **Checker** (планируется) - Сервис проверки и подписи сообщений
- **Frontend** (планируется) - Клиентское приложение

## Быстрый старт с Docker Compose

### Требования

- Docker 20.10+
- Docker Compose 2.0+

### Запуск всех сервисов

```bash
# Запустить все сервисы
docker-compose up -d

# Посмотреть логи
docker-compose logs -f

# Посмотреть логи backend
docker-compose logs -f backend

# Остановить все сервисы
docker-compose down

# Остановить и удалить volumes
docker-compose down -v
```

### Сервисы и порты

- **Backend**: `localhost:50051` (gRPC)
- **PostgreSQL**: `localhost:5432`

### Применение миграций

После первого запуска нужно применить миграции:

```bash
# Скопировать миграции в контейнер postgres
docker cp messanger/backend/migrations/001_init.sql oleg_postgres:/tmp/

# Применить миграции
docker-compose exec postgres psql -U messenger -d messenger -f /tmp/001_init.sql
```

## Разработка

### Backend (Go)

```bash
cd messanger/backend

# Установить зависимости
go mod download

# Запустить локально
make run

# Собрать
make build

# Тесты
make test
```

## Система логирования

Backend имеет подробную систему логирования с поддержкой:

### Уровни логирования

- **DEBUG** - детальная отладочная информация
- **INFO** - информационные сообщения (по умолчанию)
- **WARN** - предупреждения
- **ERROR** - ошибки
- **FATAL** - критические ошибки с завершением программы

### Настройка через переменные окружения

```env
LOG_LEVEL=INFO          # Уровень логирования
LOG_FILE=/app/logs/backend.log  # Путь к файлу логов (опционально)
```

### Формат логов

```
2026-04-01 14:12:35.123 [INFO] Starting Messenger Backend Service
2026-04-01 14:12:35.456 [DEBUG] Configuration loaded successfully
2026-04-01 14:12:35.789 [INFO] Connecting to database at postgres:5432
2026-04-01 14:12:36.012 [INFO] Connected to database successfully
2026-04-01 14:12:36.234 [WARN] main.go:45 Some warning message
```

Особенности:
- Timestamp с миллисекундами
- Цветной вывод в консоли (зеленый для INFO, желтый для WARN, красный для ERROR)
- Имя файла и номер строки для WARN и выше
- Одновременный вывод в консоль и файл (если указан LOG_FILE)

### Просмотр логов в Docker

```bash
# Логи из контейнера
docker-compose logs -f backend

# Логи из файла внутри контейнера
docker-compose exec backend tail -f /app/logs/backend.log

# Последние 100 строк
docker-compose logs --tail=100 backend
```

### Ротация логов Docker

Все сервисы настроены с автоматической ротацией:
- Максимальный размер файла: 10MB
- Количество файлов: 3

## Конфигурация

### Backend

Переменные окружения (см. `messanger/backend/.env.example`):

```env
SERVER_PORT=50051
DB_HOST=postgres
DB_PORT=5432
DB_USER=messenger
DB_PASSWORD=messenger_pass
DB_NAME=messenger
JWT_SECRET=your_jwt_secret_change_in_production
CHECKER_JWT_SECRET=shared_secret_with_checker
LOG_LEVEL=INFO
LOG_FILE=/app/logs/backend.log
```

## Структура проекта

```
oleg/
├── docker-compose.yml          # Docker Compose конфигурация
├── messanger/
│   └── backend/
│       ├── Dockerfile
│       ├── .dockerignore
│       ├── cmd/server/         # Точка входа с логированием
│       ├── internal/
│       │   ├── logger/         # Система логирования
│       │   ├── handlers/       # gRPC handlers
│       │   ├── services/       # Бизнес-сервисы
│       │   └── ...
│       └── migrations/         # SQL миграции
└── checker/
    ├── checker.proto           # Protobuf определения
    └── README.md
```

## Что добавлено

### 1. Система логирования (internal/logger)
- Поддержка уровней DEBUG, INFO, WARN, ERROR, FATAL
- Цветной вывод в консоль
- Вывод caller info (файл:строка) для предупреждений и ошибок
- Одновременная запись в файл и stdout
- Настройка через переменные окружения

### 2. Docker Compose
- PostgreSQL с health check
- Backend с автоматической сборкой
- Volumes для данных, storage и логов
- Настроенная сеть между сервисами
- Ротация логов

### 3. Dockerfile для Backend
- Multi-stage build для минимального размера
- Alpine Linux в runtime
- Копирование миграций
- Создание директорий для storage и logs

## TODO

- [ ] Реализовать Checker сервис
- [ ] Реализовать frontend
- [ ] Добавить автоматическое применение миграций при старте
- [ ] Добавить health checks для backend
- [ ] Настроить TLS для gRPC
- [ ] Добавить мониторинг (Prometheus/Grafana)
