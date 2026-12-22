package api

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

type receivedChain struct {
	chain           models.Chain
	previousChainID *models.ChainID
}

// TrackTurnPrivacy is the store callback used after a turn resolves. The
// exported wrapper keeps the privacy implementation in the API package while
// allowing internal/store to remain independent from HTTP projections.
func TrackTurnPrivacy(before, after *models.GameState, input engine.OrdersInput, report engine.TurnReport) {
	trackTurnPrivacy(before, after, input, report)
}

// trackTurnPrivacy applies the privacy effects of a resolved turn to the
// cloned result returned by the engine. The engine remains unaware of viewers.
func trackTurnPrivacy(before, after *models.GameState, input engine.OrdersInput, report engine.TurnReport) {
	privacy := ensurePrivacy(after)
	received := receivedChains(before, input, report.Receptions)
	for _, chain := range received {
		recordChainKnowledge(before, after, chain.chain, chain.previousChainID)
	}
	refreshDignityKnowledge(before, after, received)
	trackCombatParticipation(before, after, report.Combats, privacy)
	reconcileChainKnowledge(after)
}

func ensurePrivacy(state *models.GameState) *models.PrivacyMeta {
	if state.Privacy == nil {
		state.Privacy = &models.PrivacyMeta{}
	}
	if state.Privacy.ChainKnowledge == nil {
		state.Privacy.ChainKnowledge = make(map[models.PlayerID]map[models.ChainID]models.ChainSnapshot)
	}
	if state.Privacy.CombatParticipation == nil {
		state.Privacy.CombatParticipation = make(map[models.PlayerID]map[string]bool)
	}
	return state.Privacy
}

func receivedChains(before *models.GameState, input engine.OrdersInput, receptions []engine.ReceptionReport) []receivedChain {
	if before == nil {
		return nil
	}
	nextChainID := before.NextChainID
	received := make([]receivedChain, 0, len(input.Chains))
	usedReceptions := make([]bool, len(receptions))
	for _, submission := range input.Chains {
		parsed, parseErrors := orders.ParseChain(submission.Text, before)
		if len(parseErrors) != 0 || len(parsed.Orders) == 0 {
			continue
		}
		noble, exists := nobleByID(before, parsed.NobleID)
		receptionIndex := findReceivedReception(receptions, usedReceptions, submission.Player, models.NobleCode(noble.Code))
		if !exists || receptionIndex < 0 {
			continue
		}
		usedReceptions[receptionIndex] = true
		army := armyAtTerritory(before, parsed.Orders[0].PositionID)
		if army == nil {
			continue
		}

		chainID := models.ChainID(fmt.Sprintf("C%d", nextChainID))
		nextChainID++
		parsed.ID = chainID
		parsed.ArmyID = army.ID
		parsed.CurrentIndex = 0
		for index := range parsed.Orders {
			parsed.Orders[index].ArmyID = army.ID
		}
		var previousChainID *models.ChainID
		if army.ChainID != nil {
			previous := *army.ChainID
			previousChainID = &previous
		}
		received = append(received, receivedChain{chain: parsed, previousChainID: previousChainID})
	}
	return received
}

func findReceivedReception(receptions []engine.ReceptionReport, used []bool, playerID models.PlayerID, noble models.NobleCode) int {
	for index, reception := range receptions {
		if used[index] || reception.Player != playerID || reception.Noble != noble {
			continue
		}
		if reception.Received {
			return index
		}
		return -1
	}
	return -1
}

func recordChainKnowledge(before, after *models.GameState, chain models.Chain, previousChainID *models.ChainID) {
	if before == nil || after == nil {
		return
	}
	noble, nobleExists := nobleByID(before, chain.NobleID)
	army, armyExists := armyByID(before, chain.ArmyID)
	if !nobleExists || !armyExists {
		return
	}
	privacy := ensurePrivacy(after)
	snapshot := makeChainSnapshot(chain, before.Turn)

	if previousChainID != nil {
		// The army owner sees the replacement through their own submission. A
		// third party must keep its prior knowledge until an action contradicts it.
		deleteChainSnapshot(privacy, army.OwnerID, *previousChainID)
	}
	putChainSnapshot(privacy, noble.OwnerID, snapshot)
	recordDignityKnowledge(before, privacy, chain, noble, snapshot)

	if noble.Status != models.NobleStatusHostage {
		return
	}
	holder := armyAtTerritory(before, noble.LocationID)
	if holder != nil && holder.OwnerID != noble.OwnerID {
		putChainSnapshot(privacy, holder.OwnerID, snapshot)
	}
}

func makeChainSnapshot(chain models.Chain, turn int) models.ChainSnapshot {
	snapshot := models.ChainSnapshot{
		ID:           chain.ID,
		NobleID:      chain.NobleID,
		ArmyID:       chain.ArmyID,
		Orders:       cloneOrders(chain.Orders),
		CurrentIndex: chain.CurrentIndex,
		CapturedTurn: turn,
	}
	return snapshot
}

func putChainSnapshot(privacy *models.PrivacyMeta, playerID models.PlayerID, snapshot models.ChainSnapshot) {
	if playerID == "" {
		return
	}
	if privacy.ChainKnowledge[playerID] == nil {
		privacy.ChainKnowledge[playerID] = make(map[models.ChainID]models.ChainSnapshot)
	}
	privacy.ChainKnowledge[playerID][snapshot.ID] = cloneChainSnapshot(snapshot)
}

func deleteChainSnapshot(privacy *models.PrivacyMeta, playerID models.PlayerID, chainID models.ChainID) {
	if privacy == nil || privacy.ChainKnowledge == nil {
		return
	}
	delete(privacy.ChainKnowledge[playerID], chainID)
}

func cloneChainSnapshot(source models.ChainSnapshot) models.ChainSnapshot {
	clone := source
	clone.Orders = cloneOrders(source.Orders)
	return clone
}

func cloneOrders(source []models.Order) []models.Order {
	if source == nil {
		return nil
	}
	clone := make([]models.Order, len(source))
	for index, order := range source {
		clone[index] = order
		clone[index].TargetIDs = append([]models.TerritoryID(nil), order.TargetIDs...)
		clone[index].Counts = append([]int(nil), order.Counts...)
		if order.NobleAssignments != nil {
			clone[index].NobleAssignments = make(map[models.TerritoryID][]models.NobleCode, len(order.NobleAssignments))
			for destination, codes := range order.NobleAssignments {
				clone[index].NobleAssignments[destination] = append([]models.NobleCode(nil), codes...)
			}
		}
	}
	return clone
}

func reconcileChainKnowledge(state *models.GameState) {
	if state == nil || state.Privacy == nil {
		return
	}
	armies := make(map[models.ArmyID]models.Army, len(state.Armies))
	activeChains := make(map[models.ChainID]models.Chain, len(state.Chains))
	for _, army := range state.Armies {
		armies[army.ID] = army
	}
	for _, chain := range state.Chains {
		activeChains[chain.ID] = chain
	}
	for viewer, snapshots := range state.Privacy.ChainKnowledge {
		for chainID, snapshot := range snapshots {
			// A chain keeps its identity when a maneuver carries it to another
			// army: follow it, or the snapshot would point at a vanished army and
			// be dropped, hiding the chain even from its own house.
			if chain, active := activeChains[snapshot.ID]; active && chain.ArmyID != snapshot.ArmyID {
				snapshot.ArmyID = chain.ArmyID
				snapshots[chainID] = snapshot
			}
			army, exists := armies[snapshot.ArmyID]
			if !exists {
				delete(snapshots, chainID)
				continue
			}
			if _, active := activeChains[snapshot.ID]; active || army.OwnerID == viewer {
				continue
			}
			if !trajectoryContains(snapshot, army.TerritoryID) {
				delete(snapshots, chainID)
			}
		}
	}
}

// trajectoryContains is intentionally conservative: a known chain remains
// plausible when the army is at a source or destination named by any order in
// its known history. Knowledge is discarded only once the public position is
// outside that set, avoiding invalidation merely because a replacement was
// received.
func trajectoryContains(snapshot models.ChainSnapshot, position models.TerritoryID) bool {
	if len(snapshot.Orders) == 0 {
		return false
	}
	// Include the complete known chain rather than only the current suffix. A
	// snapshot can be created after a chain has already progressed, and the
	// earlier positions remain part of the observer's compatible history.
	for _, order := range snapshot.Orders {
		if order.PositionID == position {
			return true
		}
		switch order.Type {
		case models.OrderTypeAttack:
			if len(order.TargetIDs) > 0 && order.TargetIDs[0] == position {
				return true
			}
		case models.OrderTypeManeuver:
			for _, targetID := range order.TargetIDs {
				if targetID == position {
					return true
				}
			}
		}
	}
	return false
}

func trackCombatParticipation(before, after *models.GameState, combats []engine.CombatReport, privacy *models.PrivacyMeta) {
	if privacy == nil {
		return
	}
	// Combat IDs are intentionally scoped to the current report as
	// combat-<territory>. Historical reports will carry their own audience
	// metadata when report persistence is introduced.
	privacy.CombatParticipation = make(map[models.PlayerID]map[string]bool)
	beforeArmies := armyOwners(before)
	afterArmies := armyOwners(after)
	for _, combat := range combats {
		combatID := combatParticipationID(combat.Territory)
		participants := make(map[models.PlayerID]bool)
		for _, contender := range combat.Contenders {
			if contender.OwnerID != "" {
				participants[contender.OwnerID] = true
			}
			if owner, ok := beforeArmies[contender.ArmyID]; ok {
				participants[owner] = true
			}
			if owner, ok := afterArmies[contender.ArmyID]; ok {
				participants[owner] = true
			}
		}
		for _, armyID := range append(append([]models.ArmyID{}, combat.Supporters...), combat.CutSupporters...) {
			if owner, ok := beforeArmies[armyID]; ok {
				participants[owner] = true
			}
			if owner, ok := afterArmies[armyID]; ok {
				participants[owner] = true
			}
		}
		if owner := territoryOwner(before, after, combat.Territory); owner != "" {
			for _, contender := range combat.Contenders {
				if contender.ArmyID == "" && contender.Defender {
					participants[owner] = true
					break
				}
			}
		}
		// Knowing the chain of an army that fights, or supports a fight, shows
		// the whole fight: contenders, supporters and outcome.
		involved := make(map[models.ArmyID]bool)
		for _, contender := range combat.Contenders {
			if contender.ArmyID != "" {
				involved[contender.ArmyID] = true
			}
		}
		for _, armyID := range append(append([]models.ArmyID{}, combat.Supporters...), combat.CutSupporters...) {
			involved[armyID] = true
		}
		for viewer, snapshots := range privacy.ChainKnowledge {
			for _, snapshot := range snapshots {
				if involved[snapshot.ArmyID] {
					participants[viewer] = true
				}
			}
		}
		for playerID := range participants {
			if playerID == models.NeutralPlayerID {
				// Rebel armies fight without an audience: neutral ownership is
				// not a player and would fail the state validation.
				continue
			}
			if privacy.CombatParticipation[playerID] == nil {
				privacy.CombatParticipation[playerID] = make(map[string]bool)
			}
			privacy.CombatParticipation[playerID][combatID] = true
		}
	}
}

func armyOwners(state *models.GameState) map[models.ArmyID]models.PlayerID {
	owners := make(map[models.ArmyID]models.PlayerID)
	if state == nil {
		return owners
	}
	for _, army := range state.Armies {
		owners[army.ID] = army.OwnerID
	}
	return owners
}

func territoryOwner(before, after *models.GameState, territoryID models.TerritoryID) models.PlayerID {
	for _, state := range []*models.GameState{before, after} {
		if state == nil {
			continue
		}
		if controller, controlled := state.TerritoryController(territoryID); controlled {
			return controller
		}
	}
	return ""
}

func armyByID(state *models.GameState, armyID models.ArmyID) (models.Army, bool) {
	if state == nil {
		return models.Army{}, false
	}
	for _, army := range state.Armies {
		if army.ID == armyID {
			return army, true
		}
	}
	return models.Army{}, false
}

func nobleByID(state *models.GameState, nobleID models.NobleID) (models.Noble, bool) {
	if state == nil {
		return models.Noble{}, false
	}
	for _, noble := range state.Nobles {
		if noble.ID == nobleID {
			return noble, true
		}
	}
	return models.Noble{}, false
}

func armyAtTerritory(state *models.GameState, territoryID models.TerritoryID) *models.Army {
	if state == nil {
		return nil
	}
	territoryState, exists := state.TerritoryStates[territoryID]
	if !exists || territoryState.Army == nil {
		return nil
	}
	army, exists := armyByID(state, *territoryState.Army)
	if !exists || army.TerritoryID != territoryID {
		return nil
	}
	return &army
}

// TurnReportView is the player-filtered JSON form of a turn report. Combat
// details and order details from unknown chains are redacted server-side.
type TurnReportView struct {
	Header      models.CalendarPosition    `json:"header"`
	Players     []engine.PlayerReport      `json:"players"`
	Receptions  []engine.ReceptionReport   `json:"receptions"`
	Production  []engine.ProductionReport  `json:"production"`
	Income      []engine.IncomeReport      `json:"income"`
	Mills       []engine.MillReport        `json:"mills"`
	Tithes      []engine.TitheIncomeReport `json:"tithes"`
	Consumption []engine.ConsumptionReport `json:"consumption"`
	Combats     []CombatView               `json:"combats"`
	Orders      []OrderReportView          `json:"orders"`
	// Transfers are the ledger entries of the transfers the viewer sent, was
	// addressed or was laid; the observer reads them all.
	Transfers     []engine.TransferReport     `json:"transfers"`
	Movements     []MovementView              `json:"movements"`
	Moves         []engine.MoveReport         `json:"moves"`
	Nobles        []engine.NobleReport        `json:"nobles"`
	SeasonEffects []engine.SeasonEffectReport `json:"seasonEffects"`
	Rumors        []engine.RumorReport        `json:"rumors"`
	Cards         []engine.CardReport         `json:"cards"`
	Announcements []engine.AnnouncementReport `json:"announcements"`
	Winter        *engine.WinterReport        `json:"winter,omitempty"`
	Fiefs         []engine.FiefReport         `json:"fiefs"`
	Marriages     []engine.MarriageReport     `json:"marriages"`
	Elections     []engine.ElectionResult     `json:"elections"`
	// Candidacies are the candidacies declared during a candidacy turn: public.
	Candidacies []engine.CandidacyReport `json:"candidacies"`
	// Discards are the lines a forced resolution set aside; only their author
	// and the observer read them.
	Discards []engine.OrderDiscard `json:"discards"`
	// NoOrders lists the houses that sealed no orders when the turn resolved;
	// it is public, like the sealing statuses.
	NoOrders []models.PlayerID `json:"noOrders"`
	// SpiedHands are the hands of the players holding a spy of the viewer
	// hostage at the end of the turn; nobody else reads them.
	SpiedHands []SpiedHandView `json:"spiedHands"`
	// Gifts are the card gifts and hand overflow discards of the turn that
	// concern the viewer's house; nobody else reads them (the observer reads
	// them all).
	Gifts []engine.GiftReport `json:"gifts"`
	// HeadAlliances are the head alliances after the turn: public, like the
	// scores they weigh on. Nil for a report stored before the field existed.
	HeadAlliances []engine.HeadAlliance `json:"headAlliances"`
}

// SpiedHandView is the hand of a player seen through a spy.
type SpiedHandView struct {
	Player      models.PlayerID   `json:"player"`
	SpecialHand []models.CardKind `json:"specialHand"`
	NobleHand   []NobleCardView   `json:"nobleHand"`
}

// OrderReportView keeps order outcomes useful to spectators without returning
// the source, targets, noble, or internal identifiers of an unknown chain.
type OrderReportView struct {
	Visibility       string
	Army             models.ArmyID
	Chain            models.ChainID
	Order            models.OrderID
	Owner            models.PlayerID
	Noble            models.NobleCode
	NobleName        string
	Type             models.OrderType
	Source           models.TerritoryID
	Target           models.TerritoryID
	Targets          []models.TerritoryID
	Counts           []int
	Amount           int
	NobleAssignments map[models.TerritoryID][]models.NobleCode
	Liaison          models.LiaisonMode
	Outcome          engine.Outcome
	Reason           string
	InterceptedAt    models.TerritoryID
	Progression      engine.Progression
	IndexBefore      int
	IndexAfter       int
}

func (view OrderReportView) MarshalJSON() ([]byte, error) {
	if view.Visibility == "hidden" {
		return json.Marshal(struct {
			Visibility string         `json:"visibility"`
			Outcome    engine.Outcome `json:"outcome"`
		}{Visibility: view.Visibility, Outcome: view.Outcome})
	}
	return json.Marshal(struct {
		Visibility       string                                    `json:"visibility"`
		Army             models.ArmyID                             `json:"army"`
		Chain            models.ChainID                            `json:"chain"`
		Order            models.OrderID                            `json:"order"`
		Owner            models.PlayerID                           `json:"owner"`
		Noble            models.NobleCode                          `json:"noble"`
		NobleName        string                                    `json:"nobleName,omitempty"`
		Type             models.OrderType                          `json:"type"`
		Source           models.TerritoryID                        `json:"source"`
		Target           models.TerritoryID                        `json:"target,omitempty"`
		Targets          []models.TerritoryID                      `json:"targets,omitempty"`
		Counts           []int                                     `json:"counts,omitempty"`
		Amount           int                                       `json:"amount,omitempty"`
		NobleAssignments map[models.TerritoryID][]models.NobleCode `json:"nobleAssignments,omitempty"`
		Liaison          models.LiaisonMode                        `json:"liaison"`
		Outcome          engine.Outcome                            `json:"outcome"`
		Reason           string                                    `json:"reason,omitempty"`
		InterceptedAt    models.TerritoryID                        `json:"interceptedAt,omitempty"`
		Progression      engine.Progression                        `json:"progression"`
		IndexBefore      int                                       `json:"indexBefore"`
		IndexAfter       int                                       `json:"indexAfter"`
	}{
		Visibility:       view.Visibility,
		Army:             view.Army,
		Chain:            view.Chain,
		Order:            view.Order,
		Owner:            view.Owner,
		Noble:            view.Noble,
		NobleName:        view.NobleName,
		Type:             view.Type,
		Source:           view.Source,
		Target:           view.Target,
		Targets:          view.Targets,
		Counts:           view.Counts,
		Amount:           view.Amount,
		NobleAssignments: view.NobleAssignments,
		Liaison:          view.Liaison,
		Outcome:          view.Outcome,
		Reason:           view.Reason,
		InterceptedAt:    view.InterceptedAt,
		Progression:      view.Progression,
		IndexBefore:      view.IndexBefore,
		IndexAfter:       view.IndexAfter,
	})
}

// combatParticipationID keys the participation of a viewer in the combat of a
// territory.
func combatParticipationID(territory models.TerritoryID) string {
	return fmt.Sprintf("combat-%s", territory)
}

// tookPartInCombat tells whether the viewer fought, or supported a fight, on
// the territory: it then reads the combat exactly.
func tookPartInCombat(privacy *models.PrivacyMeta, viewer models.PlayerID, territory models.TerritoryID) bool {
	return privacy != nil && privacy.CombatParticipation[viewer][combatParticipationID(territory)]
}

// MovementView is an army's move as one viewer may read it. An exact entry
// names the army; a general one only says that a contested fight took place
// and who came out on top, without any army, owner or origin.
type MovementView struct {
	Visibility string               `json:"visibility"`
	Kind       engine.MovementKind  `json:"kind"`
	Army       models.ArmyID        `json:"army,omitempty"`
	Owner      models.PlayerID      `json:"owner,omitempty"`
	Legs       []engine.MovementLeg `json:"legs"`
	Combat     models.TerritoryID   `json:"combat,omitempty"`
	Reason     string               `json:"reason,omitempty"`
}

// projectMovements keeps the moves the viewer may know: those of a chain it
// knows (the origin included), then the armies of a fight it took part in
// (their origin stays hidden unless it knows the chain), then, for any other
// contested fight, its general outcome. A move nobody opposed whose order the
// viewer does not know is still listed, with its army and destination (public
// on the map) but not its origin; a failure never is, as it would reveal the
// intended target of a hidden order.
func projectMovements(movements []engine.ArmyMovement, viewer models.PlayerID, privacy *models.PrivacyMeta) []MovementView {
	views := make([]MovementView, 0, len(movements))
	for _, movement := range movements {
		view := MovementView{Kind: movement.Kind, Combat: movement.Combat, Reason: movement.Reason}
		known := viewerKnowsChainSnapshot(privacy, viewer, movement.Chain)
		participant := movement.Combat != "" && tookPartInCombat(privacy, viewer, movement.Combat)
		switch {
		case known || participant || (movement.Combat == "" && movement.Kind == engine.MovementMove):
			view.Visibility, view.Army, view.Owner = "exact", movement.Army, movement.Owner
		case movement.Combat != "":
			view.Visibility = "general"
		default:
			// A failed or unopposed-conquest entry without a fight would name
			// the target of an order the viewer does not know.
			continue
		}
		view.Legs = make([]engine.MovementLeg, len(movement.Legs))
		for index, leg := range movement.Legs {
			view.Legs[index] = engine.MovementLeg{To: leg.To}
			if known {
				view.Legs[index].From = leg.From
			}
		}
		views = append(views, view)
	}
	return views
}

// CombatView has two JSON variants. The general variant deliberately has no
// fields from which forces or army identities can be reconstructed.
type CombatView struct {
	Visibility    string
	Territory     models.TerritoryID
	BaseDefense   int
	Defense       int
	CastleBonus   int
	Contenders    []engine.CombatContender
	Supporters    []models.ArmyID
	Winner        models.ArmyID
	Dislodged     models.ArmyID
	CutSupporters []models.ArmyID
	Reason        string
	Standoff      bool
	Outcome       string
}

func (view CombatView) MarshalJSON() ([]byte, error) {
	if view.Visibility == "general" {
		return json.Marshal(struct {
			Visibility string             `json:"visibility"`
			Territory  models.TerritoryID `json:"territory"`
			Outcome    string             `json:"outcome"`
		}{
			Visibility: view.Visibility,
			Territory:  view.Territory,
			Outcome:    view.Outcome,
		})
	}
	return json.Marshal(struct {
		Visibility    string                   `json:"visibility"`
		Territory     models.TerritoryID       `json:"territory"`
		BaseDefense   int                      `json:"baseDefense"`
		Defense       int                      `json:"defense"`
		CastleBonus   int                      `json:"castleBonus"`
		Contenders    []engine.CombatContender `json:"contenders"`
		Supporters    []models.ArmyID          `json:"supporters,omitempty"`
		Winner        models.ArmyID            `json:"winner,omitempty"`
		Dislodged     models.ArmyID            `json:"dislodged,omitempty"`
		CutSupporters []models.ArmyID          `json:"cutSupporters"`
		Reason        string                   `json:"reason"`
		Standoff      bool                     `json:"standoff"`
	}{
		Visibility:    view.Visibility,
		Territory:     view.Territory,
		BaseDefense:   view.BaseDefense,
		Defense:       view.Defense,
		CastleBonus:   view.CastleBonus,
		Contenders:    view.Contenders,
		Supporters:    view.Supporters,
		Winner:        view.Winner,
		Dislodged:     view.Dislodged,
		CutSupporters: view.CutSupporters,
		Reason:        view.Reason,
		Standoff:      view.Standoff,
	})
}

func projectReport(report engine.TurnReport, viewer models.PlayerID, privacy *models.PrivacyMeta) TurnReportView {
	view := TurnReportView{
		Header:        report.Header,
		Players:       append([]engine.PlayerReport{}, report.Players...),
		Receptions:    append([]engine.ReceptionReport{}, report.Receptions...),
		Production:    append([]engine.ProductionReport{}, report.Production...),
		Income:        append([]engine.IncomeReport{}, report.Income...),
		Mills:         append([]engine.MillReport{}, report.Mills...),
		Tithes:        append([]engine.TitheIncomeReport{}, report.Tithes...),
		Consumption:   append([]engine.ConsumptionReport{}, report.Consumption...),
		Combats:       make([]CombatView, 0, len(report.Combats)),
		Orders:        make([]OrderReportView, 0, len(report.Orders)),
		Transfers:     visibleTransfers(report.Transfers, viewer),
		Movements:     projectMovements(report.Movements, viewer, privacy),
		Moves:         append([]engine.MoveReport{}, report.Moves...),
		Nobles:        append([]engine.NobleReport{}, report.Nobles...),
		SeasonEffects: visibleSeasonEffects(report.SeasonEffects, viewer),
		Rumors:        heardRumors(report.Rumors, report.RumorHearing, viewer, report.Header.Turn),
		Cards:         visibleCards(report.Cards, viewer),
		Announcements: append([]engine.AnnouncementReport{}, report.Announcements...),
		Winter:        report.Winter,
		Fiefs:         append([]engine.FiefReport{}, report.Fiefs...),
		Marriages:     append([]engine.MarriageReport{}, report.Marriages...),
		Elections:     append([]engine.ElectionResult{}, report.Elections...),
		Candidacies:   append([]engine.CandidacyReport{}, report.Candidacies...),
		Discards:      visibleDiscards(report.Discards, viewer),
		NoOrders:      append([]models.PlayerID{}, report.NoOrders...),
		SpiedHands:    spiedHandsFor(report.SpiedHands, viewer),
		Gifts:         visibleGifts(report.Gifts, viewer),
	}
	if report.HeadAlliances != nil {
		view.HeadAlliances = append([]engine.HeadAlliance{}, report.HeadAlliances...)
	}
	view.Winter = redactHiddenDignities(report.Winter, viewer)
	if view.Winter != nil && viewer != models.SpectatorViewer {
		winter := *view.Winter
		winter.Rumors = heardRumors(winter.Rumors, report.RumorHearing, viewer, report.Header.Turn)
		view.Winter = &winter
	}
	for _, order := range report.Orders {
		if viewer == models.SpectatorViewer || order.Owner == viewer || privacy != nil && viewerKnowsChainSnapshot(privacy, viewer, order.Chain) {
			view.Orders = append(view.Orders, knownOrderReport(order))
		} else {
			view.Orders = append(view.Orders, OrderReportView{Visibility: "hidden", Outcome: order.Outcome})
		}
	}
	for _, combat := range report.Combats {
		exact := viewer == models.SpectatorViewer || tookPartInCombat(privacy, viewer, combat.Territory)
		if exact {
			view.Combats = append(view.Combats, CombatView{
				Visibility:    "exact",
				Territory:     combat.Territory,
				BaseDefense:   combat.BaseDefense,
				Defense:       combat.Defense,
				CastleBonus:   combat.CastleBonus,
				Contenders:    append([]engine.CombatContender(nil), combat.Contenders...),
				Supporters:    append([]models.ArmyID(nil), combat.Supporters...),
				Winner:        combat.Winner,
				Dislodged:     combat.Dislodged,
				CutSupporters: append([]models.ArmyID(nil), combat.CutSupporters...),
				Reason:        combat.Reason,
				Standoff:      combat.Standoff,
			})
			continue
		}
		if !combat.IsContested() {
			// An unopposed move is no combat: only those who took part see it.
			continue
		}
		view.Combats = append(view.Combats, CombatView{
			Visibility: "general",
			Territory:  combat.Territory,
			Outcome:    generalCombatOutcome(combat),
		})
	}
	return view
}

// visibleTransfers keeps the transfers the viewer sent (read exactly), and the
// delivered ones addressed to it or laid on a cell of its armies: those two
// only read what arrived, not where the stock came from, which army carried it
// nor how much was ordered. The observer reads them all.
func visibleTransfers(transfers []engine.TransferReport, viewer models.PlayerID) []engine.TransferReport {
	visible := []engine.TransferReport{}
	for _, transfer := range transfers {
		switch {
		case viewer == models.SpectatorViewer || transfer.Owner == viewer:
			visible = append(visible, transfer)
		case transfer.Outcome == engine.OutcomeSuccess && (transfer.Recipient == viewer || transfer.InterceptorOwner == viewer):
			visible = append(visible, engine.TransferReport{
				Owner: transfer.Owner, Target: transfer.Target, Recipient: transfer.Recipient,
				Amount: transfer.Amount, Partial: transfer.Partial, Outcome: transfer.Outcome, Reason: transfer.Reason,
				InterceptedAt: transfer.InterceptedAt, InterceptorArmy: transfer.InterceptorArmy, InterceptorOwner: transfer.InterceptorOwner,
			})
		}
	}
	return visible
}

// ProjectReport returns the player-filtered report projection used by the REST
// API. Persistence adapters use this function when writing per-player report
// documents so historical listeners receive the same redaction as HTTP.
func ProjectReport(report engine.TurnReport, viewer models.PlayerID, privacy *models.PrivacyMeta) TurnReportView {
	return projectReport(report, viewer, privacy)
}

// spiedHandsFor keeps the hands revealed to the viewer by her spies.
func spiedHandsFor(reports []engine.SpiedHandReport, viewer models.PlayerID) []SpiedHandView {
	hands := []SpiedHandView{}
	for _, report := range reports {
		if report.Viewer != viewer {
			continue
		}
		hand := SpiedHandView{Player: report.Player, SpecialHand: append([]models.CardKind{}, report.SpecialHand...), NobleHand: []NobleCardView{}}
		for _, card := range report.NobleHand {
			hand.NobleHand = append(hand.NobleHand, NobleCardView{ID: card.ID, Kind: card.Kind, Code: card.Code, Name: card.Name, Sex: card.Sex, Dignity: card.Dignity})
		}
		hands = append(hands, hand)
	}
	return hands
}

func viewerKnowsChainSnapshot(privacy *models.PrivacyMeta, viewer models.PlayerID, chainID models.ChainID) bool {
	if viewer == models.SpectatorViewer {
		return true
	}
	if privacy == nil || chainID == "" {
		return false
	}
	_, known := privacy.ChainKnowledge[viewer][chainID]
	return known
}

func knownOrderReport(order engine.OrderReport) OrderReportView {
	return OrderReportView{
		Visibility:       "known",
		Army:             order.Army,
		Chain:            order.Chain,
		Order:            order.Order,
		Owner:            order.Owner,
		Noble:            order.Noble,
		NobleName:        order.NobleName,
		Type:             order.Type,
		Source:           order.Source,
		Target:           order.Target,
		Targets:          append([]models.TerritoryID(nil), order.Targets...),
		Counts:           append([]int(nil), order.Counts...),
		Amount:           order.Amount,
		NobleAssignments: cloneNobleAssignments(order.NobleAssignments),
		Liaison:          order.Liaison,
		Outcome:          order.Outcome,
		Reason:           order.Reason,
		InterceptedAt:    order.InterceptedAt,
		Progression:      order.Progression,
		IndexBefore:      order.IndexBefore,
		IndexAfter:       order.IndexAfter,
	}
}

func cloneNobleAssignments(source map[models.TerritoryID][]models.NobleCode) map[models.TerritoryID][]models.NobleCode {
	if source == nil {
		return nil
	}
	clone := make(map[models.TerritoryID][]models.NobleCode, len(source))
	for destination, codes := range source {
		clone[destination] = append([]models.NobleCode(nil), codes...)
	}
	return clone
}

func generalCombatOutcome(combat engine.CombatReport) string {
	if combat.Standoff || combat.Reason == "standoff" {
		return "standoff"
	}
	if combat.Winner != "" || combat.Reason == "attack_wins" {
		return "attack_wins"
	}
	return "defense_holds"
}

// redactHiddenDignities drops from the winter report the nominations of
// hidden dignities that the viewer did not play: the other players only see a
// lady, never her dignity (specs/dames.md § Dignités cachées).
func redactHiddenDignities(winter *engine.WinterReport, viewer models.PlayerID) *engine.WinterReport {
	if winter == nil || viewer == models.SpectatorViewer {
		return winter
	}
	redacted := *winter
	redacted.Investments = make([]engine.WinterInvestmentReport, 0, len(winter.Investments))
	for _, investment := range winter.Investments {
		if investment.Player != viewer && (revealsHiddenDignity(investment) || isPrivateBallot(investment)) {
			continue
		}
		if investment.Player != viewer && investment.Kind == engine.EventTypeRejected {
			if investment.Order == nil {
				// A rejected card play carries no winter order: its reason
				// names the card, which is private to its player.
				investment.Reason = ""
			}
			investment = stripRejectedOrder(investment)
		}
		redacted.Investments = append(redacted.Investments, investment)
	}
	// A winter-sheet assassination card stays as private as the action one.
	redacted.Cards = visibleCards(winter.Cards, viewer)
	return &redacted
}

// stripRejectedOrder keeps from another player's rejected winter order only
// the fact and, for a winter order, the reason: the order, the noble, the dignity and the claim
// target would give away a card of a private hand.
func stripRejectedOrder(investment engine.WinterInvestmentReport) engine.WinterInvestmentReport {
	investment.Order = nil
	investment.Noble, investment.NobleCode, investment.NobleName = "", "", ""
	investment.Dignity, investment.ClaimTarget, investment.ClaimTargetName = "", "", ""
	return investment
}

// recordDignityKnowledge gives the owners of the emission-based information
// dignities the chains emitted this turn (specs/dames.md § Dignités): the
// abbess those started in her region, the correspondent those of the player
// holding her hostage. The castellan and the D'Eon do not depend on
// the emission: refreshDignityKnowledge reveals the current chains of their
// zone at the end of each resolution.
func recordDignityKnowledge(before *models.GameState, privacy *models.PrivacyMeta, chain models.Chain, emitter models.Noble, snapshot models.ChainSnapshot) {
	for _, lady := range before.Nobles {
		if lady.SeesAbbeyOrders() && lady.AbbeyRegion != "" {
			territories := regionTerritories(before.Regions, lady.AbbeyRegion)
			if slices.Contains(territories, lady.LocationID) && len(chain.Orders) > 0 && slices.Contains(territories, chain.Orders[0].PositionID) {
				putChainSnapshot(privacy, lady.OwnerID, snapshot)
			}
		}
		if holder := hostHolder(before, lady); lady.SeesHostOrders() && holder != "" && emitter.OwnerID == holder {
			putChainSnapshot(privacy, lady.OwnerID, snapshot)
		}
	}
}

// refreshDignityKnowledge runs at the end of a resolution: the owner of the
// castellan or of the D'Eon receives, or sees refreshed, the chain
// of every army in the dignity's zone, whenever that chain was emitted. A chain
// is seen when its army stands in the zone at the start of the resolution
// or at its end, whether the chain dates from an earlier turn, was received
// this turn or is still running, so a chain that ends during the resolution is known for that turn
// and its report is detailed. The snapshot of another chain of an army of the
// zone is dropped, which retires a finished chain at the next resolution; a
// chain whose army leaves the zone off its plan is dropped by
// reconcileChainKnowledge. A noble that no longer has the power keeps what it
// learned, like any other known chain.
func refreshDignityKnowledge(before, after *models.GameState, received []receivedChain) {
	privacy := ensurePrivacy(after)
	startChains := slices.Clone(before.Chains)
	for _, chain := range received {
		startChains = append(startChains, chain.chain)
	}
	for _, lady := range after.Nobles {
		type sight struct {
			seen    map[models.ChainID]models.Chain
			touched map[models.ArmyID]bool
		}
		sights := map[models.PlayerID]*sight{}
		scan := func(state *models.GameState, chains []models.Chain) {
			viewers, zone := dignityZone(state, lady)
			for _, viewer := range viewers {
				if sights[viewer] == nil {
					sights[viewer] = &sight{seen: map[models.ChainID]models.Chain{}, touched: map[models.ArmyID]bool{}}
				}
				for _, army := range state.Armies {
					if !slices.Contains(zone, army.TerritoryID) {
						continue
					}
					sights[viewer].touched[army.ID] = true
					for _, chain := range chains {
						if chain.ArmyID == army.ID {
							sights[viewer].seen[chain.ID] = chain
						}
					}
				}
			}
		}
		scan(before, startChains)
		scan(after, startChains)
		scan(after, after.Chains)
		for viewer, sight := range sights {
			for knownID, known := range privacy.ChainKnowledge[viewer] {
				if _, revealed := sight.seen[knownID]; !revealed && sight.touched[known.ArmyID] && !ownsArmy(after, viewer, known.ArmyID) {
					delete(privacy.ChainKnowledge[viewer], knownID)
				}
			}
			for _, chain := range sight.seen {
				putChainSnapshot(privacy, viewer, makeChainSnapshot(chain, before.Turn))
			}
		}
	}
}

func ownsArmy(state *models.GameState, player models.PlayerID, armyID models.ArmyID) bool {
	army, exists := armyByID(state, armyID)
	return exists && army.OwnerID == player
}

// dignityZone resolves what the castellan and the D'Eon of a noble
// reveal: who learns it and the territories whose armies are seen. The
// castellan sees the fiefs of the owner of her castle (her captor shares it),
// the D'Eon her region from a castle or a village.
func dignityZone(state *models.GameState, lady models.Noble) (viewers []models.PlayerID, zone []models.TerritoryID) {
	if lady.SeesFiefOrders() && inCastle(state, lady.LocationID) {
		if fief := fiefOf(state, lady.LocationID); fief != nil {
			viewers = append(viewers, lady.OwnerID)
			if holder := hostHolder(state, lady); holder != "" {
				viewers = append(viewers, holder)
			}
			for _, owned := range state.Fiefs {
				if owned.OwnerID == fief.OwnerID {
					zone = append(zone, owned.Territories...)
				}
			}
		}
	}
	if lady.SeesRegionOrders() && inSettlement(state, lady.LocationID) {
		viewers = append(viewers, lady.OwnerID)
		for _, region := range state.Regions {
			if slices.Contains(region.Territories, lady.LocationID) {
				zone = append(zone, region.Territories...)
			}
		}
	}
	return viewers, zone
}

// hostHolder is the owner of the army that holds the hostage noble, or "".
func hostHolder(state *models.GameState, noble models.Noble) models.PlayerID {
	if noble.Status != models.NobleStatusHostage {
		return ""
	}
	if army := armyAtTerritory(state, noble.LocationID); army != nil && army.OwnerID != noble.OwnerID {
		return army.OwnerID
	}
	return ""
}

// inSettlement reports whether a castle or a village that is not a ruin stands
// on the territory.
func inSettlement(state *models.GameState, territoryID models.TerritoryID) bool {
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.TerritoryID == territoryID && infrastructure.IsSettlement() && !infrastructure.IsRuined() {
			return true
		}
	}
	return false
}

func inCastle(state *models.GameState, territoryID models.TerritoryID) bool {
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.TerritoryID == territoryID && infrastructure.IsLiveCastle() {
			return true
		}
	}
	return false
}

func fiefOf(state *models.GameState, territoryID models.TerritoryID) *models.Fief {
	for index := range state.Fiefs {
		if slices.Contains(state.Fiefs[index].Territories, territoryID) {
			return &state.Fiefs[index]
		}
	}
	return nil
}

func regionTerritories(regions []models.Region, seed models.TerritoryID) []models.TerritoryID {
	for _, region := range regions {
		if region.Seed == seed {
			return region.Territories
		}
	}
	return nil
}

// revealsHiddenDignity tells the winter entries that would give away a hidden
// dignity: its nomination, or the rejection of the order that played its card.
// isPrivateBallot reports whether the investment is a rejected vote or an
// inquiry: the order it carries names the candidate its author backed, and
// ballots stay private (specs/religieux.md § Votes); an inquiry names the
// noble investigated, which only its author may know.
func isPrivateBallot(investment engine.WinterInvestmentReport) bool {
	if investment.Kind == engine.EventTypeRitual || investment.Kind == engine.EventTypeEonIdentity || investment.Kind == engine.EventTypeInquiry || investment.Kind == engine.EventTypeTrialFiled {
		return true
	}
	return investment.Order != nil && (investment.Order.Type == models.WinterOrderTypeVote || investment.Order.Type == models.WinterOrderTypeRitual || investment.Order.Type == models.WinterOrderTypeInquiry || investment.Order.Type == models.WinterOrderTypeTrial)
}

func revealsHiddenDignity(investment engine.WinterInvestmentReport) bool {
	if investment.Dignity != "" && investment.Dignity.Effect().Hidden {
		return true
	}
	if investment.Order != nil && investment.Order.Type == models.WinterOrderTypeRecruitNoble && investment.Order.Eon {
		// A rejected R N ... EON would tell that the player holds the card.
		return true
	}
	if investment.Order == nil || investment.Order.Type != models.WinterOrderTypeDignity {
		return false
	}
	dignity, known := models.DignityForCardCode(investment.Order.CardCode)
	return known && dignity.Effect().Hidden
}

// visibleSeasonEffects drops, for a viewer, the season effects that are private:
// a tunnel escape is known only to the player who played the card and to the
// holder of the freed noble (specs/ordres-speciaux.md § Souterrain). A justice
// that executes is public, naming its player; one that fails is told to that
// player alone (§ Justice). An assassination is public but names no culprit:
// the player who played the card and the commissioner are revealed only to the
// card's owner (§ Assassinat). Every other effect is public, except the
// revelation of a commissioner by an inquiry, which only the inquirer reads
// (§ Assassinat).
func visibleSeasonEffects(effects []engine.SeasonEffectReport, viewer models.PlayerID) []engine.SeasonEffectReport {
	visible := make([]engine.SeasonEffectReport, 0, len(effects))
	for _, effect := range effects {
		if effect.Kind == engine.EventTypeTunnel && effect.Reason == engine.TunnelEscapeReason &&
			viewer != models.SpectatorViewer && viewer != effect.Owner && viewer != effect.Holder {
			continue
		}
		if effect.Kind == engine.EventTypeAssassinationRevealed && viewer != models.SpectatorViewer && viewer != effect.Owner {
			continue
		}
		if effect.Kind == engine.EventTypeAssassination {
			effect = redactAssassination(effect, viewer)
		}
		if effect.Kind == engine.EventTypeJustice && effect.Reason == engine.JusticeNoEffectReason &&
			viewer != models.SpectatorViewer && viewer != effect.Owner {
			// A failed justice is told to its player alone; an execution is
			// public, with the player who obtained it (§ Justice).
			continue
		}
		visible = append(visible, effect)
	}
	return visible
}

// redactAssassination hides who ordered an assassination, and the commissioner,
// from every viewer but the player who played the card and the spectator. The
// owner of the victim, like everyone else, only learns the death; the players
// who inquired are told by their own assassination_revealed event.
func redactAssassination(effect engine.SeasonEffectReport, viewer models.PlayerID) engine.SeasonEffectReport {
	switch {
	case viewer == models.SpectatorViewer || viewer == effect.Owner:
		return effect
	}
	effect.Owner, effect.Commissioner, effect.CommissionerName = "", "", ""
	return effect
}

// privateCardPlay reports whether the play of a card of this kind is told to
// its player alone: an assassination names no culprit, a justice that fails
// stays secret (an execution is public through its season effect), a tunnel
// escape or attack is no nominative rumor (specs/ordres-speciaux.md).
func privateCardPlay(kind models.CardKind) bool {
	return kind == models.CardKindAssassination || kind == models.CardKindJustice || kind == models.CardKindTunnel
}

// visibleCards drops, for a viewer, the play of an assassination, justice or
// tunnel card by another player: the report must name no culprit and keep the
// failures secret.
func visibleCards(cards []engine.CardReport, viewer models.PlayerID) []engine.CardReport {
	visible := make([]engine.CardReport, 0, len(cards))
	for _, card := range cards {
		if privateCardPlay(card.Kind) && card.EventType == engine.EventTypeDeckOrderPlayed && viewer != models.SpectatorViewer && viewer != card.Player {
			continue
		}
		visible = append(visible, card)
	}
	return visible
}

// visibleGifts keeps the gift and overflow entries that tell the viewer's own
// house: the giver of a gift, its receiver, the owner of the cards lost above
// the hand limit. The observer reads them all.
func visibleGifts(gifts []engine.GiftReport, viewer models.PlayerID) []engine.GiftReport {
	visible := []engine.GiftReport{}
	for _, gift := range gifts {
		if viewer == models.SpectatorViewer || gift.Player == viewer {
			visible = append(visible, gift)
		}
	}
	return visible
}

// visibleDiscards keeps the discards of the viewer's own sketch, or all of
// them for the observer; they would reveal the content of someone's draft.
func visibleDiscards(discards []engine.OrderDiscard, viewer models.PlayerID) []engine.OrderDiscard {
	visible := []engine.OrderDiscard{}
	for _, discard := range discards {
		if viewer == models.SpectatorViewer || discard.Player == viewer {
			visible = append(visible, discard)
		}
	}
	return visible
}
