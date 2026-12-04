package models_test

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestLadyDignitiesStackOnlyAcrossVisibility(t *testing.T) {
	visible := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityAstrologer}}
	hidden := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityWitch}}
	both := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityAstrologer, models.DignityWitch}}
	for _, dignity := range models.LadyDignities {
		for name, test := range map[string]struct {
			lady models.Noble
			want string
		}{
			"visible holder": {visible, pick(dignity.Effect().Hidden, "", "dignity_exclusive")},
			"hidden holder":  {hidden, pick(dignity.Effect().Hidden, "dignity_exclusive", "")},
			"holds both":     {both, "dignity_exclusive"},
		} {
			if dignity == models.DignityAstrologer || dignity == models.DignityWitch {
				continue // already held, or rejected as a duplicate
			}
			if reason := dignity.CanReceive(test.lady, false); reason != test.want {
				t.Errorf("%s on a %s: reason = %q, want %q", dignity, name, reason, test.want)
			}
		}
	}
	// The bastard is not a dignity of the ladies: it stacks with them.
	if reason := models.DignityBastard.CanReceive(both, false); reason != "" {
		t.Errorf("bastard on a lady with two dignities: reason = %q, want none", reason)
	}
}

// pick returns whenHidden for a hidden dignity and otherwise otherwise.
func pick(hidden bool, whenHidden, otherwise string) string {
	if hidden {
		return whenHidden
	}
	return otherwise
}

func TestRitualDignities(t *testing.T) {
	witch := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityWitch}}
	if got := witch.RitualDignities(); len(got) != 1 || got[0] != models.DignityWitch || witch.ProtectsFromPlague() {
		t.Errorf("witch: rituals %v, plague proof %v; want the witch ritual and no plague protection", got, witch.ProtectsFromPlague())
	}
	enchantress := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityEnchantress}, Status: models.NobleStatusDungeon}
	witch.Status = models.NobleStatusDungeon
	for _, lady := range []models.Noble{witch, enchantress} {
		if len(lady.RitualDignities()) != 1 {
			t.Errorf("%v in a dungeon: rituals %v, want one: she acts from the dungeon", lady.Dignities, lady.RitualDignities())
		}
	}
	astrologer := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityAstrologer}}
	if got := astrologer.RitualDignities(); len(got) != 1 || got[0] != models.DignityAstrologer || astrologer.CalamityForecast() != 4 {
		t.Errorf("astrologer: rituals %v, forecast %d; want her ritual and a forecast of 4", got, astrologer.CalamityForecast())
	}
	astrologer.Status = models.NobleStatusDungeon
	if len(astrologer.RitualDignities()) != 0 {
		t.Error("an astrologer in a dungeon performs a ritual")
	}
	poisoner := models.Noble{Sex: models.SexFemale, Dignities: []models.Dignity{models.DignityPoisoner}}
	if len(poisoner.RitualDignities()) != 0 || poisoner.Dignities[0].Effect().RivalConsumption != 1 {
		t.Error("the poisoner must burden rivals and perform no ritual")
	}
}

func TestEnchantressIsAHiddenLadyDignity(t *testing.T) {
	effect := models.DignityEnchantress.Effect()
	if effect.CardCode != "ENC" || !effect.FemaleOnly || !effect.Hidden || !effect.Ritual || !models.DignityEnchantress.IsValid() {
		t.Errorf("enchantress effect = %+v", effect)
	}
	if !slices.Contains(models.LadyDignities, models.DignityEnchantress) {
		t.Error("the enchantress is not in the ladies' deck list")
	}
}

func TestOnlyTheActiveEonSeesItsRegionOrders(t *testing.T) {
	eon := models.Noble{Status: models.NobleStatusFree, Dignities: []models.Dignity{models.DignityChevalierDEon}}
	if !eon.SeesRegionOrders() {
		t.Error("a free Eon does not see the orders of her region")
	}
	eon.Status = models.NobleStatusDungeon
	if eon.SeesRegionOrders() {
		t.Error("an Eon in a dungeon sees the orders of her region")
	}
	if (models.Noble{Status: models.NobleStatusFree, Dignities: []models.Dignity{models.DignityCastellan}}).SeesRegionOrders() {
		t.Error("a castellan sees the orders of a region")
	}
}
