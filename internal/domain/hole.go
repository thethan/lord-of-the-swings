package domain

// Hole stores per-hole scoring details for a round.
type Hole struct {
	ID         string `json:"id"`
	RoundID    string `json:"roundId"`
	HoleNumber int    `json:"holeNumber"`
	Strokes    *int   `json:"strokes"`
	Putts      *int   `json:"putts"`
	Within100  *bool  `json:"within_100"`
	BallsLost  *int   `json:"balls_lost"`

	HoleShots []HoleShot `json:"holeShots"`
}
