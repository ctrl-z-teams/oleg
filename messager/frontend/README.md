# Frontend (Fyne + Go)

Каркас десктопного клиента мессенджера для Linux.

## Что внутри

- `cmd/app` — точка входа приложения.
- `internal/domain` — модели (`Chat`, `Message`, `User`).
- `internal/app` — state/store и базовые use-cases.
- `internal/ui` — Fyne-виджеты и layout.
- `scripts/build_linux.sh` — сборка бинарника.

## Запуск

```bash
go mod tidy
go run ./cmd/app
```

## Сборка single-binary (MVP)

```bash
./scripts/build_linux.sh
```

Скрипт по умолчанию выставляет `CGO_ENABLED=0` и использует `-ldflags "-s -w"`.
