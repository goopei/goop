package postgresql

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/qualanwoodard/goop/api-server/internal/threads"
)

type store struct {
	conn *pgxpool.Pool
}

func NewStore(conn *pgxpool.Pool) threads.Store {
	return &store{conn: conn}
}

func (s store) Create(ctx context.Context, userID, kind, title string, data json.RawMessage) (threads.Thread, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return threads.Thread{}, err
	}
	t := threads.Thread{ID: id.String(), UserID: userID, Kind: kind, Title: title, Data: data}
	query := `INSERT INTO threads (id, user_id, kind, title, data) VALUES ($1, $2, $3, $4, $5) RETURNING created_at`
	err = s.conn.QueryRow(ctx, query, t.ID, userID, kind, title, data).Scan(&t.CreatedAt)
	return t, err
}

func (s store) Get(ctx context.Context, userID, id string) (threads.Thread, error) {
	query := `SELECT id, user_id, kind, title, data, created_at FROM threads WHERE id = $1 AND user_id = $2`
	var t threads.Thread
	err := s.conn.QueryRow(ctx, query, id, userID).Scan(&t.ID, &t.UserID, &t.Kind, &t.Title, &t.Data, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return threads.Thread{}, threads.ErrNotFound
	}
	return t, err
}

// shortcut: the newest 50 and no paging, page once a user has more threads than that.
func (s store) List(ctx context.Context, userID string) ([]threads.Thread, error) {
	// A v7 id sorts by creation time, which orders threads made in the same instant too.
	query := `SELECT id, user_id, kind, title, data, created_at FROM threads WHERE user_id = $1 ORDER BY id DESC LIMIT 50`
	rows, err := s.conn.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (threads.Thread, error) {
		var t threads.Thread
		err := row.Scan(&t.ID, &t.UserID, &t.Kind, &t.Title, &t.Data, &t.CreatedAt)
		return t, err
	})
}
