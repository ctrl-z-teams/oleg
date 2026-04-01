# Messenger Backend

Go-based gRPC messenger backend with checker service integration.

## Architecture

- **Clean Architecture** with separation of concerns
- **Domain Layer**: Business entities (User, Message, Conversation)
- **Use Case Layer**: Business logic
- **Repository Layer**: Data access (PostgreSQL)
- **Delivery Layer**: gRPC handlers and middleware
- **Infrastructure**: JWT, Database, File Storage

## Features

- User registration and authentication (JWT)
- User profile management (display name, bio, avatar)
- User search
- 1-on-1 conversations
- Text and file messages (up to 5MB)
- Message validation via checker service (JWT verification)
- Conversation history with pagination

## Prerequisites

- Go 1.22+
- PostgreSQL 15+
- protoc (Protocol Buffers compiler)
- Docker & Docker Compose (optional)

## Setup

### 1. Install dependencies

```bash
make deps
go mod download
```

### 2. Start PostgreSQL

```bash
make docker-up
```

### 3. Run migrations

```bash
make migrate-up
```

### 4. Configure environment

```bash
cp .env.example .env
# Edit .env with your configuration
```

### 5. Generate protobuf code

```bash
make proto
```

### 6. Build and run

```bash
make build
./bin/server
```

Or run directly:

```bash
make run
```

## Project Structure

```
backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── domain/          # Business entities
│   ├── usecase/         # Business logic
│   ├── repository/      # Data access layer
│   │   └── postgres/    # PostgreSQL implementation
│   ├── delivery/grpc/   # gRPC handlers
│   │   └── middleware/  # Auth & validation middleware
│   ├── infrastructure/  # External services
│   │   ├── database/    # Database connection
│   │   ├── jwt/         # JWT management
│   │   └── storage/     # File storage
│   └── config/          # Configuration
├── proto/               # Protocol Buffers definitions
├── migrations/          # SQL migrations
├── Makefile
└── docker-compose.yml
```

## API Methods

### Authentication
- `Register(username, email, password)` - Register new user
- `Login(username, password)` - Login and get JWT token

### Users
- `GetUser(user_id)` - Get user by ID
- `SearchUsers(query, limit)` - Search users
- `UpdateProfile(display_name, bio)` - Update profile
- `UploadAvatar(stream)` - Upload avatar (not implemented yet)

### Messages
- `SendMessage(recipient_id, text, checker_jwt)` - Send text message
- `SendFile(stream)` - Send file message (not implemented yet)
- `GetMessages(conversation_id, limit, before_timestamp)` - Get messages with pagination

### Conversations
- `GetConversations(limit, offset)` - Get user conversations
- `GetConversation(conversation_id)` - Get conversation details

## Checker Integration

All messages must be validated by the checker service before being sent. The client must:

1. Send message content to checker service
2. Receive signed JWT from checker
3. Include checker JWT in `SendMessage` request

The backend validates:
- JWT signature (using shared secret)
- Sender/recipient IDs match
- Token not expired
- Issuer is "checker-service"

## Database Schema

### users
- id (UUID, PK)
- username (unique)
- email (unique)
- password_hash
- display_name
- bio
- avatar_url
- created_at, updated_at

### conversations
- id (UUID, PK)
- created_at, updated_at

### conversation_participants
- conversation_id (FK)
- user_id (FK)
- joined_at

### messages
- id (UUID, PK)
- conversation_id (FK)
- sender_id (FK)
- content_type (text/file)
- text_content
- file_name, file_url, file_size
- checker_jwt (required)
- checker_comment
- created_at

## Makefile Commands

```bash
make proto        # Generate protobuf code
make build        # Build application
make run          # Run application
make docker-up    # Start PostgreSQL
make docker-down  # Stop PostgreSQL
make migrate-up   # Run migrations
make migrate-down # Rollback migrations
make clean        # Clean build artifacts
make deps         # Install dependencies
make test         # Run tests
```

## Configuration

Environment variables (see `.env.example`):

- `SERVER_PORT` - gRPC server port (default: 50051)
- `DB_*` - PostgreSQL connection settings
- `JWT_SECRET` - Secret for user JWT tokens
- `JWT_EXPIRATION_HOURS` - Token expiration time
- `CHECKER_JWT_SECRET` - Shared secret with checker service
- `STORAGE_PATH` - Local file storage path

## Security Notes

- User passwords are hashed with bcrypt
- JWT tokens for authentication
- Checker JWT validation prevents unauthorized messages
- SQL injection protection via parameterized queries
- File size limit: 5MB

## TODO

- Implement file upload (SendFile, UploadAvatar)
- Add real-time message streaming
- Add message read status
- Add online/offline status
- Add tests
- Add logging
- Add metrics
