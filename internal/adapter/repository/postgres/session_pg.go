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

func (r *SessionPG) GetSession(ctx context.Context, id string) (*domain.Session, error) {
	r.logger.Debug("Getting session from database", "session_id", id)

	query := "select * from sessions where id = $1"

	session, err := postgresql.GetOne[domain.Session](ctx, r.db, query, id)
	if err != nil {
		r.logger.Error("Failed to get session", "error", err)
		return nil, err
	}

	r.logger.Info("Got session", "session_id", id)
	return session, nil
}

func (r *SessionPG) AddSession(ctx context.Context, session domain.Session) (string, error) {
	r.logger.Debug("Creating session in database",
		"name", session.Name,
		"avatar_url", session.AvatarURL)

	query := "insert into sessions (name, avatar_url) values ($1, $2) returning id"

	var id string
	err := r.db.QueryRow(ctx, query, session.Name, session.AvatarURL).Scan(&id)
	if err != nil {
		r.logger.Error("Failed to create session", "error", err)
		return "", err
	}

	r.logger.Info("Created session", "session_id", id)
	return id, nil
}

func (r *SessionPG) UpdateName(ctx context.Context, newName string) error {
	query := "update sessions set name = $1 where id = $2"
	_, err := r.db.Exec(ctx, query, newName, ctx.Value("session_id").(string))

	if err != nil {
		return err
	}

	return nil
}
