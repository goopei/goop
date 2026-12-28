package postgresql

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
)

type store struct {
	// A pool, as one pgx.Conn cannot serve concurrent requests.
	conn *pgxpool.Pool
}

func NewStore(conn *pgxpool.Pool) sandboxes.Store {
	return &store{
		conn: conn,
	}
}

func (s store) Create(ctx context.Context, userID string, spec sandboxes.Spec) (sandboxes.Sandbox, error) {
	// NULLIF: sandboxes created without a key must not collide on the UNIQUE column.
	query := `INSERT INTO sandboxes (id, user_id, idempotency_key, spec) VALUES ($1, $2, NULLIF($3, ''), $4)`
	id, err := uuid.NewV7()
	if err != nil {
		return sandboxes.Sandbox{}, err
	}
	_, err = s.conn.Exec(ctx, query, id.String(), userID, spec.IdempotencyKey, spec)
	if err != nil {
		return sandboxes.Sandbox{}, err
	}

	return sandboxes.Sandbox{
		ID:     id.String(),
		UserID: userID,
		Spec:   spec,
	}, nil
}

// COALESCE in the reads: sandboxes made before users existed have no user.
func (s store) Get(ctx context.Context, id string) (sandboxes.Sandbox, error) {
	query := `SELECT id, COALESCE(user_id, ''), spec, status FROM sandboxes WHERE id = $1`
	var ws sandboxes.Sandbox
	err := s.conn.QueryRow(ctx, query, id).Scan(&ws.ID, &ws.UserID, &ws.Spec, &ws.Status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return sandboxes.Sandbox{}, sandboxes.ErrNotFound
		}
		return sandboxes.Sandbox{}, err
	}

	return ws, nil
}

func (s store) GetByIdempotencyKey(ctx context.Context, key string) (sandboxes.Sandbox, error) {
	query := `SELECT id, COALESCE(user_id, ''), spec, status FROM sandboxes WHERE idempotency_key = $1`
	var ws sandboxes.Sandbox
	err := s.conn.QueryRow(ctx, query, key).Scan(&ws.ID, &ws.UserID, &ws.Spec, &ws.Status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return sandboxes.Sandbox{}, sandboxes.ErrNotFound
		}
		return sandboxes.Sandbox{}, err
	}

	return ws, nil
}

func (s store) SetStatus(ctx context.Context, id string, status apiv1.SandboxStatus) error {
	tag, err := s.conn.Exec(ctx, `UPDATE sandboxes SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return sandboxes.ErrNotFound
	}
	return nil
}
