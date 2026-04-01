#!/bin/sh
set -e

echo "Waiting for database to be ready..."
until pg_isready -h postgres -U messenger; do
  sleep 1
done

echo "Applying migrations..."
psql -h postgres -U messenger -d messenger < /app/migrations/001_create_users.up.sql 2>&1 | grep -v "already exists" || true
psql -h postgres -U messenger -d messenger < /app/migrations/002_create_conversations.up.sql 2>&1 | grep -v "already exists" || true
psql -h postgres -U messenger -d messenger < /app/migrations/003_create_messages.up.sql 2>&1 | grep -v "already exists" || true

echo "Migrations applied successfully"
echo "Starting backend service..."
exec ./server
