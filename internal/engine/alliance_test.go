package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func allianceBalance() assetgen.Balance {
	return assetgen.Balance{Alliance: assetgen.AllianceBalance{
		SuccessionRanks: []int{3, 2, 1},
		TitleRanks: map[models.FiefTitle]int{
			models.FiefTitleBarony: 1, models.FiefTitleCounty: 2,
			models.FiefTitleMarquisate: 3, models.FiefTitleDuchy: 4,
		},
		CrownRank:    5,
		DensityBonus: 1,
	}}
}

func allianceState() *models.GameState {
	holder := models.NobleID("N1")
	return &models.GameState{
		Players: []models.Player{{ID: "P1"}, {ID: "P2"}},
		Nobles: []models.Noble{
			{ID: "N1", OwnerID: "P1", Sex: models.SexMale},
			{ID: "N2", OwnerID: "P1", Sex: models.SexMale},
			{ID: "N3", OwnerID: "P2", Sex: models.SexFemale},
			{ID: "N4", OwnerID: "P2", Sex: models.SexFemale},
			{ID: "N5", OwnerID: "P2", Sex: models.SexFemale},
		},
		Fiefs: []models.Fief{{ID: "F1", OwnerID: "P1", HolderNobleID: &holder, Title: models.FiefTitleDuchy}},
	}
}

func TestAllianceWeightTakesWeakerSpouse(t *testing.T) {
	state := allianceState()
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3"}}
	// N1: head (3) + duchy (4) = 7; N3: head (3) = 3.
	if got, ok := AllianceWeight(state, allianceBalance(), state.Marriages[0]); !ok || got != 3 {
		t.Fatalf("weight = %d, %v; want 3", got, ok)
	}
}

func TestAllianceWeightLastSuccessionRankCoversLaterPositions(t *testing.T) {
	state := allianceState()
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N5"}}
	// N5 is third in P2's line (1); N2 second in P1's line (2).
	if got, _ := AllianceWeight(state, allianceBalance(), state.Marriages[0]); got != 1 {
		t.Fatalf("weight = %d, want 1", got)
	}
}

func TestAllianceWeightDensityBonusIsUncapped(t *testing.T) {
	state := allianceState()
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3"}, {NobleA: "N2", NobleB: "N4"}}
	if got, _ := AllianceWeight(state, allianceBalance(), state.Marriages[1]); got != 3 {
		t.Fatalf("second marriage weight = %d, want 3 (2 + density)", got)
	}
	if got, _ := AllianceWeight(state, allianceBalance(), state.Marriages[0]); got != 4 {
		t.Fatalf("first marriage weight = %d, want 4 (3 + density)", got)
	}
}

func TestBastardMarriageIsSecondaryAndNeverHead(t *testing.T) {
	state := allianceState()
	state.Nobles[1].Dignities = []models.Dignity{models.DignityBastard}
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3"}, {NobleA: "N2", NobleB: "N4"}}
	if got, ok := MarriageCategory(state, allianceBalance(), state.Marriages[1]); !ok || got != AllianceSecondary {
		t.Fatalf("bastard marriage category = %q, %v; want secondary", got, ok)
	}
	if got, _ := AllianceWeight(state, allianceBalance(), state.Marriages[0]); got != 3 {
		t.Fatalf("weight = %d, want 3 (no density from a bastard marriage)", got)
	}
	// Alone, a bastard marriage is not a head either.
	state.Marriages = state.Marriages[1:]
	if got, ok := MarriageCategory(state, allianceBalance(), state.Marriages[0]); !ok || got != AllianceSecondary {
		t.Fatalf("lone bastard marriage category = %q, %v; want secondary", got, ok)
	}
	if _, found := ActiveHeadMarriage(state, allianceBalance(), "P1"); found {
		t.Fatal("a bastard marriage must not be an active head")
	}
}

func TestMarriageBetweenFirstHeirsIsHeadWhateverItsWeight(t *testing.T) {
	state := allianceState()
	state.Fiefs = nil
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3"}}
	// Both spouses lead their line and hold no title: weight 3.
	if got, ok := MarriageCategory(state, allianceBalance(), state.Marriages[0]); !ok || got != AllianceHead {
		t.Fatalf("category = %q, %v; want head", got, ok)
	}
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N5"}}
	if got, _ := MarriageCategory(state, allianceBalance(), state.Marriages[0]); got != AllianceHead {
		t.Fatalf("category = %q, want head: the only marriage between two houses is the best of both", got)
	}
}

func TestMarriageCategoryHeadOnlyWhenBestForBothHouses(t *testing.T) {
	state := allianceState()
	// N1-N3 weighs 3 + 1; N2-N5 weighs 1 + 1; N2-N5 loses to N1-N3 for both houses.
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N5", Turn: 1}, {NobleA: "N1", NobleB: "N3", Turn: 2}}
	balance := allianceBalance()
	if got, _ := MarriageCategory(state, balance, state.Marriages[1]); got != AllianceHead {
		t.Fatalf("heavier marriage = %q, want head", got)
	}
	if got, _ := MarriageCategory(state, balance, state.Marriages[0]); got != AllianceSecondary {
		t.Fatalf("lighter marriage = %q, want secondary", got)
	}
}

func TestMarriageCategoryNeedsTheBestOfBothHouses(t *testing.T) {
	state := allianceState()
	state.Players = append(state.Players, models.Player{ID: "P3"})
	state.Nobles = append(state.Nobles, models.Noble{ID: "N6", OwnerID: "P3", Sex: models.SexFemale})
	// P1's best is N1-N3 (weight 3) but P2's best is N4-N6... N4 is second in
	// P2's line (2), N6 leads P3's (3): weight 2. N1-N3 weighs 3 and wins P2.
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}, {NobleA: "N4", NobleB: "N6", Turn: 2}}
	balance := allianceBalance()
	if got, _ := MarriageCategory(state, balance, state.Marriages[0]); got != AllianceHead {
		t.Fatalf("N1-N3 = %q, want head", got)
	}
	if got, _ := MarriageCategory(state, balance, state.Marriages[1]); got != AllianceSecondary {
		t.Fatalf("N4-N6 = %q, want secondary: P2 already has its head", got)
	}
}

func TestMarriageCategoryReclassifiesOnTitleLossAndDeath(t *testing.T) {
	state := allianceState()
	state.Fiefs = append(state.Fiefs,
		models.Fief{ID: "F2", OwnerID: "P1", HolderNobleID: ptrNoble("N2"), Title: models.FiefTitleDuchy},
		models.Fief{ID: "F3", OwnerID: "P2", HolderNobleID: ptrNoble("N4"), Title: models.FiefTitleDuchy})
	// N1-N3 weighs 3 + 1; N2-N4 weighs min(2+4, 2+4) + 1 = 7.
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}, {NobleA: "N2", NobleB: "N4", Turn: 2}}
	balance := allianceBalance()
	if got, _ := MarriageCategory(state, balance, state.Marriages[1]); got != AllianceHead {
		t.Fatalf("before = %q, want head", got)
	}
	state.Fiefs[2].HolderNobleID = nil
	if got, _ := MarriageCategory(state, balance, state.Marriages[1]); got != AllianceSecondary {
		t.Fatalf("after title loss = %q, want secondary", got)
	}
	state.Nobles = slices.DeleteFunc(slices.Clone(state.Nobles), func(n models.Noble) bool { return n.ID == "N2" })
	if _, ok := MarriageCategory(state, balance, state.Marriages[1]); ok {
		t.Fatal("a marriage ended by a death has no category")
	}
}

func TestActiveHeadMarriageIsHighestWeightAndRebasculates(t *testing.T) {
	balance := allianceBalance()
	state := allianceState()
	state.Fiefs = append(state.Fiefs,
		models.Fief{ID: "F2", OwnerID: "P1", HolderNobleID: ptrNoble("N2"), Title: models.FiefTitleCounty},
		models.Fief{ID: "F3", OwnerID: "P2", HolderNobleID: ptrNoble("N4"), Title: models.FiefTitleCounty})
	// N2-N3: min(2+2, 3) + 1 = 4. N1-N4: min(3+4, 2+2) + 1 = 5, heavier.
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N3", Turn: 1}, {NobleA: "N1", NobleB: "N4", Turn: 2}}
	active, ok := ActiveHeadMarriage(state, balance, "P1")
	if !ok || active.NobleA != "N1" {
		t.Fatalf("active = %+v, %v; want N1-N4", active, ok)
	}
	if got, _ := MarriageCategory(state, balance, state.Marriages[0]); got != AllianceSecondary {
		t.Fatalf("other marriage = %s, want secondary", got)
	}
	// The noble carrying the active head dies: the next marriage takes over.
	state.Nobles = slices.DeleteFunc(slices.Clone(state.Nobles), func(n models.Noble) bool { return n.ID == "N1" })
	active, ok = ActiveHeadMarriage(state, balance, "P1")
	if !ok || active.NobleA != "N2" {
		t.Fatalf("after death active = %+v, %v; want N2-N3", active, ok)
	}
	if got, _ := MarriageCategory(state, balance, active); got != AllianceHead {
		t.Fatalf("new active = %s, want head", got)
	}
}

func ptrNoble(id models.NobleID) *models.NobleID { return &id }

func TestCrownRankReplacesLowerFiefRankInTheWeight(t *testing.T) {
	balance := allianceBalance()
	state := allianceState() // N1: line head (3) and duke (4)
	if got, _ := nobleAllianceWeight(state, balance.Alliance, "N1"); got != 7 {
		t.Fatalf("duke weight = %d, want 7", got)
	}
	king := models.NobleID("N1")
	state.King = &king
	if got, _ := nobleAllianceWeight(state, balance.Alliance, "N1"); got != 8 {
		t.Fatalf("king and duke weight = %d, want 3+5", got)
	}
	// A king with no fief uses the crown rank alone.
	state.Fiefs = nil
	if got, _ := nobleAllianceWeight(state, balance.Alliance, "N1"); got != 8 {
		t.Fatalf("landless king weight = %d, want 3+5", got)
	}
}

func TestCrownFlipsTheActiveHeadMarriage(t *testing.T) {
	balance := allianceBalance()
	state := allianceState()
	// N2-N3: min(2, 3) + 1 = 3. N1-N4: min(7, 2) + 1 = 3, the older one wins.
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N3", Turn: 1}, {NobleA: "N1", NobleB: "N4", Turn: 2}}
	active, ok := ActiveHeadMarriage(state, balance, "P1")
	if !ok || active.NobleA != "N2" {
		t.Fatalf("active before the crown = %+v, %v; want N2-N3", active, ok)
	}
	king := models.NobleID("N4")
	state.King = &king
	active, ok = ActiveHeadMarriage(state, balance, "P1")
	if !ok || active.NobleA != "N1" {
		t.Fatalf("active once N4 is king = %+v, %v; want N1-N4", active, ok)
	}
}

func TestHeadAlliancesListsTheHeadPairWithItsMarriages(t *testing.T) {
	state := allianceState()
	balance := allianceBalance()
	if got := HeadAlliances(state, balance); got == nil || len(got) != 0 {
		t.Fatalf("no marriage = %+v, want an empty list", got)
	}
	// Two alliances join P1 and P2; the heavier one is the head, both count.
	state.Marriages = []models.Marriage{{NobleA: "N2", NobleB: "N5", Turn: 1}, {NobleA: "N1", NobleB: "N3", Turn: 2}}
	want := []HeadAlliance{{Players: [2]models.PlayerID{"P1", "P2"}, Marriages: 2}}
	if got := HeadAlliances(state, balance); !slices.Equal(got, want) {
		t.Fatalf("head alliances = %+v, want %+v", got, want)
	}
	// A marriage inside one house locks nobody.
	state.Marriages = []models.Marriage{{NobleA: "N3", NobleB: "N4", Turn: 1}}
	if got := HeadAlliances(state, balance); len(got) != 0 {
		t.Fatalf("same-house marriage = %+v, want none", got)
	}
	if got := HeadAlliances(nil, balance); got == nil || len(got) != 0 {
		t.Fatalf("nil state = %+v, want an empty list", got)
	}
}

func TestBuildTurnReportRecordsTheHeadAlliances(t *testing.T) {
	state := allianceState()
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	report := BuildTurnReportWithBalance(state, state, nil, nil, 4, allianceBalance())
	want := []HeadAlliance{{Players: [2]models.PlayerID{"P1", "P2"}, Marriages: 1}}
	if !slices.Equal(report.HeadAlliances, want) {
		t.Fatalf("report head alliances = %+v, want %+v", report.HeadAlliances, want)
	}
}
