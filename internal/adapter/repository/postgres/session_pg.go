package pgAdapter

import (
	"context"
	"imgBoard/internal/core/domain"
	"imgBoard/pkg/postgresql"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionPG struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

func NewPG(db *pgxpool.Pool, logger *slog.Logger) *SessionPG {
	return &SessionPG{
		db:     db,
		logger: logger,
	}
}

func (r *SessionPG) GetSession(ctx context.Context, id string) (domain.Session, error) {
	r.logger.Debug("Getting session from database", "session_id", id)

	query := "select name, avatar_id from sessions where id = $1"

	session, err := postgresql.GetOne[domain.Session](ctx, r.db, query, id)
	if err != nil {
		r.logger.Error("Failed to get session", "error", err)
		return domain.Session{}, err
	}

	r.logger.Info("Got session", "session_id", id)
	return *session, nil
}

func (r *SessionPG) AddSession(ctx context.Context, session domain.Session) (string, error) {
	r.logger.Debug("Creating session in database",
		"name", session.Name,
		"avatar_id", session.AvatarID)

	query := "insert into sessions (name, avatar_id) values ($1, $2) returning id"

	var id string
	err := r.db.QueryRow(ctx, query, session.Name, session.AvatarID).Scan(&id)
	if err != nil {
		r.logger.Error("Failed to create session", "error", err)
		return "", err
	}

	r.logger.Info("Created session", "session_id", id)
	return id, nil
}
