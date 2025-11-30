package user

import (
	"context"
	"database/sql"
	"errors"
	"github.com/thethan/golfscore/internal/auth"
	"github.com/thethan/golfscore/internal/log"
)

// internal/users/store.go
type userStore struct {
	logger *log.Logger
	db     *sql.DB
}

func NewUserStore(logger *log.Logger, db *sql.DB) *userStore {
	return &userStore{
		logger: logger,
		db:     db,
	}
}

func (s *userStore) FindOrCreateByGoogle(ctx context.Context, email, sub string) (auth.UserID, error) {
	// SELECT id FROM users WHERE google_sub = $1
	// if not found: INSERT (email, google_sub) RETURNING id
	var id string

	// Try to find by google_sub
	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM users WHERE google_sub = $1`,
		sub,
	).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		// Create new user
		err = s.db.QueryRowContext(ctx,
			`INSERT INTO users (email, google_sub) VALUES ($1, $2) RETURNING id`,
			email, sub,
		).Scan(&id)
	}
	if err != nil {
		return "", err
	}

	return auth.UserID(id), nil

}
