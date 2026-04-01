# Frontend (Fyne + Go)

Production-style desktop messenger client (pre-backend stage) on Go + Fyne.

## Architecture

- `cmd/app` — application entrypoint.
- `internal/bootstrap` — wiring: app, theme, controller, services.
- `internal/config` — runtime config (window/app metadata).
- `internal/theme` — custom Fyne theme overrides.
- `internal/domain` — chat/message/user domain model and status enums.
- `internal/services` — service interfaces.
- `internal/services/mock` — local mock adapter with async status transitions.
- `internal/state` — controller and view state flow.
- `internal/ui/components` — reusable avatar/message/status/user-info components.
- `internal/ui/screens` — messenger screen composition and layout.

## Implemented UI/UX details

- Avatar placeholder component with initials for chat list, active-chat header, and user info panel.
- Message typography hierarchy:
  - sender name: bolder/larger
  - message body: primary readable content
  - metadata and statuses: smaller, less accent color
- User info side panel toggled from compact button in active chat header.
- Independent outgoing message statuses:
  1. `checkerStatus` (`pending | passed | failed`)
  2. `deliveryStatus` (`pending | sent | delivered | read`)

UI visualization:

- checker passed → **two orange checkmarks** (`✓✓`)
- sent+read → **two green checkmarks** (`✓✓`)

## Run

```bash
go mod tidy
go run ./cmd/app
```

## Build

```bash
./scripts/build_linux.sh
```
