package voiceevents

import (
	"context"
	"github.com/thethan/golfscore/internal/auth"

	"github.com/thethan/golfscore/internal/domain"
	"github.com/thethan/golfscore/internal/rounds"
	"github.com/thethan/golfscore/internal/voice"
)

// Service wires together the parser, persistence, and rounds service
// to provide a single entry point for handling voice commands.
type Service interface {
	HandleVoice(ctx context.Context, userID auth.UserID, roundID, text string) error
	ListForRound(ctx context.Context, userID auth.UserID, roundID string) ([]domain.VoiceEvent, error)
}

type service struct {
	repo   Repository
	parser voice.Parser
	rounds rounds.Service
}

// NewService builds a Service from its dependencies.
func NewService(repo Repository, parser voice.Parser, roundsSvc rounds.Service) Service {
	return &service{repo: repo, parser: parser, rounds: roundsSvc}
}

// HandleVoice parses the raw speech, records the voice event, and
// applies the resulting update to the round/holes.
func (s *service) HandleVoice(ctx context.Context, userID auth.UserID, roundID, text string) error {
	parsed, err := s.parser.Parse(text)
	if err != nil {
		return err
	}

	userIdString := string(userID)

	if _, err := s.repo.Insert(ctx, userIdString, roundID, text, parsed); err != nil {
		return err
	}

	update := rounds.ParsedHoleUpdate{
		HoleNumber: parsed.HoleNumber,
		Strokes:    parsed.Strokes,
		Putts:      parsed.Putts,
		Clubs:      parsed.Clubs,
	}

	return s.rounds.ApplyVoiceUpdate(ctx, userID, roundID, update)
}

// ListForRound returns the stored voice events for a given round.
func (s *service) ListForRound(ctx context.Context, userID auth.UserID, roundID string) ([]domain.VoiceEvent, error) {
	userIdString := string(userID)

	return s.repo.ListByRound(ctx, userIdString, roundID)
}
