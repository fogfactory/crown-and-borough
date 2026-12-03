// Package rhythm computes the deadlines of a game's turns from the rhythm its
// creator chose. It is pure: every time is injected, nothing is read from the
// clock, so the stores and the tests agree on the same rules.
package rhythm

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Mode is how the deadlines of a game are laid out.
type Mode string

const (
	// ModeDaily puts a deadline at a time of day, every few days.
	ModeDaily Mode = "daily"
	// ModeSliding gives each turn a fixed duration from its start.
	ModeSliding Mode = "sliding"
)

const (
	minEveryDays = 1
	maxEveryDays = 7
	minMaxHours  = 1
	maxMaxHours  = 720
)

// ErrInvalid is wrapped by every validation failure of a Rhythm.
var ErrInvalid = errors.New("rhythm: invalid rhythm")

// Rhythm is the optional pace of a game. A game without one is resolved by
// its host only.
type Rhythm struct {
	Mode Mode `json:"mode" firestore:"mode"`
	// EveryDays, TimeOfDay ("HH:MM") and Timezone (IANA name) describe the
	// daily mode.
	EveryDays int    `json:"everyDays,omitempty" firestore:"everyDays,omitempty"`
	TimeOfDay string `json:"timeOfDay,omitempty" firestore:"timeOfDay,omitempty"`
	Timezone  string `json:"timezone,omitempty" firestore:"timezone,omitempty"`
	// MaxHours is the duration of a turn in the sliding mode.
	MaxHours int `json:"maxHours,omitempty" firestore:"maxHours,omitempty"`
}

// locations caches the zones already loaded: a deadline is computed at every
// turn start, and loading a zone parses the zone database each time.
var locations sync.Map // zone name -> *time.Location

// loadLocation is time.LoadLocation with a cache, and refuses "Local": it is
// the zone of the server host, not an IANA name.
func loadLocation(name string) (*time.Location, error) {
	if cached, ok := locations.Load(name); ok {
		return cached.(*time.Location), nil
	}
	if name == "Local" {
		return nil, invalid("unknown timezone %q", name)
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, invalid("unknown timezone %q", name)
	}
	locations.Store(name, location)
	return location, nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

// parseTimeOfDay reads "HH:MM".
func parseTimeOfDay(value string) (hour, minute int, err error) {
	hours, minutes, ok := strings.Cut(value, ":")
	if !ok || len(hours) != 2 || len(minutes) != 2 {
		return 0, 0, invalid("timeOfDay must be HH:MM")
	}
	hour, hourErr := strconv.Atoi(hours)
	minute, minuteErr := strconv.Atoi(minutes)
	if hourErr != nil || minuteErr != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, 0, invalid("timeOfDay must be HH:MM")
	}
	return hour, minute, nil
}

// Validate checks the rhythm; the error wraps ErrInvalid.
func (r Rhythm) Validate() error {
	switch r.Mode {
	case ModeDaily:
		if r.EveryDays < minEveryDays || r.EveryDays > maxEveryDays {
			return invalid("everyDays must be between %d and %d", minEveryDays, maxEveryDays)
		}
		if _, _, err := parseTimeOfDay(r.TimeOfDay); err != nil {
			return err
		}
		if strings.TrimSpace(r.Timezone) == "" {
			return invalid("timezone is required")
		}
		if _, err := loadLocation(r.Timezone); err != nil {
			return err
		}
		if r.MaxHours != 0 {
			return invalid("maxHours belongs to the sliding mode")
		}
	case ModeSliding:
		if r.MaxHours < minMaxHours || r.MaxHours > maxMaxHours {
			return invalid("maxHours must be between %d and %d", minMaxHours, maxMaxHours)
		}
		if r.EveryDays != 0 || r.TimeOfDay != "" || r.Timezone != "" {
			return invalid("everyDays, timeOfDay and timezone belong to the daily mode")
		}
	default:
		return invalid("mode must be %q or %q", ModeDaily, ModeSliding)
	}
	return nil
}

// Deadline is the input of Next.
type Deadline struct {
	// GameStart anchors the daily slots: they fall on its civil date (in the
	// rhythm's timezone) and every EveryDays days after.
	GameStart time.Time
	// TurnStart is when the turn whose deadline is wanted began.
	TurnStart time.Time
	// Skip pushes the deadline one slot further ("the hour after"): the turn
	// began early, so players are not rushed. Ignored in the sliding mode.
	Skip bool
}

// Next is the deadline of a turn: in the sliding mode TurnStart plus MaxHours;
// in the daily mode the first slot strictly after TurnStart, or the one after
// it when Skip is set. The result is in UTC.
func Next(r Rhythm, in Deadline) (time.Time, error) {
	if err := r.Validate(); err != nil {
		return time.Time{}, err
	}
	if r.Mode == ModeSliding {
		// Whole seconds: the stores keep time at different precisions.
		return in.TurnStart.Truncate(time.Second).Add(time.Duration(r.MaxHours) * time.Hour).UTC(), nil
	}
	location, err := loadLocation(r.Timezone)
	if err != nil {
		return time.Time{}, err
	}
	hour, minute, err := parseTimeOfDay(r.TimeOfDay)
	if err != nil {
		return time.Time{}, err
	}
	year, month, day := in.GameStart.In(location).Date()
	slot := func(index int) time.Time {
		return time.Date(year, month, day+index*r.EveryDays, hour, minute, 0, 0, location)
	}
	// Start a little before the answer: slots are at least one day apart, so
	// the first slot after TurnStart is within everyDays of its civil date.
	turnDate := in.TurnStart.In(location)
	anchor := time.Date(year, month, day, 0, 0, 0, 0, location)
	days := int(turnDate.Sub(anchor).Hours() / 24)
	index := max(0, days/r.EveryDays-2)
	for !slot(index).After(in.TurnStart) {
		index++
	}
	if in.Skip {
		index++
	}
	return slot(index).UTC(), nil
}

// ShouldSkip tells whether the turn that follows one resolved at resolvedAt
// gets the extra slot: the previous turn ended before its own deadline. A turn
// without deadline never skips.
func ShouldSkip(previousDeadline *time.Time, resolvedAt time.Time) bool {
	return previousDeadline != nil && resolvedAt.Before(*previousDeadline)
}
