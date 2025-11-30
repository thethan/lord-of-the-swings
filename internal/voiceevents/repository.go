package voiceevents

import (
	"context"

	"github.com/thethan/golfscore/internal/domain"
)

// Repository provides persistence for voice events.
type Repository interface {
	Insert(ctx context.Context, userID, roundID, raw string, parsed any) (*domain.VoiceEvent, error)
	ListByRound(ctx context.Context, userID, roundID string) ([]domain.VoiceEvent, error)
}
