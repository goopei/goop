// Package postgresql stores connections in PostgreSQL, with their tokens encrypted.
package postgresql

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/qualanwoodard/goop/api-server/internal/connect"
)

type Store struct {
	db   *sql.DB
	aead cipher.AEAD
}

// New returns a Store on db that encrypts tokens with key, which must be 32 bytes (AES-256).
func New(db *sql.DB, key []byte) (*Store, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("connect: encryption key is %d bytes, want 32", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Store{db: db, aead: aead}, nil
}

func (s *Store) seal(token string) []byte {
	return s.aead.Seal(nil, nil, []byte(token), nil)
}

func (s *Store) open(sealed []byte) (string, error) {
	token, err := s.aead.Open(nil, nil, sealed, nil)
	return string(token), err
}

func (s *Store) Save(ctx context.Context, session string, c connect.Connection) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO connections (session, service, account, access_token, refresh_token, access_expires_at, refresh_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (session, service) DO UPDATE SET
			account = EXCLUDED.account, access_token = EXCLUDED.access_token, refresh_token = EXCLUDED.refresh_token,
			access_expires_at = EXCLUDED.access_expires_at, refresh_expires_at = EXCLUDED.refresh_expires_at`,
		session, c.Service, c.Account, s.seal(c.AccessToken), s.seal(c.RefreshToken),
		nullTime(c.AccessExpiresAt), nullTime(c.RefreshExpiresAt))
	return err
}

func (s *Store) Get(ctx context.Context, session, service string) (connect.Connection, error) {
	c := connect.Connection{Service: service}
	var access, refresh []byte
	var accessExpires, refreshExpires sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT account, access_token, refresh_token, access_expires_at, refresh_expires_at
		FROM connections WHERE session = $1 AND service = $2`, session, service).
		Scan(&c.Account, &access, &refresh, &accessExpires, &refreshExpires)
	if errors.Is(err, sql.ErrNoRows) {
		return connect.Connection{}, connect.ErrNotConnected
	}
	if err != nil {
		return connect.Connection{}, err
	}
	if c.AccessToken, err = s.open(access); err != nil {
		return connect.Connection{}, fmt.Errorf("connect: decrypting token: %w", err)
	}
	if c.RefreshToken, err = s.open(refresh); err != nil {
		return connect.Connection{}, fmt.Errorf("connect: decrypting token: %w", err)
	}
	c.AccessExpiresAt, c.RefreshExpiresAt = accessExpires.Time, refreshExpires.Time
	return c, nil
}

// nullTime stores a token that never expires as NULL.
func nullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: !t.IsZero()}
}
