package voiceevents

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/thethan/golfscore/internal/domain"
)

// postgresRepository implements the voiceevents.Repository using
// PostgreSQL and database/sql.
type postgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository builds a new voice events repository.
func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

// Insert records a new voice event and returns the created row.
func (r *postgresRepository) Insert(
	ctx context.Context,
	userID, roundID, raw string,
	parsed any,
) (*domain.VoiceEvent, error) {
	var (
		id      string
		created time.Time
	)

	var parsedJSON []byte
	if parsed != nil {
		b, _ := json.Marshal(parsed) // best-effort; ignore marshal errors
		parsedJSON = b
	}

	err := r.db.QueryRowContext(ctx, `
INSERT INTO voice_events (id, user_id, round_id, raw_text, parsed_json)
VALUES (gen_random_uuid(), $1, $2, $3, $4)
RETURNING id, created_at;
`, userID, roundID, raw, parsedJSON).Scan(&id, &created)
	if err != nil {
		return nil, err
	}

	return &domain.VoiceEvent{
		ID:        id,
		UserID:    userID,
		RoundID:   roundID,
		RawText:   raw,
		CreatedAt: created,
	}, nil
}

// ListByRound returns all voice events for a given round and user,
// ordered newest-first so the most recent command appears at the top.
func (r *postgresRepository) ListByRound(
	ctx context.Context,
	userID, roundID string,
) ([]domain.VoiceEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, user_id, round_id, raw_text, created_at
FROM voice_events
WHERE round_id = $1 AND user_id = $2
ORDER BY created_at DESC;
`, roundID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.VoiceEvent
	for rows.Next() {
		var ev domain.VoiceEvent
		if err := rows.Scan(&ev.ID, &ev.UserID, &ev.RoundID, &ev.RawText, &ev.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, nil
}
