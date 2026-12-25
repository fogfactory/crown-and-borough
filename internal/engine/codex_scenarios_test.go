package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// The scenarios of the codex deck "combat-support" (assets/codex) are replayed
// here, so that a rule change that invalidates a slide fails a test.

// codexTurnState is the board of the worked turn of the deck: Hugues (P1)
// holds ROS (2 troops, noble HUG) and FOU (1 troop, noble ODA), Brune (P2)
// holds ATL (2 troops, noble MIA); NOR is empty and touches ATL.
func codexTurnState(t *testing.T) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("ROS", "ROS", "ATL", "FOU"),
			territory("FOU", "FOU", "ROS", "ATL"),
			territory("ATL", "ATL", "ROS", "FOU", "NOR"),
			territory("NOR", "NOR", "ATL"),
		},
		[]models.Army{
			{ID: "ROS", OwnerID: "P1", TerritoryID: "ROS", Size: 2},
			{ID: "FOU", OwnerID: "P1", TerritoryID: "FOU", Size: 1},
			{ID: "ATL", OwnerID: "P2", TerritoryID: "ATL", Size: 2},
		},
	)
	addNoble(state, "HUG", "HUG", "P1", "ROS")
	addNoble(state, "ODA", "ODA", "P1", "FOU")
	addNoble(state, "MIA", "MIA", "P2", "ATL")
	addChain(t, state, "ROS", "HUG", models.Order{Type: models.OrderTypeAttack, PositionID: "ROS", TargetIDs: []models.TerritoryID{"ATL"}})
	return state
}

func TestCodexWorkedTurnSupportedAttackWins(t *testing.T) {
	state := codexTurnState(t)
	addChain(t, state, "FOU", "ODA", models.Order{Type: models.OrderTypeSupport, PositionID: "FOU", TargetIDs: []models.TerritoryID{"ROS", "ATL"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// 2 troops + 1 noble + 1 support (no noble bonus) = 4 against 2 + 1 = 3.
	if got := armyByID(t, resolution.State, "ROS").TerritoryID; got != "ATL" {
		t.Errorf("ROS army territory = %q, want ATL", got)
	}
	if got := armyByID(t, resolution.State, "ATL").TerritoryID; got != "NOR" {
		t.Errorf("Brune's army territory = %q, want NOR", got)
	}
	if got := nobleByID(t, resolution.State, "MIA").LocationID; got != "NOR" {
		t.Errorf("MIA location = %q, want NOR", got)
	}
}

// Without the support the attack weighs 3 against 3: the defense has the edge.
func TestCodexTiedAttackStaysPut(t *testing.T) {
	state := codexTurnState(t)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := armyByID(t, resolution.State, "ROS").TerritoryID; got != "ROS" {
		t.Errorf("ROS army territory = %q, want ROS after a tied attack", got)
	}
	if got := armyByID(t, resolution.State, "ATL").TerritoryID; got != "ATL" {
		t.Errorf("Brune's army territory = %q, want ATL", got)
	}
}

// A support is cut by an attack of another player, from a square other than
// the destination of the supported attack, even if that attack fails.
func TestCodexSupportCutRules(t *testing.T) {
	tests := []struct {
		name       string
		attackerOf string // owner of the army attacking FOU
		from       models.TerritoryID
		wantCut    bool
	}{
		{name: "another player from another square", attackerOf: "P2", from: "EXT", wantCut: true},
		{name: "another player from the destination", attackerOf: "P2", from: "ATL", wantCut: false},
		{name: "the supporter's own player", attackerOf: "P1", from: "EXT", wantCut: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// ROS (size 1 + noble = 2) attacks ATL (size 1 + noble = 2): only
			// the support of FOU (size 3) lets it win.
			armies := []models.Army{
				{ID: "ROS", OwnerID: "P1", TerritoryID: "ROS", Size: 1},
				{ID: "FOU", OwnerID: "P1", TerritoryID: "FOU", Size: 3},
				{ID: "ATL", OwnerID: "P2", TerritoryID: "ATL", Size: 1},
			}
			if test.from != "ATL" {
				armies = append(armies, models.Army{ID: "RAID", OwnerID: models.PlayerID(test.attackerOf), TerritoryID: test.from, Size: 1})
			}
			state := testState(t,
				[]models.Territory{
					territory("ROS", "ROS", "ATL", "FOU"),
					territory("FOU", "FOU", "ROS", "ATL", "EXT"),
					territory("ATL", "ATL", "ROS", "FOU", "NOR"),
					territory("NOR", "NOR", "ATL"),
					territory("EXT", "EXT", "FOU"),
				},
				armies,
			)
			addNoble(state, "HUG", "HUG", "P1", "ROS")
			addNoble(state, "ODA", "ODA", "P1", "FOU")
			addNoble(state, "MIA", "MIA", "P2", "ATL")
			addChain(t, state, "ROS", "HUG", models.Order{Type: models.OrderTypeAttack, PositionID: "ROS", TargetIDs: []models.TerritoryID{"ATL"}})
			addChain(t, state, "FOU", "ODA", models.Order{Type: models.OrderTypeSupport, PositionID: "FOU", TargetIDs: []models.TerritoryID{"ROS", "ATL"}})

			attackerID := models.ArmyID("RAID")
			if test.from == "ATL" {
				attackerID = "ATL"
			} else {
				addNoble(state, "RAI", "RAI", models.PlayerID(test.attackerOf), test.from)
			}
			noble := models.NobleID("RAI")
			if attackerID == "ATL" {
				noble = "MIA"
			}
			addChain(t, state, attackerID, noble, models.Order{Type: models.OrderTypeAttack, PositionID: test.from, TargetIDs: []models.TerritoryID{"FOU"}})
			validateTestState(t, state)

			resolution, err := Resolve(state, testBalance())
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			entered := armyByID(t, resolution.State, "ROS").TerritoryID == "ATL"
			if entered == test.wantCut {
				t.Errorf("ROS entered ATL = %t, want %t (support cut = %t)", entered, !test.wantCut, test.wantCut)
			}
		})
	}
}
