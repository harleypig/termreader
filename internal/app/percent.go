package app

import (
	"errors"
	"math/big"
	"strings"
)

// Going to a percentage of the book (issue #283): the reader asks for a
// number from 0 to 100, and the session says which line that puts at the
// top. The percentage is the one the line at the top shows
// (common.PercentRead): of the lines of the book at this width.

// The reasons a typed percentage is refused (PercentError), as the bottom
// line says them.
var (
	ErrNoPercent       = errors.New("no percentage typed: a number from 0 to 100")
	ErrNotPercent      = errors.New("not a percentage")
	ErrPercentTooLarge = errors.New("more than 100%")
)

// PercentError is a typed percentage the session refuses, with what was
// typed.
type PercentError struct {
	Typed string
	Err   error
}

// Error says why the percentage is refused, and what was typed.
func (e *PercentError) Error() string {
	if e.Typed == "" {
		return e.Err.Error()
	}
	return e.Err.Error() + ": " + e.Typed + " - a number from 0 to 100"
}

// Unwrap returns the reason: ErrNoPercent, ErrNotPercent or
// ErrPercentTooLarge.
func (e *PercentError) Unwrap() error {
	return e.Err
}

// parsePercent returns a percentage typed as digits with at most one
// decimal point ("37", "37.5", ".5", "50."), exactly. Spaces at its ends do
// not count. Anything else - a sign, an exponent, a fraction, a comma, a
// second point - is refused, though big.Rat would read some of them, as is
// a number above 100.
func parsePercent(typed string) (*big.Rat, error) {
	text := strings.TrimSpace(typed)
	if text == "" {
		return nil, &PercentError{Err: ErrNoPercent}
	}

	digits, points := 0, 0
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '.':
			points++
		default:
			return nil, &PercentError{Typed: text, Err: ErrNotPercent}
		}
	}
	if digits == 0 || points > 1 {
		return nil, &PercentError{Typed: text, Err: ErrNotPercent}
	}

	percent, ok := new(big.Rat).SetString(text)
	if !ok {
		return nil, &PercentError{Typed: text, Err: ErrNotPercent}
	}
	if percent.Cmp(big.NewRat(100, 1)) > 0 {
		return nil, &PercentError{Typed: text, Err: ErrPercentTooLarge}
	}
	return percent, nil
}

// percentLine returns the first of totalLines lines whose PercentRead is
// percent or more: the line at the top that makes the line at the top of
// the reader show the percentage, or the nearest figure above it where no
// line shows it exactly (a short book). 0 is the first line and 100 the
// last; a book without lines has only line 0.
func percentLine(percent *big.Rat, totalLines int) int {
	if totalLines <= 0 {
		return 0
	}

	// PercentRead(line) = (line+1)*100/total, rounded down, so the first
	// line at or above percent is ceil(percent*total/100) - 1
	scaled := new(big.Rat).Mul(percent, big.NewRat(int64(totalLines), 100))
	ceil := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	if new(big.Int).Mul(ceil, scaled.Denom()).Cmp(scaled.Num()) < 0 {
		ceil.Add(ceil, big.NewInt(1))
	}
	return min(max(int(ceil.Int64())-1, 0), totalLines-1)
}

// PercentTarget returns the line that going to the percentage typed puts at
// the top of the reader, or a *PercentError for what cannot be gone to. It
// moves nothing: the display moves there as after any other key, which
// stops at the last position of the book and saves the place
// (ReaderMoved). The line is the start of a row; a row of space between
// two paragraphs gives way to the row of text after it, as a page key's
// does (PageTarget, #220).
func (s *Session) PercentTarget(typed string) (int, error) {
	percent, err := parsePercent(typed)
	if err != nil {
		return 0, err
	}

	line := percentLine(percent, len(s.lines))
	if space := s.spaceRow(); space != nil {
		for line < len(s.lines)-1 && space(line) {
			line++
		}
	}
	return line, nil
}
