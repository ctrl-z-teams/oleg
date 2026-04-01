# Frontend (Fyne + Go)

Production-style desktop messenger client (frontend/mock stage) on Go + Fyne.

## Architecture

- `cmd/app` — application entrypoint.
- `internal/bootstrap` — app wiring and root screen initialization.
- `internal/config` — runtime config (window/app metadata).
- `internal/theme` — custom Fyne theme overrides.
- `internal/domain` — chat/message/user/auth domain models.
- `internal/services` — service interfaces (`MessengerService`, `AuthService`) with login/register contracts.
- `internal/services/mock` — local mock adapters for auth and messenger data/events.
- `internal/state` — auth/controller state flow.
- `internal/ui/components` — reusable avatar, message and status components.
- `internal/ui/screens` — root/auth/messenger screens.

## Implemented UI/UX details

- Frontend-only auth flow with validation and screen routing (auth -> messenger), including both Log In and Sign Up modes.
- Avatar placeholder component with initials for chat list, active-chat header, and user info panel.
- Message sender contrast:
  - `You` uses a dedicated light blue color
  - peer sender uses a dedicated light mint color
- Message typography hierarchy:
  - sender name: bolder/larger
  - message body: primary readable content
  - metadata and statuses: smaller, less accent color
- User info side panel toggled from compact button in active chat header.
- Chat list preview uses larger useful snippets from latest message with ellipsis.
- Independent outgoing message statuses:
  1. `checkerStatus` (`pending | passed | failed`)
  2. `deliveryStatus` (`pending | sent | delivered | read`)

UI visualization:

- checker passed -> **two orange checkmarks** (`✓✓`)
- sent+read -> **two green checkmarks** (`✓✓`)

## Run

```bash
go mod tidy
go run ./cmd/app
```

## Build

```bash
./scripts/build_linux.sh
```
