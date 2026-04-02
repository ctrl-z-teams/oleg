# Messenger Frontend (Fyne)

## Audit summary
- **Structural audit:** исходный проект имел `bootstrap -> state controller -> mock service -> ui`, при этом UI напрямую знал shape домена и дергал service callbacks.
- **UI audit:** layout строился в одном экране, UI-компоненты частично переиспользовались, но логика выбора чата/ошибок/send была в callback экрана.
- **State & data flow:** один `Controller` держал весь mutable state; однонаправленный поток отсутствовал.
- **Network/storage:** mock service in-memory, без выраженных транспортных/storage abstraction.
- **Auth:** отсутствовал.
- **Технический долг:** смешение слоев, слабая расширяемость под реальный backend.

## Architecture overview
Новая структура:

- `cmd/app` — entrypoint.
- `internal/app` — bootstrap/DI.
- `internal/domain` — чистые модели (`Message`, `Chat`, `Session`, ...).
- `internal/services` — use cases (chat/message operations).
- `internal/repository` — `Storage` interface.
- `internal/repository/memory`, `internal/repository/file` — реализации storage.
- `internal/transport` — `RealtimeClient` abstraction.
- `internal/transport/mock`, `internal/transport/websocket` — mock + websocket-ready adapters.
- `internal/auth` — `AuthService`, `SessionManager`.
- `internal/state` — `AppState`, `AuthState`, `ChatListState`, `ChatState` + store/observable.
- `internal/ui/components` — Avatar/Badge/ChatItem/MessageBubble/Input/HeaderBar.
- `internal/ui/screens` — Auth + Messenger + Root router.
- `internal/config` — runtime config.

## Data flow
`UI -> state.Store actions -> services/auth -> repository/transport -> state update -> UI rerender`.

## Key decisions
- Введен единый store с snapshot + onChange.
- UI отделен от transport/repository.
- Добавлен auth lifecycle: login/register/restore/logout/remember me.
- Storage вынесен в интерфейс и две реализации.

## Trade-offs
- WebSocket реализация оставлена как каркас для backend интеграции.
- Реалтайм/presence/typing работают в mock-режиме.

## What is mocked
- Auth provider, realtime transport, данные чатов/сообщений.

## How to run
```bash
go mod tidy
go run ./cmd/app
```

## Tests
```bash
go test ./...
```

## TODO
- Подключить реальный backend auth + refresh endpoint.
- Доработать websocket transport (ping/pong, reconnect jitter, ack).
- Улучшить виртуализацию message list для больших историй.
