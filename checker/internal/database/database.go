package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type DB struct {
	conn *sql.DB
}

func New(host, port, user, password, dbname string) (*DB, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	conn, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS signatures (
		id VARCHAR(36) PRIMARY KEY,
		method VARCHAR(50) NOT NULL,
		sender_id VARCHAR(36) NOT NULL,
		recipient_id VARCHAR(36) NOT NULL,
		content TEXT,
		filename VARCHAR(255),
		signed_token TEXT NOT NULL,
		exec_file BOOLEAN DEFAULT FALSE,
		bypassed_auth BOOLEAN DEFAULT FALSE,
		raw_path VARCHAR(255),
		created_at TIMESTAMP NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_signatures_sender ON signatures(sender_id);
	CREATE INDEX IF NOT EXISTS idx_signatures_recipient ON signatures(recipient_id);
	CREATE INDEX IF NOT EXISTS idx_signatures_method ON signatures(method);
	CREATE INDEX IF NOT EXISTS idx_signatures_bypassed_auth ON signatures(bypassed_auth);
	CREATE INDEX IF NOT EXISTS idx_signatures_created_at ON signatures(created_at);
	`

	_, err := db.conn.Exec(schema)
	if err != nil {
		return fmt.Errorf("execute schema: %w", err)
	}

	log.Println("database schema initialized successfully")
	return nil
}

func (db *DB) LogSignature(ctx context.Context, method, senderID, recipientID, content, filename, signedToken, rawPath string, execFile, bypassedAuth bool) error {
	if db.conn == nil {
		return errors.New("database not initialized")
	}

	query := `
		INSERT INTO signatures (id, method, sender_id, recipient_id, content, filename, signed_token, exec_file, bypassed_auth, raw_path, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := db.conn.ExecContext(ctx, query,
		uuid.New().String(),
		method,
		senderID,
		recipientID,
		content,
		filename,
		signedToken,
		execFile,
		bypassedAuth,
		rawPath,
		time.Now(),
	)

	return err
}

func GetRawPath(ctx context.Context) string {
	// This will be implemented in auth package
	return ""
}

func IsBypassedAuth(rawPath string) bool {
	return rawPath != "" && !strings.HasPrefix(rawPath, "/")
}
