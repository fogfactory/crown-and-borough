package api

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestHeardRumors(t *testing.T) {
	rumors := []engine.RumorReport{
		{Key: "rumor.a.level1", Level: 1},
		{Key: "rumor.b.level1", Level: 1},
		{Key: "rumor.c.level1", Level: 1},
		{Key: "rumor.d.level1", Level: 1},
		{Key: "rumor.e.level1", Level: 1},
		{Key: "rumor.dignity_spy"},
		{Key: "rumor.always.calamity.level2", Level: 2},
		{Key: "rumor.always.assassination.killing"},
	}
	hearing := engine.RumorHearing{Count: 3, Spread: 1}
	for _, viewer := range []models.PlayerID{"p1", "p2", "p3"} {
		heard := heardRumors(rumors, hearing, viewer, 7)
		hand := 0
		for _, rumor := range heard {
			if !rumor.AlwaysHeard() {
				hand++
			}
		}
		if hand < 2 || hand > 4 {
			t.Fatalf("%s hears %d hand rumors", viewer, hand)
		}
		if len(heard) != hand+2 {
			t.Fatalf("%s: calamity and killing rumors must stay, got %v", viewer, heard)
		}
		again := heardRumors(rumors, hearing, viewer, 7)
		for i := range heard {
			if heard[i] != again[i] {
				t.Fatalf("%s: the draw is not stable", viewer)
			}
		}
	}
	if got := heardRumors(rumors, engine.RumorHearing{}, "p1", 7); len(got) != len(rumors) {
		t.Fatalf("a report without hearing tells everything, got %d", len(got))
	}
	if got := heardRumors(rumors, hearing, models.SpectatorViewer, 7); len(got) != len(rumors) {
		t.Fatalf("the observer hears everything, got %d", len(got))
	}
}
