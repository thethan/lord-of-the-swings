package domain

// ClubCategory categorizes a golf club into broad buckets.
type ClubCategory string

const (
	ClubCategoryIron   ClubCategory = "iron"
	ClubCategoryWedge  ClubCategory = "wedge"
	ClubCategoryDriver ClubCategory = "driver"
	ClubCategoryPutter ClubCategory = "putter"
	ClubCategoryOther  ClubCategory = "unknown"
)

// HoleShot represents a single shot hit on a particular hole.
type HoleShot struct {
	ID        string       `json:"id"`
	HoleID    string       `json:"holeId"`
	ShotOrder int          `json:"shotOrder"`
	ClubLabel string       `json:"clubLabel"`
	Category  ClubCategory `json:"category"`
	LoftDeg   *int         `json:"loftDeg"`
	DistanceM *float64     `json:"distanceM"`
	Source    string       `json:"source"`
}
