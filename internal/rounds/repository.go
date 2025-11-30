package rounds

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/thethan/golfscore/internal/auth"

	"github.com/thethan/golfscore/internal/domain"
)

// postgresRepository is a concrete implementation of Repository using
// PostgreSQL and database/sql. All operations are scoped by user ID
// where appropriate to enforce basic data isolation.
type postgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository constructs a new rounds repository.
func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

// CreateRound inserts a new round row and returns the generated ID.
func (r *postgresRepository) CreateRound(ctx context.Context, rd *domain.Round) error {
	const q = `
INSERT INTO rounds (id, user_id, course_name, tee_time, holes)
VALUES (gen_random_uuid(), $1, $2, $3, $4)
RETURNING id;
`

	return r.db.QueryRowContext(ctx, q,
		rd.UserID,
		rd.CourseName,
		rd.TeeTime,
		rd.HolesCount,
	).Scan(&rd.ID)
}

// GetRoundWithHoles fetches a round plus all of its holes for a user.
func (r *postgresRepository) GetRoundWithHoles(ctx context.Context, userID auth.UserID, roundID string) (*RoundWithHoles, error) {
	var round domain.Round

	err := r.db.QueryRowContext(ctx, `
SELECT id, user_id, course_name, tee_time, holes
FROM rounds
WHERE id = $1 AND user_id = $2;
`, roundID, userID).Scan(
		&round.ID, &round.UserID, &round.CourseName, &round.TeeTime, &round.HolesCount,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT id, round_id, hole_number, strokes, putts
FROM holes
WHERE round_id = $1
ORDER BY hole_number;
`, roundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holes []domain.Hole
	for rows.Next() {
		var h domain.Hole
		if err := rows.Scan(&h.ID, &h.RoundID, &h.HoleNumber, &h.Strokes, &h.Putts); err != nil {
			return nil, err
		}
		holes = append(holes, h)
	}

	return &RoundWithHoles{Round: &round, Holes: holes}, nil
}

// GetRounds fetches a round plus all of its holes for a user.
// todo add pagination to this
func (r *postgresRepository) GetRounds(ctx context.Context, userID auth.UserID, limit int, offset int) ([]domain.Round, error) {
	var rounds []domain.Round

	rows, err := r.db.QueryContext(ctx, `
SELECT id, user_id, course_name, tee_time, holes
FROM rounds
WHERE user_id = $1
ORDER BY tee_time
LIMIT $2 OFFSET $3;
`, userID, limit, offset)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var round domain.Round
		err = rows.Scan(
			&round.ID, &round.UserID, &round.CourseName, &round.TeeTime, &round.HolesCount,
		)
		if err != nil {
			return nil, err
		}

		rounds = append(rounds, round)
	}

	return rounds, nil
}

// UpsertHoleFromVoice applies a ParsedHoleUpdate inside a transaction:
// - ensures the round belongs to the user
// - upserts the hole row for the given hole number
// - replaces any prior "voice"-sourced shots for this hole
func (r *postgresRepository) UpsertHoleFromVoice(ctx context.Context, userID auth.UserID, roundID string, u ParsedHoleUpdate) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Verify that the round exists and is owned by this user.
	var roundExists string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM rounds WHERE id = $1 AND user_id = $2`,
		roundID, userID,
	).Scan(&roundExists); err != nil {
		if err == sql.ErrNoRows {
			return errors.New("round_not_found")
		}
		return err
	}

	// Upsert the hole row.
	var holeID string
	err = tx.QueryRowContext(ctx, `
INSERT INTO holes (id, round_id, hole_number, strokes, putts, updated_from)
VALUES (gen_random_uuid(), $1, $2, $3, $4, 'voice')
ON CONFLICT (round_id, hole_number)
DO UPDATE SET
  strokes = COALESCE(EXCLUDED.strokes, holes.strokes),
  putts   = COALESCE(EXCLUDED.putts,   holes.putts),
  updated_from = 'voice',
  updated_at = now()
RETURNING id;
`, roundID, u.HoleNumber, u.Strokes, u.Putts).Scan(&holeID)
	if err != nil {
		return err
	}

	// If we received explicit club info, replace previous "voice" shots.
	if len(u.Clubs) > 0 {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM hole_shots WHERE hole_id = $1 AND source = 'voice'`, holeID,
		); err != nil {
			return err
		}

		for i := range u.Clubs {
			c := u.Clubs[i]
			if _, err := tx.ExecContext(ctx, `
INSERT INTO hole_shots (id, hole_id, shot_order, club_label, club_cat, loft_deg, source)
VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, 'voice');
`, holeID, i+1, c.ClubLabel, c.Category, c.LoftDeg); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// existing NewRepository(...) here

// GetRoundActivity returns per-hole stats for a specific round owned by userID.
func (r *postgresRepository) GetRoundActivity(ctx context.Context, userID auth.UserID, roundID string) (*domain.Round, error) {
	const q = `
SELECT
    r.id,
    r.course_name,
    r.tee_time,
    h.hole_number,
    h.strokes,
    h.putts,
    h.balls_lost,
    h.within_100, 
    hs.shot_order,
    hs.club_label,
    hs.club_cat, 
    hs.distance_m,
    hs.source
FROM rounds r
JOIN holes h ON h.round_id = r.id
LEFT JOIN hole_shots hs on h.id = hs.hole_id
WHERE r.id = $1
  AND r.user_id = $2
ORDER BY h.hole_number, hs.shot_order;
`

	rows, err := r.db.QueryContext(ctx, q, roundID, userID)
	if err != nil {
		return nil, fmt.Errorf("query round activity: %w", err)
	}
	defer rows.Close()

	var (
		round     domain.Round
		holes     []domain.Hole
		holeShots map[int][]domain.HoleShot
	)

	first := true
	for rows.Next() {
		var (
			h  domain.Hole
			hs domain.HoleShot
		)
		var (
			roundIDDB    string
			courseName   string
			teeTime      sql.NullTime
			strokes      sql.NullInt32
			putts        sql.NullInt32
			ballsLost    sql.NullInt32
			within100Val sql.NullBool
			shotOrder    sql.Null[int32]
			clubLabel    sql.NullString
			clubCat      sql.NullString
			loftDeg      sql.NullInt32
			distanceM    sql.NullFloat64
			source       sql.NullString
		)

		if err := rows.Scan(
			&roundIDDB,
			&courseName,
			&teeTime,
			&h.HoleNumber,
			&strokes,
			&putts,
			&ballsLost,
			&within100Val,
			&shotOrder,
			&clubLabel,
			&clubCat,
			&loftDeg,
			&distanceM,
			&source,
		); err != nil {
			return nil, fmt.Errorf("scan round activity row: %w", err)
		}

		if first {
			roundID = roundIDDB
			round.ID = roundID
			round.CourseName = courseName
			if teeTime.Valid {
				round.TeeTime = teeTime.Time
			}
			first = false
		}

		if strokes.Valid {
			v := int(strokes.Int32)
			h.Strokes = &v
		}
		if putts.Valid {
			v := int(putts.Int32)
			h.Putts = &v
		}
		if ballsLost.Valid {
			v := int(ballsLost.Int32)
			h.BallsLost = &v
		}
		if within100Val.Valid {
			v := within100Val.Bool
			h.Within100 = &v
		}

		if shotOrder.Valid {
			hs.ShotOrder = int(shotOrder.V)
		}

		if clubCat.Valid {
			hs.Category = domain.ClubCategory(clubCat.String)
		}

		if clubLabel.Valid {
			hs.ClubLabel = clubLabel.String
		}

		if loftDeg.Valid {
			v := int(loftDeg.Int32)
			hs.LoftDeg = &v
		}

		if distanceM.Valid {
			v := float64(distanceM.Float64)
			hs.DistanceM = &v
		}

		if source.Valid {
			hs.Source = source.String
		}

		if source.Valid {
			if _, ok := holeShots[h.HoleNumber]; !ok {
				holeShots[h.HoleNumber] = make([]domain.HoleShot, 0)
			}

			holeShots[h.HoleNumber] = append(holeShots[h.HoleNumber], hs)

		}

		if len(holes) == 0 || holes[len(holes)-1].HoleNumber != h.HoleNumber {
			holes = append(holes, h)
		}

		holes[len(holes)-1].HoleShots = holeShots[h.HoleNumber]
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iter round activity rows: %w", err)
	}

	if first {
		// no rows
		return nil, sql.ErrNoRows
	}

	round.Holes = holes
	round.HoleShots = holeShots
	return &round, nil
}
