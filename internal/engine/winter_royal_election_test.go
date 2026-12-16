package engine

import (
	"fmt"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// holdFief makes the noble the titular of a new barony of its owner.
func holdFief(state *models.GameState, id models.NobleID) {
	var owner models.PlayerID
	for _, noble := range state.Nobles {
		if noble.ID == id {
			owner = noble.OwnerID
		}
	}
	n := len(state.Territories)
	middle := models.TerritoryID(fmt.Sprintf("Y%c%c", 'A'+n/26, 'A'+n%26))
	state.Territories = append(state.Territories, territory(string(middle), string(middle)))
	state.TerritoryStates[middle] = models.TerritoryState{}
	holdAsFiefMember(state, middle, owner)
	holder := id
	state.Fiefs[len(state.Fiefs)-1].HolderNobleID = &holder
}

// royalTestState extends the election test state: HUG (P1) and LEO (P2) are
// barons and bishops, ABE (P3) is a baron without clergy. Three titled nobles,
// two bishops: the royal election is open.
func royalTestState(t *testing.T) *models.GameState {
	t.Helper()
	state := electionTestState(t)
	for _, id := range []models.NobleID{"N1", "N2", "N3"} {
		holdFief(state, id)
	}
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	validateTestState(t, state)
	return state
}

func royalCandidacy(id models.OrderID, noble models.NobleCode) models.WinterOrder {
	return models.WinterOrder{ID: id, Type: models.WinterOrderTypeCandidacy, Election: models.ElectionKing, NobleCode: noble}
}

func royalBallot(id models.OrderID, noble models.NobleCode) models.WinterOrder {
	order := royalCandidacy(id, noble)
	order.Type = models.WinterOrderTypeVote
	return order
}

func royalResult(t *testing.T, events []Event) *ElectionResult {
	t.Helper()
	for _, event := range eventsOfType(events, EventTypeElectionResult) {
		if event.Election.Kind == models.ElectionKing {
			return event.Election
		}
	}
	t.Fatalf("no royal election result in %#v", events)
	return nil
}

func TestRoyalElectionCrownsAnointedCandidate(t *testing.T) {
	state := royalTestState(t)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
		"P1": {royalBallot("O1", "ABE")},
		"P2": {royalBallot("O1", "ABE")},
	})
	if resolution.State.King == nil || *resolution.State.King != "N3" {
		t.Fatalf("king = %v, want N3", resolution.State.King)
	}
	result := royalResult(t, resolution.Events)
	if result.Result != ElectionElected || result.Winner != "N3" || result.Cast != 3 || result.MinVotes != 3 {
		t.Fatalf("result = %#v", result)
	}
	if len(result.Candidates) != 1 || result.Candidates[0].Votes != 3 || !result.Candidates[0].Anointed {
		t.Fatalf("candidates = %#v, want ABE with 3 anointed voices", result.Candidates)
	}
	validateTestState(t, resolution.State)
}

func TestRoyalElectionNeedsAnointment(t *testing.T) {
	state := royalTestState(t)
	// P3 gets two more titled nobles, none of them clergy: ABE weighs 3 voices
	// but no bishop backs him.
	addNoble(state, "N5", "EDO", "P3", "DDD")
	addNoble(state, "N6", "GUY", "P3", "DDD")
	holdFief(state, "N5")
	holdFief(state, "N6")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
	})
	if resolution.State.King != nil {
		t.Fatalf("king = %v, want a vacant throne without the clergy's blessing", *resolution.State.King)
	}
	result := royalResult(t, resolution.Events)
	if result.Result != ElectionNoAnointment || result.Candidates[0].Votes != 3 || result.Candidates[0].Anointed {
		t.Fatalf("result = %#v, want 3 voices without anointment", result)
	}
}

func TestRoyalElectionVoicesAndThresholds(t *testing.T) {
	t.Run("below three voices", func(t *testing.T) {
		resolution := resolveElectionSheets(t, royalTestState(t), map[models.PlayerID][]models.WinterOrder{
			"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
			"P1": {royalBallot("O1", "ABE")},
		})
		if resolution.State.King != nil {
			t.Fatal("two voices must not elect a king")
		}
		if got := royalResult(t, resolution.Events).Result; got != ElectionNoMajority {
			t.Fatalf("result = %q, want no_majority", got)
		}
	})
	t.Run("tie", func(t *testing.T) {
		state := royalTestState(t)
		addNoble(state, "N5", "EDO", "P1", "AAA")
		holdFief(state, "N5")
		// EDO gets the two voices of P1 (HUG and EDO), ABE those of P2 and P3.
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {royalCandidacy("O1", "EDO"), royalBallot("O2", "EDO")},
			"P2": {royalBallot("O1", "ABE")},
			"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
		})
		if resolution.State.King != nil || royalResult(t, resolution.Events).Result != ElectionTie {
			t.Fatalf("king = %v, result = %#v", resolution.State.King, royalResult(t, resolution.Events))
		}
	})
	t.Run("dungeon noble gives no voice", func(t *testing.T) {
		state := royalTestState(t)
		addNoble(state, "N5", "EDO", "P1", "AAA") // keeps three voting titles open
		holdFief(state, "N5")
		setNobleStatus(state, "N3", models.NobleStatusDungeon)
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {royalCandidacy("O1", "EDO"), royalBallot("O2", "EDO")},
			"P3": {royalBallot("O1", "EDO")},
		})
		if reason := electionRejections(resolution.Events)["O1"]; reason != electionNoVoiceError {
			t.Fatalf("dungeon vote rejected with %q, want no_voice", reason)
		}
	})
}

func TestRoyalElectionOpening(t *testing.T) {
	sheets := map[models.PlayerID][]models.WinterOrder{"P1": {royalCandidacy("O1", "HUG"), royalBallot("O2", "HUG")}}
	closed := func(name string, state *models.GameState) {
		t.Run(name, func(t *testing.T) {
			resolution := resolveElectionSheets(t, state, sheets)
			if reason := electionRejections(resolution.Events)["O2"]; reason != "election_not_open" {
				t.Fatalf("rejections = %#v, want election_not_open", electionRejections(resolution.Events))
			}
		})
	}
	state := royalTestState(t)
	state.Bishops = state.Bishops[:1]
	closed("one bishop is not enough to anoint", state)

	state = royalTestState(t)
	state.Fiefs = state.Fiefs[:2]
	closed("fewer than three voting titles", state)

	state = royalTestState(t)
	king := models.NobleID("N4")
	state.King = &king
	closed("throne already held", state)

	t.Run("a cardinal alone anoints", func(t *testing.T) {
		state := royalTestState(t)
		state.Bishops = state.Bishops[:1]
		state.Cardinals = []models.NobleID{"N1"}
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P3": {royalCandidacy("O1", "ABE")}})
		if reason := electionRejections(resolution.Events)["O1"]; reason != "" {
			t.Fatalf("candidacy rejected with %q", reason)
		}
	})
}

func TestRoyalCandidateEligibility(t *testing.T) {
	state := royalTestState(t)
	// OTO has no fief; a married baron stays eligible; a bastard, a bishop and
	// a cardinal are not.
	addNoble(state, "N5", "EDO", "P1", "AAA")
	holdFief(state, "N5")
	state.Marriages = append(state.Marriages, models.Marriage{NobleA: "N3", NobleB: "N9"})
	state.Nobles = append(state.Nobles, models.Noble{ID: "N9", Code: "ANN", Name: "ANN", Sex: models.SexFemale, OwnerID: "P2", LocationID: "CCC", Status: models.NobleStatusFree})
	for index := range state.Nobles {
		if state.Nobles[index].ID == "N5" {
			state.Nobles[index].Dignities = []models.Dignity{models.DignityBastard}
		}
	}
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {royalCandidacy("O1", "HUG"), royalCandidacy("O2", "OTO"), royalCandidacy("O3", "EDO")},
		"P2": {royalCandidacy("O1", "ANN"), royalCandidacy("O2", "LEO")},
		"P3": {royalCandidacy("O1", "ABE")},
	})
	if reason := withdrawnCandidacies(resolution.Events)["OTO"]; reason != "candidate_not_eligible" {
		t.Fatalf("OTO (no fief) withdrawn with %q", reason)
	}
	result := royalResult(t, resolution.Events)
	if len(result.Candidates) != 1 || result.Candidates[0].NobleCode != "ABE" {
		t.Fatalf("candidates = %#v, want only the married baron ABE", result.Candidates)
	}
}

func TestRoyalCrownGivesNoVoiceBeforeNextWinter(t *testing.T) {
	state := royalTestState(t)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
		"P1": {royalBallot("O1", "ABE")},
		"P2": {royalBallot("O1", "ABE")},
	})
	if len(ForecastWinterElections(resolution.State, testBalance(), "P1")) != 0 {
		t.Fatal("no election must be open once the throne is held")
	}
}

func TestRoyalHostageVoiceGoesToItsOwner(t *testing.T) {
	state := royalTestState(t)
	// ABE (P3) is held hostage by P1: his voice stays with P3, never with P1.
	setNobleStatus(state, "N3", models.NobleStatusHostage)
	addNoble(state, "N5", "EDO", "P1", "AAA")
	holdFief(state, "N5")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {royalCandidacy("O1", "EDO"), royalBallot("O2", "EDO")},
		"P2": {royalBallot("O1", "EDO")},
		"P3": {royalBallot("O1", "EDO")},
	})
	result := royalResult(t, resolution.Events)
	if result.Result != ElectionElected || result.Candidates[0].Votes != 4 {
		t.Fatalf("result = %#v, want EDO elected with the four voices (HUG, EDO, LEO and the hostage ABE)", result)
	}
}

func TestRoyalElectionAnointedByOneCardinal(t *testing.T) {
	state := royalTestState(t)
	state.Bishops = state.Bishops[:1]
	state.Cardinals = []models.NobleID{"N1"}
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {royalCandidacy("O1", "ABE"), royalBallot("O2", "ABE")},
		"P1": {royalBallot("O1", "ABE")},
		"P2": {royalBallot("O1", "ABE")},
	})
	if resolution.State.King == nil || *resolution.State.King != "N3" {
		t.Fatalf("king = %v, want N3 anointed by P1's cardinal alone", resolution.State.King)
	}
}

func TestBastardCardPlayedOnCandidateRemovesHimFromTheRace(t *testing.T) {
	state := royalTestState(t)
	giveDignityCard(state, "P3")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {
			royalCandidacy("O1", "ABE"),
			{ID: "O2", Type: models.WinterOrderTypeDignity, NobleCode: "ABE", CardCode: models.DignityBastardCardCode},
		},
		"P1": {royalBallot("O1", "ABE")},
		"P2": {royalBallot("O1", "ABE")},
	})
	if resolution.State.King != nil {
		t.Fatalf("king = %v, a bastard cannot be crowned", *resolution.State.King)
	}
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "candidate_not_eligible" && reasons["O1"] != "unknown_candidate" {
		t.Fatalf("rejections = %#v, want the candidacy refused", reasons)
	}
	if got := royalResult(t, resolution.Events).Result; got != ElectionNoCandidate {
		t.Fatalf("result = %q, want no_candidate", got)
	}
}

func TestNobleElectedBishopThisWinterCannotStandForTheThrone(t *testing.T) {
	state := royalTestState(t)
	// R2 is vacant: ABE is elected its bishop before the royal election, but
	// is not invested yet.
	state.Bishops = state.Bishops[:1]
	state.Cardinals = []models.NobleID{"N1"}
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {candidacy("O1", "ABE", "DDD"), ballot("O2", "ABE", "DDD"), royalCandidacy("O3", "ABE")},
	})
	if bishop, ok := resolution.State.BishopOf("R2"); !ok || bishop != "N3" {
		t.Fatalf("bishop of R2 = %q, %v, want N3 (rejections %#v)", bishop, ok, electionRejections(resolution.Events))
	}
	if reason := withdrawnCandidacies(resolution.Events)["ABE"]; reason != "candidate_not_eligible" {
		t.Fatalf("royal candidacy of the noble elected bishop withdrawn with %q", reason)
	}
}

func TestKingAndPopeAreNeverTheSameNoble(t *testing.T) {
	t.Run("the pope cannot stand for the throne", func(t *testing.T) {
		state := royalTestState(t)
		pope := models.NobleID("N1")
		state.Pope = &pope
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {royalCandidacy("O1", "HUG")},
		})
		if reason := withdrawnCandidacies(resolution.Events)["HUG"]; reason != "candidate_not_eligible" {
			t.Fatalf("pope candidacy for the throne withdrawn with %q", reason)
		}
	})
	t.Run("the king cannot stand for the conclave", func(t *testing.T) {
		state := conclaveTestState(t)
		king := models.NobleID("N1")
		state.King = &king
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {candidacy("O1", "HUG", "")},
		})
		if reason := withdrawnCandidacies(resolution.Events)["HUG"]; reason != "candidate_not_eligible" {
			t.Fatalf("king candidacy for the conclave withdrawn with %q", reason)
		}
	})
	t.Run("a noble elected pope this winter cannot be elected king", func(t *testing.T) {
		state := royalTestState(t)
		state.Cardinals = []models.NobleID{"N1", "N2"}
		resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {candidacy("O1", "HUG", ""), ballot("O2", "HUG", ""), royalCandidacy("O3", "HUG"), royalBallot("O4", "HUG")},
			"P2": {ballot("O1", "HUG", ""), royalBallot("O2", "HUG")},
			"P3": {royalBallot("O1", "HUG")},
		})
		if resolution.State.Pope == nil || *resolution.State.Pope != "N1" {
			t.Fatalf("pope = %v, want N1", resolution.State.Pope)
		}
		if resolution.State.King != nil {
			t.Fatalf("king = %v, the new pope cannot be crowned", *resolution.State.King)
		}
		if reason := withdrawnCandidacies(resolution.Events)["HUG"]; reason != "candidate_not_eligible" {
			t.Fatalf("withdrawn = %#v, want the royal candidacy refused", withdrawnCandidacies(resolution.Events))
		}
	})
}

func TestRoyalTitledLadyHoldsAVoice(t *testing.T) {
	state := royalTestState(t)
	addNoble(state, "N5", "MAH", "P1", "AAA")
	for index := range state.Nobles {
		if state.Nobles[index].ID == "N5" {
			state.Nobles[index].Sex = models.SexFemale
		}
	}
	holdFief(state, "N5")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P3": {royalCandidacy("O1", "ABE")},
		"P1": {royalBallot("O1", "ABE")},
	})
	// HUG (baron and bishop) and the baroness MAH each give P1 one voice.
	result := royalResult(t, resolution.Events)
	if len(result.Candidates) != 1 || result.Candidates[0].Votes != 2 {
		t.Fatalf("candidates = %#v, want 2 voices from P1 (a baron-bishop and a baroness)", result.Candidates)
	}
}
