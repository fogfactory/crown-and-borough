package models

import (
	"fmt"
	"slices"
	"strconv"
)

// ChainSnapshot is the copy of a chain retained in a player's private
// knowledge. It deliberately survives replacement of the active chain so a
// third party can keep its last consistent information until an observable
// contradiction occurs.
type ChainSnapshot struct {
	ID           ChainID `json:"id"`
	NobleID      NobleID `json:"noble"`
	ArmyID       ArmyID  `json:"army"`
	Orders       []Order `json:"orders"`
	CurrentIndex int     `json:"currentIndex"`
	CapturedTurn int     `json:"capturedTurn"`
}

// PrivacyMeta contains server-side knowledge used to produce private views.
// It is part of the game state so a future persistence layer can restore the
// same projections without relying on frontend state.
type PrivacyMeta struct {
	ChainKnowledge      map[PlayerID]map[ChainID]ChainSnapshot `json:"chainKnowledge"`
	CombatParticipation map[PlayerID]map[string]bool           `json:"combatParticipation"`
}

// GameState is the whole game: the immutable world layout plus the evolving
// dynamic state. ID identifies the game, Seed drives map generation (P1.2).
// Turn is the absolute tick (+1 every season, winter included), YearCount is
// the configured duration, and Year is derived from the calendar turn: (CalendarTurn-1)/4 + 1
// (GDD §2). TerritoryStates holds exactly one entry per territory (enforced by
// Validate), so the engine never looks up a missing state.
type GameState struct {
	ID                  string                         `json:"id"`
	Seed                string                         `json:"seed"`
	Turn                int                            `json:"turn"`
	Season              Season                         `json:"season"`
	YearCount           int                            `json:"yearCount"`
	Players             []Player                       `json:"players"`
	Territories         []Territory                    `json:"territories"`
	Nobles              []Noble                        `json:"nobles"`
	RemovedNobles       []RemovedNoble                 `json:"removedNobles"`
	Armies              []Army                         `json:"armies"`
	Chains              []Chain                        `json:"chains"`
	Privacy             *PrivacyMeta                   `json:"privacy,omitempty"`
	NextChainID         int                            `json:"nextChainId"`
	NextArmyID          int                            `json:"nextArmyId"`
	Infrastructures     []Infrastructure               `json:"infrastructures"`
	TerritoryStates     map[TerritoryID]TerritoryState `json:"territoryStates"`
	Regions             []Region                       `json:"regions"`
	SpecialDeck         *SpecialDeck                   `json:"specialDeck,omitempty"`
	NobleDeck           *NobleDeck                     `json:"nobleDeck,omitempty"`
	Auguries            map[int]YearAugury             `json:"auguries"`
	ActiveRegionEffects []ActiveRegionEffect           `json:"activeRegionEffects"`
	Fiefs               []Fief                         `json:"fiefs,omitempty"`
	TaxedFiefs          []TaxedFief                    `json:"taxedFiefs,omitempty"`
	TithedRegions       []TithedRegion                 `json:"tithedRegions,omitempty"`
	TrialRevoltWindows  []TrialRevoltWindow            `json:"trialRevoltWindows,omitempty"`
	Marriages           []Marriage                     `json:"marriages,omitempty"`
	Claims              []Claim                        `json:"claims,omitempty"`
	// Inquiries is the ledger of the inquiries conducted so far, one record per
	// player and target noble (see InquiryRecord).
	Inquiries     []InquiryRecord `json:"inquiries,omitempty"`
	ExpiredClaims []ExpiredClaim  `json:"expiredClaims,omitempty"`
	// Bishops, Cardinals, Pope and Excommunications hold the religious titles
	// (specs/religieux.md). Bishoprics are the Regions.
	Bishops          []Bishop          `json:"bishops,omitempty"`
	Cardinals        []NobleID         `json:"cardinals,omitempty"`
	Pope             *NobleID          `json:"pope,omitempty"`
	Excommunications []Excommunication `json:"excommunications,omitempty"`
	// King is the noble who holds the crown, nil while the throne is vacant
	// (specs/politique.md § Roi).
	King *NobleID `json:"king,omitempty"`
	// Queen is the noble who holds the queen's title: the spouse of the king,
	// or the widow of a dead king while no married king is in place (dowager
	// queen), see RefreshQueen (specs/politique.md § Reine et régente).
	Queen *NobleID `json:"queen,omitempty"`
	// ElectionCall is the registry of the elections the candidacy turn opened,
	// frozen when that turn begins and kept until the end of the winter that
	// follows. Candidacies are the candidacies declared during the candidacy
	// turn. CandidacyTurns counts the candidacy turns begun so far: they are
	// real turns (Turn advances) that the calendar does not count (see
	// CalendarTurn).
	ElectionCall   *ElectionCall `json:"electionCall,omitempty"`
	Candidacies    []Candidacy   `json:"candidacies,omitempty"`
	CandidacyTurns int           `json:"candidacyTurns,omitempty"`
}

// ElectionCall is the frozen registry of the elections called by a candidacy
// turn. Turn is the turn of the call (the candidacy turn itself).
type ElectionCall struct {
	Turn      int              `json:"turn"`
	Elections []CalledElection `json:"elections"`
}

// CalledElection names one election of the call: the kind, and for a bishop
// election its region.
type CalledElection struct {
	Kind   ElectionKind `json:"kind"`
	Region RegionID     `json:"region,omitempty"`
}

// Candidacy is a candidacy declared during the candidacy turn. It is public and
// binding: it can be neither withdrawn nor replaced.
type Candidacy struct {
	Kind     ElectionKind `json:"kind"`
	Region   RegionID     `json:"region,omitempty"`
	NobleID  NobleID      `json:"noble"`
	PlayerID PlayerID     `json:"player"`
}

// TurnPhase tells what kind of turn the game is at: a regular season turn, the
// candidacy turn inserted before a winter in which an election is open, or the
// winter itself.
type TurnPhase string

const (
	TurnPhaseRegular   TurnPhase = "regular"
	TurnPhaseCandidacy TurnPhase = "candidacy"
	TurnPhaseWinter    TurnPhase = "winter"
)

// CalendarPosition is where the game stands in the calendar. Turn is the
// absolute turn counter, CalendarTurn the turn of the calendar (without the
// candidacy turns, which the game does not count). The candidacy turn reads as
// the winter it precedes: its Season is winter and its Phase is candidacy.
type CalendarPosition struct {
	Turn         int       `json:"turn" firestore:"turn"`
	CalendarTurn int       `json:"calendarTurn" firestore:"calendarTurn"`
	Year         int       `json:"year" firestore:"year"`
	Season       Season    `json:"season" firestore:"season"`
	Phase        TurnPhase `json:"phase" firestore:"phase"`
}

// Phase is the kind of turn of the state: the candidacy turn is the call to
// candidacies (ElectionCall set at this turn), winter is the real winter, and
// every other turn is regular.
func (g *GameState) Phase() TurnPhase {
	switch {
	case g.ElectionCall != nil && g.ElectionCall.Turn == g.Turn:
		return TurnPhaseCandidacy
	case g.Season == SeasonWinter:
		return TurnPhaseWinter
	default:
		return TurnPhaseRegular
	}
}

// Calendar returns the calendar position of the state.
func (g *GameState) Calendar() CalendarPosition {
	phase := g.Phase()
	return CalendarPosition{Turn: g.Turn, CalendarTurn: g.calendarTurnIn(phase), Year: g.Year(), Season: g.Season, Phase: phase}
}

// FollowedByWinter reports whether the next turn is the first of a winter, that
// is whether the state is a regular turn of the autumn. The candidacy turn and
// the winter itself never are.
func (g *GameState) FollowedByWinter() bool {
	return g.Phase() == TurnPhaseRegular && SeasonForTurn(g.CalendarTurn()+1) == SeasonWinter
}

// CalendarTurn is the turn of the calendar: Turn without the candidacy turns,
// which the game does not count. The candidacy turn itself reads as the winter
// it precedes.
func (g *GameState) CalendarTurn() int {
	return g.calendarTurnIn(g.Phase())
}

// calendarTurnIn is CalendarTurn for a phase already known.
func (g *GameState) calendarTurnIn(phase TurnPhase) int {
	turn := g.Turn - g.CandidacyTurns
	if phase == TurnPhaseCandidacy {
		turn++
	}
	return turn
}

// NewGameState returns a fresh empty state at turn 1, spring of year 1, with
// the default duration and non-nil collections so serialization yields [] and
// {} rather than null.
func NewGameState() *GameState {
	return &GameState{
		Turn:          1,
		Season:        SeasonForTurn(1),
		YearCount:     DefaultGameYears,
		Players:       []Player{},
		Territories:   []Territory{},
		Nobles:        []Noble{},
		RemovedNobles: []RemovedNoble{},
		Armies:        []Army{},
		Chains:        []Chain{},
		Privacy: &PrivacyMeta{
			ChainKnowledge:      map[PlayerID]map[ChainID]ChainSnapshot{},
			CombatParticipation: map[PlayerID]map[string]bool{},
		},
		NextChainID:         1,
		NextArmyID:          1,
		Infrastructures:     []Infrastructure{},
		TerritoryStates:     map[TerritoryID]TerritoryState{},
		Regions:             []Region{},
		Auguries:            map[int]YearAugury{},
		ActiveRegionEffects: []ActiveRegionEffect{},
		// Fiefs and TaxedFiefs are left nil: unlike the collections above,
		// they are tagged omitempty (no fief exists in most games, and no
		// seigneurial tax has been played) so a round-tripped state must stay
		// nil rather than an empty non-nil slice.
	}
}

// Year returns the game year for the current turn: turn 1..4 are year 1,
// turn 5..8 are year 2, and so on (GDD §2).
func (g *GameState) Year() int {
	return (g.CalendarTurn()-1)/4 + 1
}

// Validate checks every invariant of the state and returns the first problem
// found, fail-fast, with errors prefixed "models: ". It is the single entry
// point for semantic validity: structural construction mistakes (asymmetric
// adjacencies, dangling references, double-indexing drift between an entity
// and its TerritoryState entry) surface here rather than in per-type JSON
// unmarshalling.
func (g *GameState) Validate() error {
	if g == nil {
		return fmt.Errorf("models: gamestate: nil state")
	}

	// 1. Turn and season.
	if g.Turn < 1 {
		return fmt.Errorf("models: turn: must be >= 1, got %d", g.Turn)
	}
	if g.CandidacyTurns < 0 || g.CandidacyTurns >= g.Turn {
		return fmt.Errorf("models: candidacy turns: must be between 0 and %d, got %d", g.Turn-1, g.CandidacyTurns)
	}
	if g.YearCount < 0 || g.YearCount > MaximumGameYears {
		return fmt.Errorf("models: year count: must be 0 or between %d and %d, got %d", MinimumGameYears, MaximumGameYears, g.YearCount)
	}
	if !g.Season.IsValid() {
		return fmt.Errorf("models: season: invalid season %q", g.Season)
	}
	if g.NextChainID < 1 {
		return fmt.Errorf("models: next chain id: must be >= 1, got %d", g.NextChainID)
	}
	if g.NextArmyID < 1 {
		return fmt.Errorf("models: next army id: must be >= 1, got %d", g.NextArmyID)
	}
	if want := SeasonForTurn(g.CalendarTurn()); g.Season != want {
		return fmt.Errorf("models: season: %q does not match turn %d (want %q)", g.Season, g.Turn, want)
	}

	if err := g.validateElectionCall(); err != nil {
		return err
	}

	// 2. Players: unique ids.
	players := make(map[PlayerID]bool, len(g.Players))
	for _, p := range g.Players {
		if p.ID == "" {
			return fmt.Errorf("models: player: empty id")
		}
		if players[p.ID] {
			return fmt.Errorf("models: player %q: duplicate id", p.ID)
		}
		players[p.ID] = true
	}

	// 3. Territories: unique trigram ids and valid terrain.
	terrs := make(map[TerritoryID]*Territory, len(g.Territories))
	for i := range g.Territories {
		t := &g.Territories[i]
		if t.ID == "" {
			return fmt.Errorf("models: territory: empty id")
		}
		if _, dup := terrs[t.ID]; dup {
			return fmt.Errorf("models: territory %q: duplicate id", t.ID)
		}
		if !isCode(string(t.ID), 3) {
			return fmt.Errorf("models: territory %q: invalid id (want exactly 3 uppercase letters)", t.ID)
		}
		if !t.Terrain.IsValid() {
			return fmt.Errorf("models: territory %q: invalid terrain %q", t.ID, t.Terrain)
		}
		terrs[t.ID] = t
	}

	// 4. Borders: existing targets, no self-border, a known kind, strict
	// symmetry (A -> B implies B -> A with the same kind).
	for i := range g.Territories {
		t := &g.Territories[i]
		for _, border := range t.Borders {
			if border.ID == t.ID {
				return fmt.Errorf("models: territory %q: border with itself", t.ID)
			}
			if !border.Kind.IsValid() {
				return fmt.Errorf("models: territory %q: border %q has unknown kind %q", t.ID, border.ID, border.Kind)
			}
			other := terrs[border.ID]
			if other == nil {
				return fmt.Errorf("models: territory %q: border %q does not exist", t.ID, border.ID)
			}
			if !slices.Contains(other.Borders, Border{ID: t.ID, Kind: border.Kind}) {
				return fmt.Errorf("models: territory %q: asymmetric border: %q does not list it back as %q", t.ID, border.ID, border.Kind)
			}
		}
	}

	// 5. Armies: unique ids, existing owner and territory, positive size, and
	// a TerritoryState entry for the army's territory. The reverse index check
	// is completed after territory states have validated their pointers.
	armies := make(map[ArmyID]*Army, len(g.Armies))
	for i := range g.Armies {
		army := &g.Armies[i]
		if army.ID == "" {
			return fmt.Errorf("models: army: empty id")
		}
		if _, dup := armies[army.ID]; dup {
			return fmt.Errorf("models: army %q: duplicate id", army.ID)
		}
		if army.OwnerID != NeutralPlayerID && !players[army.OwnerID] {
			return fmt.Errorf("models: army %q: unknown owner %q", army.ID, army.OwnerID)
		}
		if army.OwnerID == NeutralPlayerID && army.ChainID != nil {
			return fmt.Errorf("models: army %q: neutral army cannot have a chain", army.ID)
		}
		if terrs[army.TerritoryID] == nil {
			return fmt.Errorf("models: army %q: unknown territory %q", army.ID, army.TerritoryID)
		}
		if army.Size < 1 {
			return fmt.Errorf("models: army %q: size must be >= 1, got %d", army.ID, army.Size)
		}
		if _, ok := g.TerritoryStates[army.TerritoryID]; !ok {
			return fmt.Errorf("models: army %q: missing TerritoryState for territory %q", army.ID, army.TerritoryID)
		}
		armies[army.ID] = army
	}
	for armyID := range armies {
		if sequence, isAllocatedID := armySequence(armyID); isAllocatedID && sequence >= g.NextArmyID {
			return fmt.Errorf("models: next army id %d must be greater than stored army %q", g.NextArmyID, armyID)
		}
	}

	// 6. Nobles: unique ids, trigram code unique within the game, existing
	// owner and location, a persistent valid status, and an emission record
	// that cannot be in the future.
	nobles := make(map[NobleID]bool, len(g.Nobles))
	nobleOwners := make(map[NobleID]PlayerID, len(g.Nobles))
	nobleCodes := make(map[string]NobleID, len(g.Nobles))
	for i := range g.Nobles {
		n := &g.Nobles[i]
		if n.ID == "" {
			return fmt.Errorf("models: noble: empty id")
		}
		if nobles[n.ID] {
			return fmt.Errorf("models: noble %q: duplicate id", n.ID)
		}
		if !isCode(n.Code, 3) {
			return fmt.Errorf("models: noble %q: invalid code %q (want exactly 3 uppercase letters)", n.ID, n.Code)
		}
		if prev, dup := nobleCodes[n.Code]; dup {
			return fmt.Errorf("models: noble %q: duplicate code %q (already used by %q)", n.ID, n.Code, prev)
		}
		nobleCodes[n.Code] = n.ID
		if n.SecretCode != "" {
			if prev, dup := nobleCodes[n.SecretCode]; dup {
				return fmt.Errorf("models: noble %q: duplicate secret code %q (already used by %q)", n.ID, n.SecretCode, prev)
			}
			nobleCodes[n.SecretCode] = n.ID
		}
		if !n.Sex.IsValid() {
			return fmt.Errorf("models: noble %q: invalid sex %q", n.ID, n.Sex)
		}
		if !players[n.OwnerID] {
			return fmt.Errorf("models: noble %q: unknown owner %q", n.ID, n.OwnerID)
		}
		if terrs[n.LocationID] == nil {
			return fmt.Errorf("models: noble %q: unknown territory %q", n.ID, n.LocationID)
		}
		if !n.Status.IsValid() {
			return fmt.Errorf("models: noble %q: invalid status %q", n.ID, n.Status)
		}
		if n.LastEmissionTurn < 0 || n.LastEmissionTurn > g.Turn {
			return fmt.Errorf("models: noble %q: last emission turn %d must be between 0 and %d", n.ID, n.LastEmissionTurn, g.Turn)
		}
		if err := validateNobleDignities(*n); err != nil {
			return err
		}
		nobles[n.ID] = true
		nobleOwners[n.ID] = n.OwnerID
	}

	// 6b. Removed nobles: the lineage of nobles who permanently left play.
	// Their id and code stay reserved forever (engine.nextNobleID, and the
	// noble deck never offers a code again once its card is played), so both
	// must still be checked for
	// collision here against the live nobles above and each other.
	removedNobles := make(map[NobleID]bool, len(g.RemovedNobles))
	for i := range g.RemovedNobles {
		r := &g.RemovedNobles[i]
		if r.ID == "" || removedNobles[r.ID] {
			return fmt.Errorf("models: removed noble %q: duplicate or empty id", r.ID)
		}
		if nobles[r.ID] {
			return fmt.Errorf("models: removed noble %q: still exists", r.ID)
		}
		if !isCode(r.Code, 3) {
			return fmt.Errorf("models: removed noble %q: invalid code %q (want exactly 3 uppercase letters)", r.ID, r.Code)
		}
		if prev, dup := nobleCodes[r.Code]; dup {
			return fmt.Errorf("models: removed noble %q: duplicate code %q (already used by %q)", r.ID, r.Code, prev)
		}
		nobleCodes[r.Code] = r.ID
		if !r.Sex.IsValid() {
			return fmt.Errorf("models: removed noble %q: invalid sex %q", r.ID, r.Sex)
		}
		if !players[r.OwnerID] {
			return fmt.Errorf("models: removed noble %q: unknown owner %q", r.ID, r.OwnerID)
		}
		if !r.Cause.IsValid() {
			return fmt.Errorf("models: removed noble %q: invalid death cause %q", r.ID, r.Cause)
		}
		if r.Commissioner != "" && r.Cause != DeathCauseAssassination {
			return fmt.Errorf("models: removed noble %q: commissioner %q on a death by %q", r.ID, r.Commissioner, r.Cause)
		}
		if r.InquiryCost < 0 {
			return fmt.Errorf("models: removed noble %q: negative inquiry cost %d", r.ID, r.InquiryCost)
		}
		if r.Author != "" && (r.Commissioner == "" || !players[r.Author]) {
			return fmt.Errorf("models: removed noble %q: invalid assassination author %q", r.ID, r.Author)
		}
		if r.Turn < 0 || r.Turn > g.Turn {
			return fmt.Errorf("models: removed noble %q: turn %d must be between 0 and %d", r.ID, r.Turn, g.Turn)
		}
		removedNobles[r.ID] = true
	}

	for _, r := range g.RemovedNobles {
		if r.Commissioner != "" && !nobles[r.Commissioner] && !removedNobles[r.Commissioner] {
			return fmt.Errorf("models: removed noble %q: unknown commissioner %q", r.ID, r.Commissioner)
		}
	}
	for _, record := range g.Inquiries {
		if !players[record.Player] || (!nobles[record.Noble] && !removedNobles[record.Noble]) {
			return fmt.Errorf("models: inquiry record (%q, %q): unknown player or noble", record.Player, record.Noble)
		}
	}

	// 6c. Marriages: concluded between a living or removed noble of each of two
	// distinct players, of different sex, and at most one marriage per noble.
	if err := g.validateMarriages(nobles, removedNobles); err != nil {
		return err
	}

	// 6d. Claims: each heir claims at most one living noble of another player.
	if err := g.validateClaims(nobles, removedNobles); err != nil {
		return err
	}

	// 7. Chains: unique ids, valid references and complete stored orders. The
	// parser may produce an unassigned chain, but every chain in GameState has
	// already passed reception and must be fully linked to its army.
	chains := make(map[ChainID]*Chain, len(g.Chains))
	pendingArmies := make(map[ArmyID]ChainID, len(g.Chains))
	for i := range g.Chains {
		chain := &g.Chains[i]
		if chain.ID == "" {
			return fmt.Errorf("models: chain: empty id")
		}
		if _, duplicate := chains[chain.ID]; duplicate {
			return fmt.Errorf("models: chain %q: duplicate id", chain.ID)
		}
		if !nobles[chain.NobleID] && !removedNobles[chain.NobleID] {
			return fmt.Errorf("models: chain %q: unknown noble %q", chain.ID, chain.NobleID)
		}
		if armies[chain.ArmyID] == nil {
			return fmt.Errorf("models: chain %q: unknown army %q", chain.ID, chain.ArmyID)
		}
		if armies[chain.ArmyID].OwnerID == NeutralPlayerID {
			return fmt.Errorf("models: chain %q: neutral army cannot have a chain", chain.ID)
		}
		if nobleOwners[chain.NobleID] != "" && nobleOwners[chain.NobleID] != armies[chain.ArmyID].OwnerID {
			return fmt.Errorf("models: chain %q: noble %q does not own army %q", chain.ID, chain.NobleID, chain.ArmyID)
		}
		if len(chain.Orders) == 0 {
			return fmt.Errorf("models: chain %q: no orders", chain.ID)
		}
		if chain.CurrentIndex < 0 || chain.CurrentIndex >= len(chain.Orders) {
			return fmt.Errorf("models: chain %q: current index %d is outside its %d orders", chain.ID, chain.CurrentIndex, len(chain.Orders))
		}

		orderIDs := make(map[OrderID]bool, len(chain.Orders))
		for _, order := range chain.Orders {
			if order.ID == "" {
				return fmt.Errorf("models: chain %q: order with empty id", chain.ID)
			}
			if orderIDs[order.ID] {
				return fmt.Errorf("models: chain %q: duplicate order id %q", chain.ID, order.ID)
			}
			orderIDs[order.ID] = true
			if !order.Type.IsValid() {
				return fmt.Errorf("models: chain %q: order %q has invalid type %q", chain.ID, order.ID, order.Type)
			}
			if order.ArmyID != chain.ArmyID {
				return fmt.Errorf("models: chain %q: order %q references army %q instead of %q", chain.ID, order.ID, order.ArmyID, chain.ArmyID)
			}
			if !order.Liaison.IsValid() {
				return fmt.Errorf("models: chain %q: order %q has invalid liaison %q", chain.ID, order.ID, order.Liaison)
			}
			if order.Type == OrderTypeTransfer {
				if order.Amount < 1 {
					return fmt.Errorf("models: chain %q: transfer order %q amount must be >= 1, got %d", chain.ID, order.ID, order.Amount)
				}
			} else if order.Amount != 0 {
				return fmt.Errorf("models: chain %q: non-transfer order %q has amount %d", chain.ID, order.ID, order.Amount)
			}
			if terrs[order.PositionID] == nil {
				return fmt.Errorf("models: chain %q: order %q references unknown position %q", chain.ID, order.ID, order.PositionID)
			}
			for _, targetID := range order.TargetIDs {
				if terrs[targetID] == nil {
					return fmt.Errorf("models: chain %q: order %q references unknown target %q", chain.ID, order.ID, targetID)
				}
			}
			for destinationID, assignedCodes := range order.NobleAssignments {
				if _, exists := terrs[destinationID]; !exists {
					return fmt.Errorf("models: chain %q: order %q references unknown assignment destination %q", chain.ID, order.ID, destinationID)
				}
				for _, nobleCode := range assignedCodes {
					if nobleCode == "*" {
						continue
					}
					if _, exists := nobleCodes[string(nobleCode)]; !exists {
						return fmt.Errorf("models: chain %q: order %q references unknown assigned noble %q", chain.ID, order.ID, nobleCode)
					}
				}
			}
		}
		if chain.PendingDisperse != nil {
			pending := chain.PendingDisperse
			if chain.Orders[chain.CurrentIndex].Type != OrderTypeDisperse || chain.Orders[chain.CurrentIndex].Liaison != LiaisonModeLoop {
				return fmt.Errorf("models: chain %q: pending dispersion does not match a D order", chain.ID)
			}
			pendingArmy := armies[pending.ArmyID]
			if pendingArmy == nil {
				return fmt.Errorf("models: chain %q: pending dispersion references unknown army %q", chain.ID, pending.ArmyID)
			}
			if terrs[pending.SourceID] == nil || pendingArmy.TerritoryID != pending.SourceID {
				return fmt.Errorf("models: chain %q: pending dispersion army %q is not at source %q", chain.ID, pending.ArmyID, pending.SourceID)
			}
			carrier := armies[chain.ArmyID]
			if carrier == nil || carrier.OwnerID != pendingArmy.OwnerID {
				return fmt.Errorf("models: chain %q: pending dispersion army %q does not share its carrier owner", chain.ID, pending.ArmyID)
			}
			if pending.ArmyID != chain.ArmyID && pendingArmy.ChainID != nil {
				return fmt.Errorf("models: chain %q: pending dispersion army %q already carries chain %q", chain.ID, pending.ArmyID, *pendingArmy.ChainID)
			}
			if existingChainID, exists := pendingArmies[pending.ArmyID]; exists {
				return fmt.Errorf("models: chain %q: pending dispersion army %q is already used by chain %q", chain.ID, pending.ArmyID, existingChainID)
			}
			pendingArmies[pending.ArmyID] = chain.ID
			if len(pending.TargetIDs) == 0 {
				return fmt.Errorf("models: chain %q: pending dispersion has no targets", chain.ID)
			}
			pendingTargets := make(map[TerritoryID]bool, len(pending.TargetIDs))
			for _, targetID := range pending.TargetIDs {
				if terrs[targetID] == nil {
					return fmt.Errorf("models: chain %q: pending dispersion references unknown target %q", chain.ID, targetID)
				}
				pendingTargets[targetID] = true
			}
			for destinationID, assignedCodes := range pending.NobleAssignments {
				if _, exists := terrs[destinationID]; !exists || !pendingTargets[destinationID] {
					return fmt.Errorf("models: chain %q: pending dispersion references invalid assignment destination %q", chain.ID, destinationID)
				}
				for _, nobleCode := range assignedCodes {
					if nobleCode == "*" {
						continue
					}
					if _, exists := nobleCodes[string(nobleCode)]; !exists {
						return fmt.Errorf("models: chain %q: pending dispersion references unknown assigned noble %q", chain.ID, nobleCode)
					}
				}
			}
		}
		chains[chain.ID] = chain
	}
	for chainID := range chains {
		if sequence, isAllocatedID := chainSequence(chainID); isAllocatedID && sequence >= g.NextChainID {
			return fmt.Errorf("models: next chain id %d must be greater than stored chain %q", g.NextChainID, chainID)
		}
	}

	// 8. Infrastructures: unique ids, valid type, level >= 1, existing
	// territory, and the territory state points back at it. Infrastructures
	// have no owner: they belong to their tile (GDD §3).
	infras := make(map[InfraID]*Infrastructure, len(g.Infrastructures))
	for i := range g.Infrastructures {
		in := &g.Infrastructures[i]
		if in.ID == "" {
			return fmt.Errorf("models: infrastructure: empty id")
		}
		if _, dup := infras[in.ID]; dup {
			return fmt.Errorf("models: infrastructure %q: duplicate id", in.ID)
		}
		if !in.Type.IsValid() {
			return fmt.Errorf("models: infrastructure %q: invalid type %q", in.ID, in.Type)
		}
		if minimumLevel := in.Type.MinLevel(); in.Level < minimumLevel {
			return fmt.Errorf("models: infrastructure %q: level must be >= %d, got %d", in.ID, minimumLevel, in.Level)
		}
		if in.Ruined && in.Type != InfraTypeCastle {
			return fmt.Errorf("models: infrastructure %q: only a castle can be ruined, got %q", in.ID, in.Type)
		}
		if terrs[in.TerritoryID] == nil {
			return fmt.Errorf("models: infrastructure %q: unknown territory %q", in.ID, in.TerritoryID)
		}
		st, ok := g.TerritoryStates[in.TerritoryID]
		if !ok {
			return fmt.Errorf("models: infrastructure %q: missing TerritoryState for territory %q", in.ID, in.TerritoryID)
		}
		if st.Infrastructures == nil || *st.Infrastructures != in.ID {
			return fmt.Errorf("models: infrastructure %q: territory %q does not list it in its infrastructures", in.ID, in.TerritoryID)
		}
		infras[in.ID] = in
	}
	for _, player := range g.Players {
		if player.CapitalCastleID == nil {
			continue
		}
		infrastructure := infras[*player.CapitalCastleID]
		if infrastructure == nil {
			return fmt.Errorf("models: player %q: capital castle %q does not exist", player.ID, *player.CapitalCastleID)
		}
		if infrastructure.Type != InfraTypeCastle {
			return fmt.Errorf("models: player %q: capital infrastructure %q is %q, want %q", player.ID, *player.CapitalCastleID, infrastructure.Type, InfraTypeCastle)
		}
	}

	// 9. Territory states: exact coverage and a valid army
	// pointer whose territory agrees with the map key. At most one
	// infrastructure is allowed per territory (GDD §3), and resources are
	// non-negative.
	for id, st := range g.TerritoryStates {
		if terrs[id] == nil {
			return fmt.Errorf("models: territoryState: %q references unknown territory", id)
		}
		if st.Resources < 0 {
			return fmt.Errorf("models: territoryState %q: negative resources %d", id, st.Resources)
		}
		if st.Army != nil {
			army := armies[*st.Army]
			if army == nil {
				return fmt.Errorf("models: territoryState %q: unknown army %q", id, *st.Army)
			}
			if army.TerritoryID != id {
				return fmt.Errorf("models: territoryState %q: army %q is stationed in territory %q", id, *st.Army, army.TerritoryID)
			}
		}
		if st.Infrastructures != nil {
			iid := *st.Infrastructures
			in := infras[iid]
			if in == nil {
				return fmt.Errorf("models: territoryState %q: unknown infrastructure %q", id, iid)
			}
			if in.TerritoryID != id {
				return fmt.Errorf("models: territoryState %q: infrastructure %q is built in territory %q", id, iid, in.TerritoryID)
			}
		}
	}
	for id, army := range armies {
		st := g.TerritoryStates[army.TerritoryID]
		if st.Army == nil || *st.Army != id {
			return fmt.Errorf("models: army %q: territory %q does not reference it", id, army.TerritoryID)
		}
	}
	for id, army := range armies {
		if army.ChainID == nil {
			continue
		}
		chain := chains[*army.ChainID]
		if chain == nil {
			return fmt.Errorf("models: army %q: references unknown chain %q", id, *army.ChainID)
		}
		if chain.ArmyID != id {
			return fmt.Errorf("models: army %q: chain %q belongs to army %q", id, *army.ChainID, chain.ArmyID)
		}
	}
	for id, chain := range chains {
		army := armies[chain.ArmyID]
		if army.ChainID == nil || *army.ChainID != id {
			return fmt.Errorf("models: chain %q: army %q does not reference it", id, chain.ArmyID)
		}
	}
	for id := range terrs {
		if _, ok := g.TerritoryStates[id]; !ok {
			return fmt.Errorf("models: territory %q: missing TerritoryState entry", id)
		}
	}
	for _, player := range g.Players {
		if player.CapitalCastleID == nil {
			continue
		}
		infrastructure := infras[*player.CapitalCastleID]
		if fiefOwner, inFief := g.FiefOwnerAt(infrastructure.TerritoryID); inFief && fiefOwner != player.ID {
			return fmt.Errorf("models: player %q: capital castle %q is not controlled by its owner", player.ID, *player.CapitalCastleID)
		}
	}
	// 10. Fiefs: unique id, a valid title (annexation never changes it), the capital first
	// in a territory group without duplicates or overlap with another fief, a
	// known owner, and an optional holder noble owned by the same player. A
	// castle on the capital is NOT required here:
	// losing it dissolves the fief immediately (see engine), so a state
	// observed mid-resolution never needs one structurally.
	fiefIDs := make(map[FiefID]bool, len(g.Fiefs))
	fiefTerritories := make(map[TerritoryID]FiefID, len(g.Territories))
	for i := range g.Fiefs {
		fief := &g.Fiefs[i]
		if fief.ID == "" {
			return fmt.Errorf("models: fief: empty id")
		}
		if fiefIDs[fief.ID] {
			return fmt.Errorf("models: fief %q: duplicate id", fief.ID)
		}
		fiefIDs[fief.ID] = true
		if len(fief.Territories) < FiefMinTerritories {
			return fmt.Errorf("models: fief %q: must have at least %d territories, got %d", fief.ID, FiefMinTerritories, len(fief.Territories))
		}
		if !fief.Title.IsValid() {
			return fmt.Errorf("models: fief %q: invalid title %q", fief.ID, fief.Title)
		}
		if len(fief.Territories) == 0 || fief.Territories[0] != fief.CapitalTerritoryID {
			return fmt.Errorf("models: fief %q: first territory must be the capital %q", fief.ID, fief.CapitalTerritoryID)
		}
		seen := make(map[TerritoryID]bool, len(fief.Territories))
		for _, territoryID := range fief.Territories {
			if terrs[territoryID] == nil {
				return fmt.Errorf("models: fief %q: unknown territory %q", fief.ID, territoryID)
			}
			if seen[territoryID] {
				return fmt.Errorf("models: fief %q: duplicate territory %q", fief.ID, territoryID)
			}
			seen[territoryID] = true
			if otherFief, exists := fiefTerritories[territoryID]; exists {
				return fmt.Errorf("models: fief %q: territory %q already belongs to fief %q", fief.ID, territoryID, otherFief)
			}
			fiefTerritories[territoryID] = fief.ID
		}
		if !players[fief.OwnerID] {
			return fmt.Errorf("models: fief %q: unknown owner %q", fief.ID, fief.OwnerID)
		}
		if fief.HolderNobleID != nil {
			if !nobles[*fief.HolderNobleID] {
				return fmt.Errorf("models: fief %q: unknown holder noble %q", fief.ID, *fief.HolderNobleID)
			}
			if nobleOwners[*fief.HolderNobleID] != fief.OwnerID {
				return fmt.Errorf("models: fief %q: holder noble %q belongs to %q, not owner %q", fief.ID, *fief.HolderNobleID, nobleOwners[*fief.HolderNobleID], fief.OwnerID)
			}
			if fief.Crown {
				return fmt.Errorf("models: fief %q: crown fief held by noble %q", fief.ID, *fief.HolderNobleID)
			}
		}
		if fief.ExiledNobleID != nil {
			if !nobles[*fief.ExiledNobleID] {
				return fmt.Errorf("models: fief %q: unknown exiled noble %q", fief.ID, *fief.ExiledNobleID)
			}
			if fief.HolderNobleID == nil {
				return fmt.Errorf("models: fief %q: exiled noble %q without a holder", fief.ID, *fief.ExiledNobleID)
			}
			if *fief.ExiledNobleID == *fief.HolderNobleID {
				return fmt.Errorf("models: fief %q: noble %q is both holder and exiled", fief.ID, *fief.ExiledNobleID)
			}
		}
	}
	if err := validateSpecialDeck(g.SpecialDeck, g.Auguries, players); err != nil {
		return err
	}
	if err := validateNobleDeck(g.NobleDeck, players, nobleCodes, g.Nobles, g.Claims); err != nil {
		return err
	}
	if err := g.validateReligion(nobles); err != nil {
		return err
	}
	if err := validateActiveRegionEffects(g.ActiveRegionEffects, g.Regions); err != nil {
		return err
	}
	if err := validateTaxedFiefs(g.TaxedFiefs, fiefIDs); err != nil {
		return err
	}
	if err := validateTithedRegions(g.TithedRegions, g.Regions); err != nil {
		return err
	}
	if err := validateTrialRevoltWindows(g.TrialRevoltWindows, g.Regions); err != nil {
		return err
	}
	if err := validatePrivacy(g.Privacy, players); err != nil {
		return err
	}
	return nil
}

func validatePrivacy(privacy *PrivacyMeta, players map[PlayerID]bool) error {
	if privacy == nil {
		return nil
	}
	for playerID, chains := range privacy.ChainKnowledge {
		if !players[playerID] {
			return fmt.Errorf("models: privacy: chain knowledge has unknown player %q", playerID)
		}
		for chainID, snapshot := range chains {
			if chainID == "" || snapshot.ID == "" || snapshot.ID != chainID {
				return fmt.Errorf("models: privacy: chain knowledge has inconsistent chain id %q", chainID)
			}
			if snapshot.NobleID == "" {
				return fmt.Errorf("models: privacy: chain %q has empty noble", chainID)
			}
			if snapshot.ArmyID == "" {
				return fmt.Errorf("models: privacy: chain %q has empty army", chainID)
			}
			if len(snapshot.Orders) == 0 {
				return fmt.Errorf("models: privacy: chain %q has no orders", chainID)
			}
			if snapshot.CurrentIndex < 0 || snapshot.CurrentIndex >= len(snapshot.Orders) {
				return fmt.Errorf("models: privacy: chain %q has invalid current index %d", chainID, snapshot.CurrentIndex)
			}
		}
	}
	for playerID, combats := range privacy.CombatParticipation {
		if !players[playerID] {
			return fmt.Errorf("models: privacy: combat participation has unknown player %q", playerID)
		}
		for combatID := range combats {
			if combatID == "" {
				return fmt.Errorf("models: privacy: combat participation has empty combat id for player %q", playerID)
			}
		}
	}
	return nil
}

// isCode reports whether s contains exactly n uppercase ASCII letters.
func isCode(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func chainSequence(id ChainID) (int, bool) {
	value := string(id)
	if len(value) < 2 || value[0] != 'C' {
		return 0, false
	}
	sequence, err := strconv.Atoi(value[1:])
	if err != nil || sequence < 1 {
		return 0, false
	}
	return sequence, true
}

func armySequence(id ArmyID) (int, bool) {
	value := string(id)
	if len(value) < 2 || value[0] != 'A' {
		return 0, false
	}
	sequence, err := strconv.Atoi(value[1:])
	if err != nil || sequence < 1 {
		return 0, false
	}
	return sequence, true
}

// validateElectionCall checks the candidacy turn records: the call is dated
// within the game, and candidacies only exist along with a call.
func (g *GameState) validateElectionCall() error {
	if g.ElectionCall == nil {
		if len(g.Candidacies) != 0 {
			return fmt.Errorf("models: candidacies: %d recorded without an election call", len(g.Candidacies))
		}
		return nil
	}
	if g.ElectionCall.Turn < 1 || g.ElectionCall.Turn > g.Turn {
		return fmt.Errorf("models: election call: turn %d must be between 1 and %d", g.ElectionCall.Turn, g.Turn)
	}
	for _, election := range g.ElectionCall.Elections {
		if !election.Kind.IsValid() {
			return fmt.Errorf("models: election call: invalid kind %q", election.Kind)
		}
	}
	for _, candidacy := range g.Candidacies {
		if !candidacy.Kind.IsValid() || candidacy.NobleID == "" || candidacy.PlayerID == "" {
			return fmt.Errorf("models: candidacy of %q: invalid record", candidacy.NobleID)
		}
	}
	return nil
}
