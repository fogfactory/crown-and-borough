package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/turn"
)

// AdminAction is one of the repairs the admin interface offers a game whose
// state a bug left short of what a house was owed.
type AdminAction string

const (
	// AdminAddTroops adds troops to a territory for a house.
	AdminAddTroops AdminAction = "add_troops"
	// AdminAddMill founds a mill on a controlled territory.
	AdminAddMill AdminAction = "add_mill"
	// AdminAddResources puts resources (R) in the stock of a territory.
	AdminAddResources AdminAction = "add_resources"
	// AdminDisableInvitation revokes the invitation codes of a game.
	AdminDisableInvitation AdminAction = "disable_invitation"
)

// repairsState reports whether the action changes the state of the game, as
// opposed to the invitation codes, which the game state does not hold.
func (action AdminAction) repairsState() bool {
	switch action {
	case AdminAddTroops, AdminAddMill, AdminAddResources:
		return true
	}
	return false
}

// AdminRequest is one repair. Territory is the territory code for the troop and
// mill actions, Player and Troops are those of the troop action. Nothing is
// written while DryRun is set: the result only previews the change.
type AdminRequest struct {
	Action    AdminAction        `json:"action"`
	Territory models.TerritoryID `json:"territory,omitempty"`
	Player    models.PlayerID    `json:"player,omitempty"`
	Troops    int                `json:"troops,omitempty"`
	// Resources is the amount of R the resources action adds.
	Resources int  `json:"resources,omitempty"`
	DryRun    bool `json:"dryRun"`
}

// AdminChange is one line of the diff of a repair: what a field of the game
// holds before and after.
type AdminChange struct {
	Subject string `json:"subject"`
	Field   string `json:"field"`
	Before  string `json:"before"`
	After   string `json:"after"`
}

// AdminResult is the outcome of a repair. Revision is the revision of the game
// once the repair is applied (the current one for a dry run, or for a repair
// that leaves the state alone).
type AdminResult struct {
	Action   AdminAction   `json:"action"`
	DryRun   bool          `json:"dryRun"`
	Applied  bool          `json:"applied"`
	Changes  []AdminChange `json:"changes"`
	Revision Revision      `json:"revision"`
}

// AdminLogEntry is the audit trail of an applied repair, kept in the game's
// adminLog and read by nobody but the maintainers.
type AdminLogEntry struct {
	At             time.Time          `json:"at"`
	ActorID        string             `json:"actorId"`
	ActorEmail     string             `json:"actorEmail,omitempty"`
	Action         AdminAction        `json:"action"`
	Territory      models.TerritoryID `json:"territory,omitempty"`
	Player         models.PlayerID    `json:"player,omitempty"`
	Troops         int                `json:"troops,omitempty"`
	Resources      int                `json:"resources,omitempty"`
	Changes        []AdminChange      `json:"changes"`
	RevisionBefore Revision           `json:"revisionBefore"`
	RevisionAfter  Revision           `json:"revisionAfter"`
}

// AdminGameStore is the optional repair extension of an online store; the API
// discovers it with a type assertion, like RevisionedGameStore.
type AdminGameStore interface {
	// Admin applies (or, with DryRun, previews) one repair of the game state.
	// Only an admin actor may call it, and a refused repair leaves the game
	// untouched.
	Admin(context.Context, Actor, GameID, AdminRequest) (AdminResult, error)
	// AdminDisableInvitations deactivates the invitation codes of a game, in
	// the lobby or started; with dryRun it only counts the active ones. The
	// game state is left alone.
	AdminDisableInvitations(ctx context.Context, actor Actor, id GameID, dryRun bool) (AdminResult, error)
	// AdminHouses lists the houses of a started game with their capital, so
	// the admin screen can point at a house or a capital without a member's
	// view of the game.
	AdminHouses(context.Context, Actor, GameID) ([]AdminHouse, error)
	// AdminGames lists the games in progress (started, not finished), most
	// recently updated first where the backend records it (by name otherwise),
	// for the admin screen's game picker.
	AdminGames(context.Context, Actor) ([]AdminGame, error)
}

// GameInvitationDisabler is implemented by the invitation stores that can
// revoke every code of a game without the caller knowing the code hashes.
type GameInvitationDisabler interface {
	// DisableGameInvitations deactivates the active codes of the game and
	// returns how many it deactivated; with apply false it only counts them.
	DisableGameInvitations(ctx context.Context, id GameID, apply bool) (int, error)
}

var (
	ErrNotAdmin                   = errors.New("store: actor is not an administrator")
	ErrInvalidAdminRequest        = errors.New("store: invalid admin request")
	ErrAdminUnknownTerritory      = errors.New("store: unknown territory")
	ErrAdminUnknownPlayer         = errors.New("store: unknown house")
	ErrAdminPlayerEliminated      = errors.New("store: the house is eliminated")
	ErrAdminTerritoryOccupied     = errors.New("store: the territory holds another house's army")
	ErrAdminTerritoryUncontrolled = errors.New("store: the territory is not controlled by any house")
	ErrAdminInfrastructurePresent = errors.New("store: the territory already holds an infrastructure")
	ErrAdminOrdersInvalidated     = errors.New("store: the change invalidates sealed orders of the turn")
)

// applyAdminChange applies a troop or mill repair to state, which the caller
// owns, and returns its diff. It performs the game rules of the repair only;
// the caller checks the lifecycle (playing, no resolution under way) and that
// the result still validates. On error state may be partly modified: apply it
// to a copy.
func applyAdminChange(state *models.GameState, request AdminRequest) ([]AdminChange, error) {
	if state == nil {
		return nil, ErrInvalidAdminRequest
	}
	switch request.Action {
	case AdminAddTroops:
		return addTroops(state, request)
	case AdminAddMill:
		return addMill(state, request)
	case AdminAddResources:
		return addResources(state, request)
	}
	return nil, ErrInvalidAdminRequest
}

func territoryKnown(state *models.GameState, id models.TerritoryID) bool {
	_, ok := state.TerritoryStates[id]
	return ok
}

func addTroops(state *models.GameState, request AdminRequest) ([]AdminChange, error) {
	territoryID := request.Territory
	if request.Troops < 1 {
		return nil, ErrInvalidAdminRequest
	}
	if !territoryKnown(state, territoryID) {
		return nil, ErrAdminUnknownTerritory
	}
	// Neutral troops belong to no house: they are always allowed, and a
	// neutral army never carries a chain.
	if request.Player != models.NeutralPlayerID {
		if !slices.ContainsFunc(state.Players, func(player models.Player) bool { return player.ID == request.Player }) {
			return nil, ErrAdminUnknownPlayer
		}
		if !engine.PlayerAlive(state, request.Player) {
			return nil, ErrAdminPlayerEliminated
		}
	}
	territoryState := state.TerritoryStates[territoryID]
	subject := "territory " + string(territoryID)
	if territoryState.Army != nil {
		for index := range state.Armies {
			army := &state.Armies[index]
			if army.ID != *territoryState.Army {
				continue
			}
			if army.OwnerID != request.Player {
				return nil, ErrAdminTerritoryOccupied
			}
			before := army.Size
			army.Size += request.Troops
			return []AdminChange{{Subject: subject + " army " + string(army.ID), Field: "size", Before: strconv.Itoa(before), After: strconv.Itoa(army.Size)}}, nil
		}
		// The territory points at an army that does not exist: Validate
		// would refuse the state anyway.
		return nil, ErrAdminTerritoryOccupied
	}
	armyID := models.ArmyID(fmt.Sprintf("A%d", state.NextArmyID))
	state.NextArmyID++
	state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: request.Player, TerritoryID: territoryID, Size: request.Troops})
	territoryState.Army = &armyID
	state.TerritoryStates[territoryID] = territoryState
	return []AdminChange{
		{Subject: subject, Field: "army", Before: "-", After: fmt.Sprintf("%s (%s, %d)", armyID, request.Player, request.Troops)},
		{Subject: "game", Field: "nextArmyId", Before: strconv.Itoa(state.NextArmyID - 1), After: strconv.Itoa(state.NextArmyID)},
	}, nil
}

func addResources(state *models.GameState, request AdminRequest) ([]AdminChange, error) {
	territoryID := request.Territory
	if request.Resources < 1 {
		return nil, ErrInvalidAdminRequest
	}
	if !territoryKnown(state, territoryID) {
		return nil, ErrAdminUnknownTerritory
	}
	if _, controlled := state.TerritoryController(territoryID); !controlled {
		return nil, ErrAdminTerritoryUncontrolled
	}
	territoryState := state.TerritoryStates[territoryID]
	before := territoryState.Resources
	territoryState.Resources += request.Resources
	state.TerritoryStates[territoryID] = territoryState
	return []AdminChange{{Subject: "territory " + string(territoryID), Field: "resources", Before: strconv.Itoa(before), After: strconv.Itoa(territoryState.Resources)}}, nil
}

func addMill(state *models.GameState, request AdminRequest) ([]AdminChange, error) {
	territoryID := request.Territory
	if !territoryKnown(state, territoryID) {
		return nil, ErrAdminUnknownTerritory
	}
	territoryState := state.TerritoryStates[territoryID]
	if territoryState.Infrastructures != nil {
		return nil, ErrAdminInfrastructurePresent
	}
	if _, controlled := state.TerritoryController(territoryID); !controlled {
		return nil, ErrAdminTerritoryUncontrolled
	}
	infrastructure := models.Infrastructure{
		ID:          engine.NextInfrastructureID(state.Infrastructures),
		Type:        models.InfraTypeMill,
		Level:       models.InfraTypeMill.MinLevel(),
		TerritoryID: territoryID,
	}
	state.Infrastructures = append(state.Infrastructures, infrastructure)
	territoryState.Infrastructures = &infrastructure.ID
	state.TerritoryStates[territoryID] = territoryState
	return []AdminChange{{
		Subject: "territory " + string(territoryID),
		Field:   "infrastructure",
		Before:  "-",
		After:   fmt.Sprintf("%s (mill, level %d)", infrastructure.ID, infrastructure.Level),
	}}, nil
}

// checkSealedOrders verifies that every sealed submission of the turn still
// resolves against state, the state a repair produced: a repair that would
// make the resolution fail on an order a player already sealed is refused.
func checkSealedOrders(state *models.GameState, balance assetgen.Balance, sealed map[models.PlayerID]engine.OrdersInput) error {
	for player, input := range sealed {
		if err := turn.ValidateSubmission(state, balance, input); err != nil {
			return fmt.Errorf("%w: house %s: %v", ErrAdminOrdersInvalidated, player, err)
		}
	}
	return nil
}

// AdminDisabledChange is the diff line of an invitation revocation.
func AdminDisabledChange(active int) AdminChange {
	return AdminChange{Subject: "invitation", Field: "active codes", Before: strconv.Itoa(active), After: "0"}
}

// ValidateAdminActor refuses anyone who is not an administrator.
func ValidateAdminActor(actor Actor) error {
	if !actor.Admin {
		return ErrNotAdmin
	}
	return nil
}

// Normalized is the request with its territory code written as the map writes
// it, so that the repair and its audit entry carry the same value.
func (request AdminRequest) Normalized() AdminRequest {
	request.Territory = models.TerritoryID(strings.ToUpper(strings.TrimSpace(string(request.Territory))))
	return request
}

// ValidateAdminRequest checks what does not depend on the game: the actor and
// the action, which must be a repair of the game state.
func ValidateAdminRequest(actor Actor, request AdminRequest) error {
	if err := ValidateAdminActor(actor); err != nil {
		return err
	}
	if !request.Action.repairsState() {
		return ErrInvalidAdminRequest
	}
	return nil
}

// CheckAdminRepairable refuses a game that cannot be repaired: a lobby has no
// state yet and a finished game is over.
func CheckAdminRepairable(phase Phase, status Status) error {
	if phase == PhaseLobby {
		return ErrGameNotStarted
	}
	if status == StatusFinished {
		return ErrGameFinished
	}
	return nil
}

// AdminSealedOrders loads the sealed orders of the current turn. It is only
// called when the repair needs them.
type AdminSealedOrders func() (map[models.PlayerID]engine.OrdersInput, error)

// PlanAdminRepair applies request to state, which the caller owns (a copy, as
// a refused repair may leave it partly modified), and returns the diff. It is
// the rule of a repair, shared by every store: the game rules of the action,
// the validity of the resulting state, and, for a repair that adds a unit or a
// building, that every order already sealed this turn still resolves. The
// stores only lock or run a transaction around it and persist the result.
func PlanAdminRepair(state *models.GameState, balance assetgen.Balance, request AdminRequest, sealed AdminSealedOrders) ([]AdminChange, error) {
	changes, err := applyAdminChange(state, request)
	if err != nil {
		return nil, err
	}
	if err := state.Validate(); err != nil {
		return nil, err
	}
	// More stock cannot invalidate a sealed order.
	if request.Action == AdminAddResources {
		return changes, nil
	}
	orders, err := sealed()
	if err != nil {
		return nil, err
	}
	if err := checkSealedOrders(state, balance, orders); err != nil {
		return nil, err
	}
	return changes, nil
}

// AdminHouse is a house of a game and the territory of its capital castle
// (empty once the house lost it).
type AdminHouse struct {
	Player models.PlayerID `json:"player"`
	Name   string          `json:"name"`
	// AccountName is the display name of the member holding the house; empty
	// for an incognito game or a house nobody holds.
	AccountName string             `json:"accountName,omitempty"`
	Color       string             `json:"color,omitempty"`
	Capital     models.TerritoryID `json:"capital,omitempty"`
}

// AdminHousesOf describes the houses of state.
func AdminHousesOf(state *models.GameState, slots []PlayerSlot) []AdminHouse {
	territories := make(map[models.InfraID]models.TerritoryID, len(state.Infrastructures))
	for _, infrastructure := range state.Infrastructures {
		territories[infrastructure.ID] = infrastructure.TerritoryID
	}
	colors := make(map[models.PlayerID]string, len(slots))
	accounts := make(map[models.PlayerID]string, len(slots))
	for _, slot := range slots {
		colors[slot.ID] = slot.Color
		accounts[slot.ID] = slot.AccountName
	}
	houses := make([]AdminHouse, 0, len(state.Players))
	for _, player := range state.Players {
		house := AdminHouse{Player: player.ID, Name: player.Name, Color: colors[player.ID], AccountName: accounts[player.ID]}
		if player.CapitalCastleID != nil {
			house.Capital = territories[*player.CapitalCastleID]
		}
		houses = append(houses, house)
	}
	return houses
}

// AdminGame is a game in progress, as the admin screen's game picker lists it.
type AdminGame struct {
	ID        GameID        `json:"id"`
	Name      string        `json:"name"`
	Turn      int           `json:"turn"`
	Season    models.Season `json:"season"`
	Players   []string      `json:"players"`
	UpdatedAt time.Time     `json:"updatedAt"`
}

// AdminGameOf describes a game in progress for the admin game picker.
func AdminGameOf(id GameID, name string, turn int, season models.Season, slots []PlayerSlot, updatedAt time.Time) AdminGame {
	names := make([]string, len(slots))
	for index, slot := range slots {
		names[index] = slot.Name
	}
	return AdminGame{ID: id, Name: name, Turn: turn, Season: season, Players: names, UpdatedAt: updatedAt}
}
