package voice

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/thethan/golfscore/internal/domain"
)

// like "Hole 3 3, 1 putt. 6 iron 60 degree".
type ParsedHoleInput struct {
	HoleNumber int
	Strokes    *int
	Putts      *int
	Clubs      []domain.HoleShot
	Within100  *bool
	BallsLost  *int
}

// Parser converts a free-form string into structured ParsedHoleInput.
type Parser interface {
	Parse(input string) (*ParsedHoleInput, error)
}

type parser struct {
	reHole           *regexp.Regexp
	reScoreAfterHole *regexp.Regexp
	rePutts          *regexp.Regexp
	reIron           *regexp.Regexp
	reDegree         *regexp.Regexp
	reWithin100      *regexp.Regexp
	reBallsLost      *regexp.Regexp
}

// NewParser builds a regex-based parser tuned for our speech patterns.
func NewParser() Parser {
	return &parser{
		reHole:           regexp.MustCompile(`(?i)hole\s+(\d{1,2})`),
		reScoreAfterHole: regexp.MustCompile(`(?i)hole\s+\d{1,2}[:\s,]+(\d{1,2})`),
		rePutts:          regexp.MustCompile(`(?i)(\d+)\s*putt`),
		reIron:           regexp.MustCompile(`(?i)(\d+)\s*iron`),
		reDegree:         regexp.MustCompile(`(?i)(\d{2})\s*degree|(\d{2})degree`),
		reWithin100:      regexp.MustCompile(`(?i)(within|inside|under)\s+100`),
		reBallsLost:      regexp.MustCompile(`(?i)(lost|lose|losing)\s+(\d+)\s*balls?`),
	}
}

// Parse attempts to extract hole number, score, putts and clubs from
// the recognized speech text. It's intentionally tolerant of small
// formatting variations coming from STT engines.
func (p *parser) Parse(input string) (*ParsedHoleInput, error) {
	s := strings.ToLower(strings.TrimSpace(input))
	out := &ParsedHoleInput{}

	// 1) Hole number is required ("hole 3", "Hole 7:", etc.).
	if m := p.reHole.FindStringSubmatch(s); m != nil {
		h, _ := strconv.Atoi(m[1])
		out.HoleNumber = h
	} else {
		return nil, fmt.Errorf("no hole number in input")
	}

	// 2) Score immediately after hole reference: "Hole 3: 4" or
	// "Hole 3 4". We first try the more explicit pattern, then a
	// looser fallback.
	if m := p.reScoreAfterHole.FindStringSubmatch(s); m != nil {
		v, _ := strconv.Atoi(m[1])
		out.Strokes = &v
	} else {
		parts := strings.Fields(s)
		for i, tok := range parts {
			if tok == "hole" && i+2 < len(parts) {
				if parts[i+1] == strconv.Itoa(out.HoleNumber) {
					if score, err := strconv.Atoi(strings.Trim(parts[i+2], ":,.")); err == nil {
						out.Strokes = &score
						break
					}
				}
			}
		}
	}

	// 2.5
	if p.reWithin100.MatchString(s) {
		within100 := true

		out.Within100 = &within100
	}

	// 2.6
	if m := p.reBallsLost.FindStringSubmatch(s); m != nil {
		v, _ := strconv.Atoi(m[2])
		out.BallsLost = &v
	}

	// 3) Putts: match "1 putt", "2 putts", etc.
	if m := p.rePutts.FindStringSubmatch(s); m != nil {
		v, _ := strconv.Atoi(m[1])
		out.Putts = &v
	}

	// 4) Clubs: infer a minimal HoleShot list based on phrases like
	// "6 iron" and "60 degree".
	var clubs []domain.HoleShot

	// Irons.
	for _, m := range p.reIron.FindAllStringSubmatch(s, -1) {
		loft, _ := strconv.Atoi(m[1])
		clubs = append(clubs, domain.HoleShot{
			ClubLabel: fmt.Sprintf("%d iron", loft),
			Category:  domain.ClubCategoryIron,
			LoftDeg:   &loft,
			Source:    "voice",
		})
	}

	// Wedges by loft (degrees).
	for _, m := range p.reDegree.FindAllStringSubmatch(s, -1) {
		var loftStr string
		if m[1] != "" {
			loftStr = m[1]
		} else if m[2] != "" {
			loftStr = m[2]
		}
		if loftStr == "" {
			continue
		}
		loft, _ := strconv.Atoi(loftStr)
		clubs = append(clubs, domain.HoleShot{
			ClubLabel: fmt.Sprintf("%d degree", loft),
			Category:  domain.ClubCategoryWedge,
			LoftDeg:   &loft,
			Source:    "voice",
		})
	}

	out.Clubs = clubs
	return out, nil
}
