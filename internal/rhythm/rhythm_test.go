package rhythm

import (
	"errors"
	"testing"
	"time"
)

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func TestValidate(t *testing.T) {
	valid := []Rhythm{
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:00", Timezone: "Europe/Paris"},
		{Mode: ModeDaily, EveryDays: 7, TimeOfDay: "00:00", Timezone: "UTC"},
		{Mode: ModeSliding, MaxHours: 1},
		{Mode: ModeSliding, MaxHours: 720},
	}
	for _, r := range valid {
		if err := r.Validate(); err != nil {
			t.Errorf("%+v: %v", r, err)
		}
	}
	invalidRhythms := []Rhythm{
		{},
		{Mode: "weekly"},
		{Mode: ModeDaily, EveryDays: 0, TimeOfDay: "20:00", Timezone: "UTC"},
		{Mode: ModeDaily, EveryDays: 8, TimeOfDay: "20:00", Timezone: "UTC"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "8:00", Timezone: "UTC"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:00", Timezone: "Local"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "24:00", Timezone: "UTC"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:60", Timezone: "UTC"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:00", Timezone: "Mars/Olympus"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:00"},
		{Mode: ModeDaily, EveryDays: 1, TimeOfDay: "20:00", Timezone: "UTC", MaxHours: 3},
		{Mode: ModeSliding, MaxHours: 0},
		{Mode: ModeSliding, MaxHours: 721},
		{Mode: ModeSliding, MaxHours: 5, EveryDays: 1},
	}
	for _, r := range invalidRhythms {
		if err := r.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v, want ErrInvalid", r, err)
		}
	}
}

func TestNext(t *testing.T) {
	paris := mustLocation(t, "Europe/Paris")
	at := func(year int, month time.Month, day, hour, minute int) time.Time {
		return time.Date(year, month, day, hour, minute, 0, 0, paris)
	}
	daily := func(every int, timeOfDay string) Rhythm {
		return Rhythm{Mode: ModeDaily, EveryDays: every, TimeOfDay: timeOfDay, Timezone: "Europe/Paris"}
	}
	tests := []struct {
		name   string
		rhythm Rhythm
		start  time.Time
		turn   time.Time
		skip   bool
		want   time.Time
	}{
		{"same day before slot", daily(1, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 10, 9, 0), false, at(2026, 3, 10, 20, 0)},
		{"first turn skips one slot", daily(1, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 10, 9, 0), true, at(2026, 3, 11, 20, 0)},
		{"after the slot of the day", daily(1, "20:00"), at(2026, 3, 10, 21, 0), at(2026, 3, 10, 21, 0), false, at(2026, 3, 11, 20, 0)},
		{"strictly after the slot", daily(1, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 10, 20, 0), false, at(2026, 3, 11, 20, 0)},
		{"one second late is not early", daily(1, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 10, 20, 0).Add(time.Second), false, at(2026, 3, 11, 20, 0)},
		{"every two days keeps the anchor", daily(2, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 11, 9, 0), false, at(2026, 3, 12, 20, 0)},
		{"every two days, late turn", daily(2, "20:00"), at(2026, 3, 10, 9, 0), at(2026, 3, 12, 21, 0), false, at(2026, 3, 14, 20, 0)},
		{"every three days with skip", daily(3, "08:30"), at(2026, 3, 10, 9, 0), at(2026, 3, 13, 8, 30), true, at(2026, 3, 19, 8, 30)},
		{"long downtime", daily(1, "20:00"), at(2026, 1, 1, 9, 0), at(2026, 6, 15, 3, 0), false, at(2026, 6, 15, 20, 0)},
		{"spring forward gap keeps wall clock", daily(1, "02:30"), at(2026, 3, 27, 9, 0), at(2026, 3, 28, 3, 0), false, time.Date(2026, 3, 29, 3, 30, 0, 0, paris)},
		{"across spring forward, 20:00 stays 20:00", daily(1, "20:00"), at(2026, 3, 27, 9, 0), at(2026, 3, 28, 20, 0), false, at(2026, 3, 29, 20, 0)},
		{"across fall back", daily(1, "20:00"), at(2026, 10, 24, 9, 0), at(2026, 10, 25, 20, 0), false, at(2026, 10, 26, 20, 0)},
		{"two-day slots across fall back", daily(2, "20:00"), at(2026, 10, 23, 9, 0), at(2026, 10, 25, 20, 0), false, at(2026, 10, 27, 20, 0)},
		{"sliding adds hours", Rhythm{Mode: ModeSliding, MaxHours: 36}, at(2026, 3, 10, 9, 0), at(2026, 3, 10, 9, 0), false, at(2026, 3, 11, 21, 0)},
		{"sliding never skips", Rhythm{Mode: ModeSliding, MaxHours: 36}, at(2026, 3, 10, 9, 0), at(2026, 3, 10, 9, 0), true, at(2026, 3, 11, 21, 0)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Next(test.rhythm, Deadline{GameStart: test.start, TurnStart: test.turn, Skip: test.skip})
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(test.want) {
				t.Fatalf("deadline = %s, want %s", got.In(paris), test.want.In(paris))
			}
			if got.Location() != time.UTC {
				t.Fatalf("deadline is not in UTC: %s", got.Location())
			}
		})
	}
}

func TestNextRejectsInvalidRhythm(t *testing.T) {
	if _, err := Next(Rhythm{}, Deadline{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func TestShouldSkip(t *testing.T) {
	deadline := time.Date(2026, 3, 10, 20, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		previous *time.Time
		at       time.Time
		want     bool
	}{
		{"no deadline", nil, deadline, false},
		{"early", &deadline, deadline.Add(-time.Second), true},
		{"on the deadline", &deadline, deadline, false},
		{"late", &deadline, deadline.Add(time.Second), false},
	}
	for _, test := range tests {
		if got := ShouldSkip(test.previous, test.at); got != test.want {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}
