package rounds

import (
	"context"
	"github.com/thethan/golfscore/internal/auth"
	"time"

	"github.com/thethan/golfscore/internal/domain"
)

// ParsedHoleUpdate is the data needed from voice parsing to update
// a single hole (score, putts and club sequence).
type ParsedHoleUpdate struct {
	HoleNumber int
	Strokes    *int
	Putts      *int
	Clubs      []domain.HoleShot
}

// RoundWithHoles is returned to the client for a single round view.
type RoundWithHoles struct {
	Round *domain.Round `json:"round"`
	Holes []domain.Hole `json:"holes"`
}

// Repository defines the persistence operations required by Service.
type Repository interface {
	CreateRound(ctx context.Context, r *domain.Round) error
	GetRoundWithHoles(ctx context.Context, userID auth.UserID, roundID string) (*RoundWithHoles, error)
	UpsertHoleFromVoice(ctx context.Context, userID auth.UserID, roundID string, u ParsedHoleUpdate) error

	GetRounds(ctx context.Context, userID auth.UserID, limit int, offset int) ([]domain.Round, error)
	GetRoundActivity(ctx context.Context, userID auth.UserID, roundID string) (*domain.Round, error)
}

// Service contains the business logic for rounds.
type Service interface {
	CreateRound(ctx context.Context, userID auth.UserID, req CreateRoundReq) (*domain.Round, error)
	GetRound(ctx context.Context, userID auth.UserID, roundID string) (*RoundWithHoles, error)
	GetRounds(ctx context.Context, userID auth.UserID, limit int, offset int) ([]domain.Round, error)
	ApplyVoiceUpdate(ctx context.Context, userID auth.UserID, roundID string, u ParsedHoleUpdate) error
}

type service struct {
	repo Repository
}

// CreateRoundReq is a simple DTO for creating rounds.
type CreateRoundReq struct {
	CourseName string
	TeeTime    time.Time
	Holes      int // this turns into HoleCound
}

// NewService builds a Service from a repository implementation.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateRound creates a new round owned by the given user.
func (s *service) CreateRound(ctx context.Context, userID auth.UserID, req CreateRoundReq) (*domain.Round, error) {
	if req.Holes == 0 {
		req.Holes = 18
	}

	r := &domain.Round{
		UserID:     userID,
		CourseName: req.CourseName,
		TeeTime:    req.TeeTime,
		HolesCount: req.Holes,
	}

	if err := s.repo.CreateRound(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetRound returns the round with all its holes for a given user.
func (s *service) GetRound(ctx context.Context, userID auth.UserID, roundID string) (*RoundWithHoles, error) {
	return s.repo.GetRoundWithHoles(ctx, userID, roundID)
}

// GetRounds returns the round with all its holes for a given user.
func (s *service) GetRounds(ctx context.Context, userID auth.UserID, limit int, offset int) ([]domain.Round, error) {
	return s.repo.GetRounds(ctx, userID, limit, offset)
}

// ApplyVoiceUpdate persists the effects of a parsed voice command to
// the underlying round/holes/shots tables.
func (s *service) ApplyVoiceUpdate(ctx context.Context, userID auth.UserID, roundID string, u ParsedHoleUpdate) error {
	return s.repo.UpsertHoleFromVoice(ctx, userID, roundID, u)
}
