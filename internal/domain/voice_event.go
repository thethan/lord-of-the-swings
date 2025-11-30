package domain

import "time"

// VoiceEvent captures a raw speech input and basic metadata.
type VoiceEvent struct {
	ID        string    `json:"id"`
	RoundID   string    `json:"roundId"`
	UserID    string    `json:"userId"`
	RawText   string    `json:"rawText"`
	CreatedAt time.Time `json:"createdAt"`
}
