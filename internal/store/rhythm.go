package store

import (
	"time"

	"github.com/fogfactory/crown-and-borough/internal/rhythm"
)

// FirstDeadline is the deadline of the first turn of a game started at now: the
// second slot after the start, so that the first turn is never rushed. It is
// nil without a rhythm.
func FirstDeadline(gameRhythm *rhythm.Rhythm, now time.Time) (*time.Time, error) {
	if gameRhythm == nil {
		return nil, nil
	}
	deadline, err := rhythm.Next(*gameRhythm, rhythm.Deadline{GameStart: now, TurnStart: now, Skip: true})
	if err != nil {
		return nil, err
	}
	return &deadline, nil
}

// NextDeadline is the deadline of the turn that starts at now when the turn
// whose deadline was previous resolves: nil without a rhythm.
func NextDeadline(gameRhythm *rhythm.Rhythm, gameStart time.Time, previous *time.Time, now time.Time) (*time.Time, error) {
	if gameRhythm == nil {
		return nil, nil
	}
	deadline, err := rhythm.Next(*gameRhythm, rhythm.Deadline{
		GameStart: gameStart,
		TurnStart: now,
		Skip:      rhythm.ShouldSkip(previous, now),
	})
	if err != nil {
		return nil, err
	}
	return &deadline, nil
}

// DeadlinePassed reports whether a turn deadline is at or before now: the
// automatic resolution is engaged and orders can no longer change. A turn
// without deadline never passes.
func DeadlinePassed(deadline *time.Time, now time.Time) bool {
	return deadline != nil && !now.Before(*deadline)
}
