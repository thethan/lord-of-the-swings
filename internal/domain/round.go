package domain

import (
	"github.com/thethan/golfscore/internal/auth"
	"time"
)

type Round struct {
	ID         string             `json:"id"`
	UserID     auth.UserID        `json:"userId"`
	CourseName string             `json:"courseName"`
	TeeTime    time.Time          `json:"teeTime"`
	HolesCount int                `json:"holeCount"`
	Holes      []Hole             `json:"holes"`
	HoleShots  map[int][]HoleShot `json:"holeShots"`
}
