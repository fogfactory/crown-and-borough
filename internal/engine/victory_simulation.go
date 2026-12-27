package engine

import (
	"fmt"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Projected victory statuses (specs/titres.md § Lisibilité et simulateur).
// Ongoing means no unit crossed its threshold in the projected state.
const (
	VictoryProjectionMajor   = "major"
	VictoryProjectionMinor   = "minor"
	VictoryProjectionFailure = "failure"
	VictoryProjectionOngoing = "ongoing"
)

// SimulationActionKind names a hypothetical change of the board.
type SimulationActionKind string

const (
	// SimulationKill: Noble dies, together with AlsoKill when it is set (the
	// deaths are settled together, as in one resolution). Their marriage ends,
	// their dignities are lost and the fiefs they hold or are exiled from follow
	// GameState.SettleFiefTitlesOfMissingNobles: a fief goes to the living heir
	// of a claim on its titulaire (a free noble of another house garrisoning
	// the capital usurps it instead, the heir being exiled), else is left vacant
	// with its owner, then returned to the crown when that owner has no noble
	// left. A usurped fief returns to its exile when only the usurper dies, and
	// becomes the usurper's own (or passes to the heir of a claim on the exile as
	// new exile) when only the exile dies; it is vacant when both die. Garrison
	// assumes that noble stands with an army on the capital of the claimed
	// fiefs, NoGarrison that nobody does, whatever the real positions.
	SimulationKill SimulationActionKind = "kill"
	// SimulationMarry: Noble and Other marry.
	SimulationMarry SimulationActionKind = "marry"
	// SimulationDivorce: the marriage of Noble and Other ends. The record is kept,
	// marked dissolved, as after a papal dissolution.
	SimulationDivorce SimulationActionKind = "divorce"
	// SimulationClaim: Noble, the heir, stakes a claim on Other, a married
	// noble of another house (specs/succession.md § Prétentions).
	SimulationClaim SimulationActionKind = "claim"
	// SimulationRank: the fief with capital Fief rises by one rank, as a
	// winter T R order would (specs/titres.md § Lisibilité et simulateur).
	// Neither the cost nor the once-per-winter limit is simulated, so a fief
	// can rise several ranks in a row.
	SimulationRank SimulationActionKind = "rank"
	// SimulationCrown: Noble is crowned, replacing any king in place; the vacant
	// fiefs of players without a noble return to the new crown player.
	SimulationCrown SimulationActionKind = "crown"
	// SimulationDethrone: the throne becomes vacant while the king stays
	// alive. This is a what-if with no counterpart in play: the tenure is for
	// life and a captured king keeps the crown (specs/politique.md § Mandat,
	// capture et mort), so the throne only empties through a kill.
	SimulationDethrone SimulationActionKind = "dethrone"
	// SimulationConquer: Noble, a free noble of another house, conquers the
	// fief with capital Fief. Noble is assumed to stand with an army on the
	// capital (nothing about armies or positions is simulated). The fief changes
	// hands as when an army with a noble captures its capital: Noble usurps a
	// held fief and its titulaire is exiled, a usurped fief loses its usurper
	// and keeps its exile, a vacant fief passes vacant, and a noble of the
	// exile's house restores the exile.
	SimulationConquer SimulationActionKind = "conquer"
	// SimulationRestore: the house of the exile of the fief with capital Fief
	// retakes the capital with an army: the exile is titulaire again and the
	// usurper loses everything.
	SimulationRestore SimulationActionKind = "restore"
	// SimulationRenounceTitle: Noble gives up the exiled or usurped title it
	// carries on the fief with capital Fief, as a winter T D order would.
	SimulationRenounceTitle SimulationActionKind = "renounce_title"
	// SimulationRenounceClaim: Noble, the heir, gives up their claim, as a
	// winter T C order would. The claim card is not simulated.
	SimulationRenounceClaim SimulationActionKind = "renounce_claim"
	// SimulationBastard: Noble receives the bastard dignity, as a bastard card
	// would (specs/succession.md § Bâtard). The card is not simulated; a claim
	// the noble held as heir lapses.
	SimulationBastard SimulationActionKind = "bastard"
	// SimulationPope: Noble, a bishop or a cardinal, is elected pope, replacing
	// any pope in place (who keeps their bishopric or cardinalate). The conclave
	// itself (votes, quorum) is not simulated. A noble in a dungeon is elected all
	// the same, with a SimulationWarningPopeInDungeon warning.
	SimulationPope SimulationActionKind = "pope"
	// SimulationFoundFief: Noble becomes titulaire of a new fief of rank Title
	// (a barony by default), on an imaginary capital. Nothing about the map, the
	// size or the cost is simulated.
	SimulationFoundFief SimulationActionKind = "found_fief"
	// SimulationRecruit: a new noble of the house Owner (of sex Sex, male by
	// default) joins the house, last in its line of succession. The card, the
	// noble limit and the placement are not simulated.
	SimulationRecruit SimulationActionKind = "recruit"
)

// SimulationAction is one hypothetical change, nobles given by code.
type SimulationAction struct {
	Kind  SimulationActionKind
	Noble models.NobleCode
	Other models.NobleCode
	// Fief is the capital territory of the fief of a rank, conquer, restore or
	// renounce_title action.
	Fief models.TerritoryID
	// AlsoKill is a second noble who dies with Noble in a kill action.
	AlsoKill models.NobleCode
	// Title is the rank of the fief of a found_fief action.
	Title models.FiefTitle
	// Owner and Sex describe the noble of a recruit action.
	Owner models.PlayerID
	Sex   models.Sex
	// Garrison is a noble assumed to garrison, with an army, the capital of the
	// fiefs a kill passes to the heir of a claim; NoGarrison assumes nobody does.
	// At most one of them is set; with neither, the real armies decide.
	Garrison   models.NobleCode
	NoGarrison bool
}

// VictoryReading is a player's title score, the threshold they are evaluated
// against and the resulting status in one state. Missing is the score still
// to gain to reach Victory.Required, zero once reached.
type VictoryReading struct {
	Score   ScoreBreakdown
	Victory PlayerVictory
	Status  string
	Missing int
	// AtWinter is set when the victory in Status only comes at the next winter,
	// the state not being in winter: victory is settled at winter only.
	AtWinter bool
}

// Simulation warning codes: an action went through although the game would not
// allow it as such.
const (
	// SimulationWarningPopeInDungeon: the noble elected pope sits in a dungeon, so
	// the conclave would not accept their candidacy.
	SimulationWarningPopeInDungeon = "pope_in_dungeon"
)

// SimulationWarning flags an action (Action, counted from 1) that is applied
// all the same.
type SimulationWarning struct {
	Action int
	Code   string
	Noble  models.NobleCode
}

// VictorySimulation compares every player's reading in the current state and
// in the state obtained by applying the actions in order. State is the
// hypothetical state, ready to be projected for a viewer.
type VictorySimulation struct {
	Current   map[models.PlayerID]VictoryReading
	Projected map[models.PlayerID]VictoryReading
	State     *models.GameState
	Warnings  []SimulationWarning
}

// SimulateVictory applies actions, in order, to a copy of state and reads every
// player's score and victory status before and after. state is not modified.
// An action that cannot happen (unknown noble, already married noble, claim on
// an unmarried noble...) is an error.
func SimulateVictory(state *models.GameState, balance assetgen.Balance, actions []SimulationAction) (VictorySimulation, error) {
	if state == nil {
		return VictorySimulation{}, fmt.Errorf("engine: no state to simulate")
	}
	hypothetical := cloneGameState(state)
	var warnings []SimulationWarning
	for index, action := range actions {
		if warning, warned := simulationWarningFor(hypothetical, action); warned {
			warning.Action = index + 1
			warnings = append(warnings, warning)
		}
		if err := applySimulationAction(hypothetical, action); err != nil {
			return VictorySimulation{}, fmt.Errorf("action %d: %w", index+1, err)
		}
	}
	return VictorySimulation{
		Current:   readVictories(state, balance),
		Projected: readVictories(hypothetical, balance),
		State:     hypothetical,
		Warnings:  warnings,
	}, nil
}

// simulationWarningFor reads, before the action is applied, whether it goes
// through although the game would refuse it.
func simulationWarningFor(state *models.GameState, action SimulationAction) (SimulationWarning, bool) {
	if action.Kind != SimulationPope {
		return SimulationWarning{}, false
	}
	noble, err := noblePointer(state, action.Noble)
	if err != nil || noble.Status != models.NobleStatusDungeon {
		return SimulationWarning{}, false
	}
	return SimulationWarning{Code: SimulationWarningPopeInDungeon, Noble: action.Noble}, true
}

func noblePointer(state *models.GameState, code models.NobleCode) (*models.Noble, error) {
	for index := range state.Nobles {
		if models.NobleCode(state.Nobles[index].Code) == code {
			return &state.Nobles[index], nil
		}
	}
	return nil, fmt.Errorf("unknown noble %q", code)
}

func applySimulationAction(state *models.GameState, action SimulationAction) error {
	switch action.Kind {
	case SimulationRank:
		return simulateRank(state, action)
	case SimulationRestore:
		return simulateRestore(state, action)
	case SimulationRecruit:
		return simulateRecruit(state, action)
	case SimulationDethrone:
		if state.King == nil {
			return fmt.Errorf("the throne is already vacant")
		}
		state.King = nil
		state.RefreshQueen()
		return nil
	}
	noble, err := noblePointer(state, action.Noble)
	if err != nil {
		return err
	}
	switch action.Kind {
	case SimulationKill:
		if err := simulateKill(state, *noble, action); err != nil {
			return err
		}
		state.RefreshQueen()
		state.ReturnOrphanFiefsToCrown()
		return nil
	case SimulationConquer:
		return simulateConquer(state, *noble, action)
	case SimulationRenounceTitle:
		return simulateRenounceTitle(state, *noble, action)
	case SimulationRenounceClaim:
		if _, claiming := state.RenounceClaim(noble.ID); !claiming {
			return fmt.Errorf("noble %q holds no claim", noble.Code)
		}
		return nil
	case SimulationCrown:
		if err := simulateCrown(state, *noble); err != nil {
			return err
		}
		state.RefreshQueen()
		state.ReturnOrphanFiefsToCrown()
		return nil
	case SimulationFoundFief:
		return simulateFoundFief(state, *noble, action)
	case SimulationBastard:
		return simulateBastard(state, noble)
	case SimulationPope:
		return simulatePope(state, *noble)
	case SimulationMarry, SimulationDivorce, SimulationClaim:
	default:
		return fmt.Errorf("unknown action %q", action.Kind)
	}
	other, err := noblePointer(state, action.Other)
	if err != nil {
		return err
	}
	if noble.ID == other.ID {
		return fmt.Errorf("noble %q cannot be paired with itself", action.Noble)
	}
	switch action.Kind {
	case SimulationMarry:
		for _, candidate := range []*models.Noble{noble, other} {
			if state.MarriageForbidden(*candidate) {
				return fmt.Errorf("noble %q may not marry", candidate.ID)
			}
		}
		for _, id := range []models.NobleID{noble.ID, other.ID} {
			if _, married := state.MarriageOf(id); married {
				return fmt.Errorf("noble %q is already married", id)
			}
		}
		state.Marriages = append(state.Marriages, models.Marriage{NobleA: noble.ID, NobleB: other.ID, Turn: state.Turn})
	case SimulationDivorce:
		// The marriage stays on record, marked as ended like a papal dissolution.
		divorced := false
		for index := range state.Marriages {
			marriage := &state.Marriages[index]
			if marriage.Active(state) && marriage.SpouseOf(noble.ID) == other.ID {
				marriage.Dissolved, marriage.DissolvedTurn = true, state.Turn
				divorced = true
			}
		}
		if !divorced {
			return fmt.Errorf("nobles %q and %q are not married", action.Noble, action.Other)
		}
	case SimulationClaim:
		return simulateClaim(state, *noble, *other)
	}
	state.RefreshQueen()
	return nil
}

// simulatedFief returns the fief whose capital the action names.
func simulatedFief(state *models.GameState, action SimulationAction) (*models.Fief, error) {
	fief := state.FiefByCapital(action.Fief)
	if fief == nil {
		return nil, fmt.Errorf("unknown fief %q", action.Fief)
	}
	return fief, nil
}

// simulateRank raises the fief by one rank. The holder must be able to carry
// the higher title in the succession line; the winter cost and the
// once-per-winter limit are not simulated.
func simulateRank(state *models.GameState, action SimulationAction) error {
	fief, err := simulatedFief(state, action)
	if err != nil {
		return err
	}
	title, ok := fief.Title.Next()
	if !ok {
		return fmt.Errorf("fief %q is already of the highest rank", action.Fief)
	}
	if fief.HolderNobleID == nil {
		return fmt.Errorf("fief %q has no holder", action.Fief)
	}
	if !state.CanReceiveTitle(*fief.HolderNobleID, title) {
		return fmt.Errorf("the holder of fief %q cannot receive the title of %s", action.Fief, title)
	}
	fief.Title = title
	return nil
}

// simulateConquer hands the fief to the noble's house as an army of theirs
// with that noble on the capital would (GameState.ConquerFief).
func simulateConquer(state *models.GameState, noble models.Noble, action SimulationAction) error {
	fief, err := simulatedFief(state, action)
	if err != nil {
		return err
	}
	if noble.Status != models.NobleStatusFree {
		return fmt.Errorf("noble %q is not free", noble.Code)
	}
	if _, conquered := state.ConquerFief(fief, noble.OwnerID, &noble); !conquered {
		return fmt.Errorf("fief %q already belongs to the house of %q", action.Fief, noble.Code)
	}
	return nil
}

// simulateRestore gives the fief back to its exile: the exile's house retakes
// the capital with an army.
func simulateRestore(state *models.GameState, action SimulationAction) error {
	fief, err := simulatedFief(state, action)
	if err != nil {
		return err
	}
	if fief.ExiledNobleID == nil {
		return fmt.Errorf("fief %q has no exile", action.Fief)
	}
	exile := state.LivingNoble(*fief.ExiledNobleID)
	if exile == nil {
		return fmt.Errorf("the exile of fief %q is no longer in play", action.Fief)
	}
	if _, restored := state.ConquerFief(fief, exile.OwnerID, nil); !restored {
		return fmt.Errorf("the exile of fief %q and its usurper belong to the same house", action.Fief)
	}
	return nil
}

// simulateRenounceTitle makes the noble give up its exiled or usurped title on
// the fief (GameState.RenounceContestedTitle).
func simulateRenounceTitle(state *models.GameState, noble models.Noble, action SimulationAction) error {
	fief, err := simulatedFief(state, action)
	if err != nil {
		return err
	}
	if kind, _ := state.RenounceContestedTitle(fief, noble.ID); kind == "" {
		return fmt.Errorf("noble %q carries no exiled or usurped title on fief %q", noble.Code, action.Fief)
	}
	return nil
}

// simulateKill validates the optional second death and garrison of a kill
// action, then settles the deaths together.
func simulateKill(state *models.GameState, dead models.Noble, action SimulationAction) error {
	deaths := []models.Noble{dead}
	if action.AlsoKill != "" {
		also, err := noblePointer(state, action.AlsoKill)
		if err != nil {
			return err
		}
		if also.ID == dead.ID {
			return fmt.Errorf("noble %q cannot die twice", action.AlsoKill)
		}
		deaths = append(deaths, *also)
	}
	var garrison *models.Noble
	switch {
	case action.Garrison != "" && action.NoGarrison:
		return fmt.Errorf("a garrison cannot be both assumed and excluded")
	case action.Garrison != "":
		noble, err := noblePointer(state, action.Garrison)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(deaths, func(n models.Noble) bool { return n.ID == noble.ID }) {
			return fmt.Errorf("garrison noble %q dies in the same action", action.Garrison)
		}
		if noble.Status != models.NobleStatusFree {
			return fmt.Errorf("garrison noble %q is not free", action.Garrison)
		}
		// A copy: the nobles slice shifts when the dead are removed.
		copied := *noble
		garrison = &copied
	}
	simulateDeaths(state, deaths, garrison, action.NoGarrison)
	return nil
}

// simulateCrown crowns the noble under the conditions of a king's election.
func simulateCrown(state *models.GameState, noble models.Noble) error {
	switch {
	case state.IsKing(noble.ID):
		return fmt.Errorf("noble %q is already king", noble.Code)
	case !noble.Sex.CanHoldReligiousOrRoyalTitle() || !noble.CanBeKing() || state.IsPope(noble.ID):
		return fmt.Errorf("noble %q cannot be king", noble.Code)
	}
	if _, excommunicated := state.ExcommunicationOf(noble.ID); excommunicated {
		return fmt.Errorf("noble %q is excommunicated", noble.Code)
	}
	id := noble.ID
	state.King = &id
	return nil
}

// simulateRecruit adds a hypothetical noble to the house, placed nowhere. Its
// code and name are generated ("S1", "Recruit S1"...): it is only known inside the simulation.
func simulateRecruit(state *models.GameState, action SimulationAction) error {
	if !slices.ContainsFunc(state.Players, func(p models.Player) bool { return p.ID == action.Owner }) {
		return fmt.Errorf("unknown house %q", action.Owner)
	}
	sex := action.Sex
	if sex == "" {
		sex = models.SexMale
	}
	if !sex.IsValid() {
		return fmt.Errorf("unknown sex %q", sex)
	}
	code := ""
	for sequence := 1; ; sequence++ {
		code = fmt.Sprintf("S%d", sequence)
		_, err := noblePointer(state, models.NobleCode(code))
		// A recruit that died keeps its code in the record: do not reuse it.
		if err != nil && !slices.ContainsFunc(state.RemovedNobles, func(r models.RemovedNoble) bool { return r.Code == code }) {
			break
		}
	}
	state.Nobles = append(state.Nobles, models.Noble{
		ID:         nextNobleID(state.Nobles, state.RemovedNobles),
		Code:       code,
		Name:       "Recruit " + code,
		Sex:        sex,
		OwnerID:    action.Owner,
		Status:     models.NobleStatusFree,
		PlacedTurn: state.Turn,
	})
	return nil
}

// simulateFoundFief makes the noble titulaire of a new fief of the given title
// (a barony without one). The map is not consulted: the fief has an imaginary
// capital ("X1", "X2"...) and no territory of its own, and neither the size,
// the castle, the cost nor the once-per-winter limit are simulated. Only the
// succession line limits who can hold the title.
func simulateFoundFief(state *models.GameState, noble models.Noble, action SimulationAction) error {
	title := action.Title
	if title == "" {
		title = models.FiefTitleBarony
	}
	if !title.IsValid() {
		return fmt.Errorf("unknown fief title %q", title)
	}
	if !state.CanReceiveTitle(noble.ID, title) {
		return fmt.Errorf("noble %q cannot receive the title of %s", noble.Code, title)
	}
	capital := models.TerritoryID("")
	for sequence := 1; capital == ""; sequence++ {
		candidate := models.TerritoryID(fmt.Sprintf("X%d", sequence))
		if state.FiefByCapital(candidate) == nil {
			capital = candidate
		}
	}
	holder := noble.ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID:                 nextFiefID(state.Fiefs),
		Title:              title,
		CapitalTerritoryID: capital,
		Territories:        []models.TerritoryID{capital},
		OwnerID:            noble.OwnerID,
		HolderNobleID:      &holder,
	})
	return nil
}

// simulateBastard gives the noble the bastard dignity, under the rules of a
// dignity card; the noble keeps its titles and loses its claim as heir.
func simulateBastard(state *models.GameState, noble *models.Noble) error {
	_, married := state.MarriageOf(noble.ID)
	if reason := models.DignityBastard.CanReceive(*noble, married); reason != "" {
		return fmt.Errorf("noble %q cannot become a bastard: %s", noble.Code, reason)
	}
	noble.Dignities = append(noble.Dignities, models.DignityBastard)
	state.ExpireClaims(func(claim models.Claim) (models.ClaimOutcome, bool) {
		return models.ClaimLapsed, claim.Heir == noble.ID
	})
	return nil
}

// simulatePope elects the noble pope under the eligibility of a conclave
// candidate: a bishop or a cardinal who can hold a religious title, is not
// excommunicated and is not the king. A pope in place steps down; the
// excommunications they pronounced end with their papacy.
func simulatePope(state *models.GameState, noble models.Noble) error {
	switch {
	case state.IsPope(noble.ID):
		return fmt.Errorf("noble %q is already pope", noble.Code)
	case !noble.Sex.CanHoldReligiousOrRoyalTitle():
		return fmt.Errorf("noble %q cannot be pope", noble.Code)
	case !state.IsBishop(noble.ID) && !state.IsCardinal(noble.ID):
		return fmt.Errorf("noble %q is neither bishop nor cardinal", noble.Code)
	case state.IsKing(noble.ID):
		return fmt.Errorf("noble %q is king and cannot be pope", noble.Code)
	}
	if _, excommunicated := state.ExcommunicationOf(noble.ID); excommunicated {
		return fmt.Errorf("noble %q is excommunicated", noble.Code)
	}
	if state.Pope != nil {
		state.Excommunications = slices.DeleteFunc(state.Excommunications, func(e models.Excommunication) bool {
			return e.Reason == models.ExcommunicationPapal
		})
	}
	id := noble.ID
	state.Pope = &id
	return nil
}

// simulateClaim stakes heir's claim on target, under the rules of a C order
// except for the card and the placement turn.
func simulateClaim(state *models.GameState, heir, target models.Noble) error {
	if heir.OwnerID == target.OwnerID {
		return fmt.Errorf("claim on a noble of the same house")
	}
	if heir.VoidsClaims() {
		return fmt.Errorf("noble %q cannot claim", heir.Code)
	}
	if _, claiming := state.ClaimOf(heir.ID); claiming {
		return fmt.Errorf("noble %q already holds a claim", heir.Code)
	}
	marriage, married := state.MarriageOf(target.ID)
	if !married {
		return fmt.Errorf("noble %q is not married", target.Code)
	}
	spouseID := marriage.SpouseOf(target.ID)
	var spouse models.Noble
	for _, candidate := range state.Nobles {
		if candidate.ID == spouseID {
			spouse = candidate
		}
	}
	if spouse.OwnerID != heir.OwnerID {
		return fmt.Errorf("noble %q is not married into the house of %q", target.Code, heir.Code)
	}
	wife := target
	if spouse.Sex == models.SexFemale {
		wife = spouse
	}
	state.Claims = append(state.Claims, models.Claim{
		Heir: heir.ID, Target: target.ID, Spouse: spouseID, Turn: state.Turn,
		WifeSide: wife.OwnerID == heir.OwnerID,
	})
	return nil
}

// simulateDeaths removes the nobles from play, settled together: the fiefs
// they hold or are exiled from follow SettleFiefTitlesOfMissingNobles (a fief
// goes to the living heir of the first claim on its titulaire, or to a free
// noble of an army on the capital, who usurps it, the heir being exiled;
// otherwise it stays vacant with its owner; a usurped fief follows its usurper
// and exile); the crown of a king goes to the heir of a claim on the royal
// couple; claims bearing on them are settled. garrison, when set, stands for
// the army of the capital of every claimed fief; noGarrison removes the real
// one.
func simulateDeaths(state *models.GameState, deaths []models.Noble, garrison *models.Noble, noGarrison bool) {
	dead := make(map[models.NobleID]bool, len(deaths))
	for _, noble := range deaths {
		dead[noble.ID] = true
	}
	state.Nobles = slices.DeleteFunc(state.Nobles, func(n models.Noble) bool { return dead[n.ID] })
	usurperOf := func(capital models.TerritoryID, heir models.Noble) *models.Noble {
		switch {
		case noGarrison:
			return nil
		case garrison != nil:
			if garrison.OwnerID == heir.OwnerID {
				return nil
			}
			return garrison
		}
		return state.ClaimUsurperAt(capital, heir.OwnerID)
	}
	served := make(map[models.NobleID]bool)
	livingHeirOf := func(_ *models.Fief, missing models.NobleID) *models.Noble {
		for _, claim := range state.ClaimsOn(missing) {
			if heir := state.LivingNoble(claim.Heir); heir != nil {
				return heir
			}
		}
		return nil
	}
	for _, settlement := range state.SettleFiefTitlesOfMissingNobles(livingHeirOf) {
		fief := settlement.Fief
		switch settlement.Outcome {
		case models.FiefTitleClaimed:
			if heir := state.LivingNoble(settlement.Heir); heir != nil {
				if usurper := usurperOf(fief.CapitalTerritoryID, *heir); usurper != nil {
					// A garrison noble on the capital usurps; the heir is exiled.
					fief.Usurp(*usurper, heir.ID)
				} else {
					fief.GiveTo(*heir)
				}
			}
			served[settlement.Heir] = true
		case models.FiefTitleReexiled:
			served[settlement.Heir] = true
		}
	}
	if crowned, passed := state.PassCrownOfMissingKing(); passed {
		served[crowned] = true
	}
	state.ExpireClaims(func(claim models.Claim) (models.ClaimOutcome, bool) {
		switch {
		case dead[claim.Heir]:
			return models.ClaimLapsed, true
		case served[claim.Heir]:
			return models.ClaimHonoured, true
		case dead[claim.Target]:
			return models.ClaimLapsed, true
		}
		return "", false
	})
	for _, noble := range deaths {
		state.RemovedNobles = append(state.RemovedNobles, models.RemovedNoble{
			ID: noble.ID, Code: noble.Code, Name: noble.Name, Sex: noble.Sex, OwnerID: noble.OwnerID,
			Cause: models.DeathCauseNatural, Turn: state.Turn,
		})
	}
	state.DropReligiousTitlesOfMissingNobles()
}

func readVictories(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]VictoryReading {
	scores := ComputeScores(state, balance)
	goals := ComputeVictoryStatus(state, balance).Players
	var outcome VictoryOutcome
	// Victory is settled in winter: out of winter, read the state as if the
	// winter came and flag the verdict.
	atWinter := state.Season != models.SeasonWinter
	winterState := state
	if atWinter {
		copied := *state
		copied.Season = models.SeasonWinter
		winterState = &copied
	}
	reached := thresholdReached(winterState, balance)
	if reached {
		outcome = ResolveVictory(winterState, balance)
	}
	readings := make(map[models.PlayerID]VictoryReading, len(state.Players))
	for _, player := range state.Players {
		reading := VictoryReading{
			Score:   scores[player.ID],
			Victory: goals[player.ID],
			Status:  VictoryProjectionOngoing,
		}
		reading.Missing = max(reading.Victory.Required-reading.Score.Total, 0)
		switch {
		case !reached:
		case slices.Contains(outcome.Major, player.ID):
			reading.Status = VictoryProjectionMajor
		case outcome.Minor != nil && *outcome.Minor == player.ID:
			reading.Status = VictoryProjectionMinor
		default:
			reading.Status = VictoryProjectionFailure
		}
		reading.AtWinter = atWinter && reading.Status != VictoryProjectionOngoing
		readings[player.ID] = reading
	}
	return readings
}
