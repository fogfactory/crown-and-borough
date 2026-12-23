package engine

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

var (
	ErrSupplyLineWinter           = errors.New("engine: supply line unavailable in winter")
	ErrSupplyLineUnknownTerritory = errors.New("engine: supply line unknown territory")
	ErrSupplyLineNoArmy           = errors.New("engine: supply line no army")
	ErrSupplyLineNoSource         = errors.New("engine: supply line no source")
)

type SupplyLineKind string

const (
	SupplyLineKindArmy     SupplyLineKind = "army"
	SupplyLineKindSource   SupplyLineKind = "source"
	SupplyLineKindTransfer SupplyLineKind = "transfer"
)

// SupplyLine describes the source and shortest route used to assign supply to
// one army, or the reachable zone of a selected supply source.
type SupplyLine struct {
	Kind              SupplyLineKind       `json:"kind"`
	Territory         models.TerritoryID   `json:"territory"`
	ArmyOwner         models.PlayerID      `json:"armyOwner"`
	ArmySize          int                  `json:"armySize"`
	TerrainProduction int                  `json:"terrainProduction"`
	FamineRations     int                  `json:"famineRations"`
	BonusRations      int                  `json:"bonusRations"`
	LocalProduction   int                  `json:"localProduction"`
	Rations           int                  `json:"rations"`
	TotalDemand       int                  `json:"totalDemand"`
	Demand            int                  `json:"demand"`
	Source            *models.TerritoryID  `json:"source"`
	Distance          int                  `json:"distance"`
	Path              []models.TerritoryID `json:"path"`
	Reachable         []models.TerritoryID `json:"reachable"`
	// Potential is Reachable as it would be with no enemy army on the board:
	// the full range of the grid, to plan conquests. It contains Reachable.
	Potential    []models.TerritoryID `json:"potential"`
	SelfSupplied bool                 `json:"selfSupplied"`
}

// TransferLine projects an action-turn resource transfer. The path is
// returned even when the target is out of range so the frontend can render an
// estimate before submission; Reason then tells why the order would be
// invalid. Interceptions lists the cells of the path where an army of a third
// player would take the stock.
type TransferLine struct {
	Kind                 SupplyLineKind       `json:"kind"`
	Source               models.TerritoryID   `json:"source"`
	Target               models.TerritoryID   `json:"target"`
	ArmyOwner            models.PlayerID      `json:"armyOwner"`
	RecipientArmy        models.ArmyID        `json:"recipientArmy,omitempty"`
	Path                 []models.TerritoryID `json:"path"`
	Reachable            bool                 `json:"reachable"`
	Reason               string               `json:"reason,omitempty"`
	Interceptions        []models.TerritoryID `json:"interceptions"`
	Distance             int                  `json:"distance,omitempty"`
	ReachableTerritories []models.TerritoryID `json:"reachableTerritories"`
}

// FindSupplyLine projects the supply assignment for an army without mutating
// the game. Army assignment uses the same network and source selection logic as
// resolveSupply; a selected source also exposes its own reachable zone. Like
// every ravitaillement projection, it assumes nothing moves before
// resolution: it reads the army and control as they are now, even though
// resolveSupply itself resolves on post-movement, post-combat positions
// (#208).
func FindSupplyLine(game *models.GameState, balance assetgen.Balance, territoryID models.TerritoryID) (SupplyLine, error) {
	ctx, err := supplyQueryContext(game, balance, territoryID, nil)
	if err != nil {
		return SupplyLine{}, err
	}

	army := ctx.startArmyAt(territoryID)
	if army == nil {
		return SupplyLine{}, fmt.Errorf("%w at %q", ErrSupplyLineNoArmy, territoryID)
	}
	return projectSupplyLine(ctx, territoryID, army), nil
}

// FindSupply resolves the display requested for a selected territory: an army
// line takes precedence, otherwise a controlled source exposes its reachable
// zone.
func FindSupply(game *models.GameState, balance assetgen.Balance, territoryID models.TerritoryID) (SupplyLine, error) {
	return FindSupplyWithIntents(game, balance, territoryID, nil)
}

// FindPlayerSupply is FindSupply for a player drafting the given special
// orders text. A draft that does not parse projects no card, as the turn
// submission would be rejected.
func FindPlayerSupply(
	game *models.GameState,
	balance assetgen.Balance,
	territoryID models.TerritoryID,
	playerID models.PlayerID,
	special string,
) (SupplyLine, error) {
	var deckOrders map[models.PlayerID][]models.DeckOrder
	if game != nil && playerID != "" && strings.TrimSpace(special) != "" {
		if parsed, parseErrors := orders.ParseDeckOrders(special, game); len(parseErrors) == 0 {
			deckOrders = map[models.PlayerID][]models.DeckOrder{playerID: parsed}
		}
	}
	return FindSupplyWithIntents(game, balance, territoryID, deckOrders)
}

// FindSupplyWithIntents is FindSupply projected with the deck cards the viewer
// intends to play this turn: their regional bonuses, and the calamities they
// cancel, change the projected rations like they will at resolution.
func FindSupplyWithIntents(
	game *models.GameState,
	balance assetgen.Balance,
	territoryID models.TerritoryID,
	deckOrders map[models.PlayerID][]models.DeckOrder,
) (SupplyLine, error) {
	ctx, err := supplyQueryContext(game, balance, territoryID, deckOrders)
	if err != nil {
		return SupplyLine{}, err
	}
	if army := ctx.startArmyAt(territoryID); army != nil {
		return projectSupplyLine(ctx, territoryID, army), nil
	}
	return projectSupplyZone(ctx, territoryID)
}

func projectSupplyLine(
	ctx *resolutionContext,
	territoryID models.TerritoryID,
	army *models.Army,
) SupplyLine {
	receivedRations := resolveRations(ctx)
	rations := ctx.supplyRations[territoryID]
	totalDemand := armyDemand(ctx, *army)
	demand := totalDemand - receivedRations[army.ID]
	line := SupplyLine{
		Kind:              SupplyLineKindArmy,
		Territory:         territoryID,
		ArmyOwner:         army.OwnerID,
		ArmySize:          army.Size,
		TerrainProduction: terrainRationProduction(ctx, territoryID),
		FamineRations:     rations.suppressed,
		BonusRations:      rations.bonus,
		LocalProduction:   rations.total(),
		Rations:           receivedRations[army.ID],
		TotalDemand:       totalDemand,
		Demand:            demand,
		Path:              []models.TerritoryID{},
		Reachable:         []models.TerritoryID{},
		Potential:         []models.TerritoryID{},
	}
	plan := newSupplyPlan(ctx, army.OwnerID)
	line.Reachable = sortedSupplyTerritories(plan.reachableFrom(territoryID))
	line.Potential = potentialSupplyZone(ctx, army.OwnerID, territoryID, false, line.Reachable)
	if demand <= 0 {
		line.SelfSupplied = true
		return line
	}

	candidates := plan.candidatesFor(territoryID)
	if len(candidates) == 0 {
		return line
	}
	nearest := plan.nearest(candidates)
	sourceID := nearest.territoryID
	line.Source = &sourceID
	line.Distance = nearest.distance
	line.Path = ctx.supplyRoute(sourceID, territoryID, army.OwnerID)
	if line.Path == nil {
		line.Path = []models.TerritoryID{}
	}
	return line
}

// FindSupplyZone projects the network reachable from a controlled castle or
// village selected without an army on its territory.
func FindSupplyZone(game *models.GameState, balance assetgen.Balance, territoryID models.TerritoryID) (SupplyLine, error) {
	ctx, err := supplyQueryContext(game, balance, territoryID, nil)
	if err != nil {
		return SupplyLine{}, err
	}

	return projectSupplyZone(ctx, territoryID)
}

// FindTransfer projects an action-turn transfer from the army at source to
// target: the path from the army to the target over the whole support graph,
// armies ignored, whether the target is a valid destination in range of the
// grids, and the cells of the path where an army of a third player would
// intercept the stock as the board stands now.
func FindTransfer(game *models.GameState, balance assetgen.Balance, sourceID, targetID models.TerritoryID) (TransferLine, error) {
	ctx, err := supplyQueryContext(game, balance, sourceID, nil)
	if err != nil {
		return TransferLine{}, err
	}
	if ctx.territoriesByID[targetID] == nil {
		return TransferLine{}, fmt.Errorf("%w %q", ErrSupplyLineUnknownTerritory, targetID)
	}
	army := ctx.startArmyAt(sourceID)
	if army == nil {
		return TransferLine{}, fmt.Errorf("%w at %q", ErrSupplyLineNoArmy, sourceID)
	}
	intent, reason, reach := ctx.assessTransfer(army.OwnerID, sourceID, targetID)
	line := TransferLine{
		Kind:                 SupplyLineKindTransfer,
		Source:               sourceID,
		Target:               targetID,
		ArmyOwner:            army.OwnerID,
		RecipientArmy:        intent.recipientArmyID,
		Path:                 []models.TerritoryID{},
		Interceptions:        []models.TerritoryID{},
		Reason:               reason,
		ReachableTerritories: sortedSupplyTerritories(reach),
	}
	path := ctx.transferRoute(sourceID, targetID, army.OwnerID)
	if path == nil {
		return line, nil
	}
	line.Path = path
	line.Distance = len(path) - 1
	line.Reachable = reason == ""
	line.Interceptions = ctx.interceptionCells(path, army.OwnerID, &intent)
	return line, nil
}

func projectSupplyZone(ctx *resolutionContext, territoryID models.TerritoryID) (SupplyLine, error) {
	ownerID, isSource := controlledSupplyOwner(ctx, territoryID)
	if !isSource {
		return SupplyLine{}, fmt.Errorf("%w at %q", ErrSupplyLineNoSource, territoryID)
	}
	sourceID := territoryID
	reachable := sortedSupplyTerritories(newSupplyPlan(ctx, ownerID).zoneOf(territoryID))
	return SupplyLine{
		Kind:         SupplyLineKindSource,
		Territory:    territoryID,
		ArmyOwner:    ownerID,
		Source:       &sourceID,
		Path:         []models.TerritoryID{},
		Reachable:    reachable,
		Potential:    potentialSupplyZone(ctx, ownerID, territoryID, true, reachable),
		SelfSupplied: false,
	}, nil
}

// supplyQueryContext prepares a resolution context on a copy of the game with
// the current season's calamities and the given deck cards applied, as they
// are before supply at resolution. Revolt cards are left out: their roll must
// not be revealed before the turn resolves, and they do not change rations.
// Justice cards are left out for the same reason: the execution of a liable
// target would show in the rations (a noble's dignity changes an army's
// demand) before the card is played.
func supplyQueryContext(
	game *models.GameState,
	balance assetgen.Balance,
	territoryID models.TerritoryID,
	deckOrders map[models.PlayerID][]models.DeckOrder,
) (*resolutionContext, error) {
	if game == nil {
		return nil, fmt.Errorf("engine: supply line: nil game state")
	}
	if game.Season == models.SeasonWinter {
		return nil, ErrSupplyLineWinter
	}
	if _, exists := game.TerritoryStates[territoryID]; !exists {
		return nil, fmt.Errorf("%w %q", ErrSupplyLineUnknownTerritory, territoryID)
	}
	if err := game.Validate(); err != nil {
		return nil, fmt.Errorf("engine: supply line: invalid game state: %w", err)
	}
	ctx := newResolutionContext(cloneGameState(game), balance)
	playable := make(map[models.PlayerID][]models.DeckOrder, len(deckOrders))
	for playerID, playerOrders := range deckOrders {
		for _, order := range playerOrders {
			if order.Type == models.DeckOrderTypePlay && order.Kind != models.CardKindRevolt && order.Kind != models.CardKindJustice {
				playable[playerID] = append(playable[playerID], order)
			}
		}
	}
	resolveDeckOrders(ctx, playable)
	resolveSeasonEffects(ctx)
	return ctx, nil
}

func controlledSupplyOwner(ctx *resolutionContext, territoryID models.TerritoryID) (models.PlayerID, bool) {
	controllerID, controlled := ctx.controllerAtStart(territoryID)
	if !controlled {
		return "", false
	}
	state := ctx.state.TerritoryStates[territoryID]
	if ctx.occupiedAgainstStartController(territoryID, ctx.startArmyAt(territoryID)) {
		// Occupied against its controller: unusable as a supply source by
		// either side (titres.md, economie.md#portée-de-ravitaillement).
		return "", false
	}
	if node, _ := ctx.gridNodeState(territoryID, controllerID, ctx.controllerAtStart); node {
		return controllerID, true
	}
	infrastructure := ctx.infrastructureAt(territoryID)
	if infrastructure != nil {
		switch infrastructure.Type {
		case models.InfraTypeCastle, models.InfraTypeVillage:
			return controllerID, true
		}
	}
	if state.Resources > 0 {
		return controllerID, true
	}
	return "", false
}

// potentialSupplyZone is the supply range of the grid territoryID belongs to
// (as a node when isNode, else as a cell in range of it) with every enemy army
// ignored: no cut splits the grid and no army stops the flux. A stock cell
// outside every grid covers its own range. The reachable cells are always
// part of it, so it stays a superset even for a stock cell the grids miss.
func potentialSupplyZone(ctx *resolutionContext, ownerID models.PlayerID, territoryID models.TerritoryID, isNode bool, reachable []models.TerritoryID) []models.TerritoryID {
	zone := make(map[models.TerritoryID]int)
	for _, id := range reachable {
		zone[id] = 0
	}
	nodeInGrid := false
	for _, grid := range ctx.buildGrids(ownerID, ctx.controllerNow, true) {
		isGridNode := isNode && slices.Contains(grid.nodes, territoryID)
		if isNode && !isGridNode {
			continue
		}
		coverage := ctx.rangeBFS(grid.nodes, nil)
		if _, inRange := coverage[territoryID]; isGridNode || (!isNode && inRange) {
			nodeInGrid = nodeInGrid || isGridNode
			mergeCoverage(zone, coverage)
		}
	}
	if isNode && !nodeInGrid {
		mergeCoverage(zone, ctx.rangeBFS([]models.TerritoryID{territoryID}, nil))
	}
	return sortedSupplyTerritories(zone)
}

func sortedSupplyTerritories(reachable map[models.TerritoryID]int) []models.TerritoryID {
	territories := make([]models.TerritoryID, 0, len(reachable))
	for territoryID := range reachable {
		territories = append(territories, territoryID)
	}
	sortTerritoryIDs(territories)
	return territories
}
