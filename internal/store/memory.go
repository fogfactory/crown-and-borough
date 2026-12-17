package store

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/engine/mapgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/rhythm"
	"github.com/fogfactory/crown-and-borough/internal/turn"
)

type IDGenerator func() (GameID, error)

type MemoryStoreOptions struct {
	PrivacyTracker   PrivacyTracker
	IDGenerator      IDGenerator
	ProfileStore     ProfileStore
	InvitationStore  InvitationStore
	StrictMembership bool
	// Now is the clock of the store (time.Now when nil); tests inject theirs.
	Now func() time.Time
}

type MemoryStore struct {
	indexMu sync.RWMutex
	idMu    sync.Mutex
	games   map[GameID]*memoryGame

	balance     assetgen.Balance
	assets      assetgen.Assets
	options     MemoryStoreOptions
	profiles    ProfileStore
	invitations InvitationStore
}

type memoryGame struct {
	mu sync.RWMutex

	id          GameID
	name        string
	seed        string
	status      Status
	phase       Phase
	winner      *models.PlayerID
	players     []PlayerSlot
	mapData     mapgen.MapData
	state       *models.GameState
	submissions map[models.PlayerID]engine.OrdersInput
	// drafts are the unsealed orders of the current turn; a house is in
	// submissions or in drafts, never both.
	drafts           map[models.PlayerID]engine.OrdersInput
	reports          []ReportRecord
	revision         Revision
	createdBy        string
	spectatorUID     string
	strictMembership bool
	incognito        bool
	// yearCount and fixedSeed are kept for the lobby, which has no state yet;
	// fixedSeed is the seed the creator imposed (empty: the vote decides).
	yearCount int
	fixedSeed string
	// lobby holds what each member prepared before the game started, by uid.
	lobby    map[string]LobbyEntry
	joinedAt map[models.PlayerID]time.Time
	// awaitingCreator: the creator, seated from the creation, has not confirmed
	// their house name and vote yet (see GameSnapshot.AwaitingCreator).
	awaitingCreator bool
	// adminLog is the audit trail of the applied admin repairs.
	adminLog []AdminLogEntry
	// rhythm is the optional pace of the game; deadline is when the current
	// turn resolves by itself (nil without a rhythm or once finished);
	// startedAt anchors the daily slots.
	rhythm    *rhythm.Rhythm
	deadline  *time.Time
	startedAt time.Time
}

var (
	_ DueResolver         = (*MemoryStore)(nil)
	_ InvitationGameStore = (*MemoryStore)(nil)
	_ LobbyStore          = (*MemoryStore)(nil)
	_ AdminGameStore      = (*MemoryStore)(nil)
)

func NewMemoryStore(balance assetgen.Balance, assets assetgen.Assets) *MemoryStore {
	return NewMemoryStoreWithOptions(balance, assets, MemoryStoreOptions{})
}

func NewMemoryStoreWithOptions(balance assetgen.Balance, assets assetgen.Assets, options MemoryStoreOptions) *MemoryStore {
	if options.IDGenerator == nil {
		options.IDGenerator = newUUIDv4
	}
	if options.PrivacyTracker == nil {
		options.PrivacyTracker = trackOwnerChainKnowledge
	}
	if options.ProfileStore == nil {
		options.ProfileStore = NewMemoryProfileStore()
	}
	if options.InvitationStore == nil {
		options.InvitationStore = NewMemoryInvitationStore()
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	return &MemoryStore{
		games:       make(map[GameID]*memoryGame),
		balance:     balance,
		assets:      assets,
		options:     options,
		profiles:    options.ProfileStore,
		invitations: options.InvitationStore,
	}
}

// trackOwnerChainKnowledge is a conservative default for callers that use the
// store without the richer API privacy tracker. The API server injects
// TrackTurnPrivacy, which additionally handles hostages, replacement history,
// and combat audiences.
func trackOwnerChainKnowledge(_ *models.GameState, after *models.GameState, _ engine.OrdersInput, _ engine.TurnReport) {
	if after == nil {
		return
	}
	if after.Privacy == nil {
		after.Privacy = &models.PrivacyMeta{}
	}
	if after.Privacy.ChainKnowledge == nil {
		after.Privacy.ChainKnowledge = make(map[models.PlayerID]map[models.ChainID]models.ChainSnapshot)
	}
	armies := make(map[models.ArmyID]models.Army, len(after.Armies))
	for _, army := range after.Armies {
		armies[army.ID] = army
	}
	nobles := make(map[models.NobleID]models.Noble, len(after.Nobles))
	for _, noble := range after.Nobles {
		nobles[noble.ID] = noble
	}
	for _, chain := range after.Chains {
		army, armyOK := armies[chain.ArmyID]
		noble, nobleOK := nobles[chain.NobleID]
		if !armyOK || !nobleOK {
			continue
		}
		orders, err := cloneJSON(chain.Orders)
		if err != nil {
			continue
		}
		snapshot := models.ChainSnapshot{
			ID:           chain.ID,
			NobleID:      chain.NobleID,
			ArmyID:       chain.ArmyID,
			Orders:       orders,
			CurrentIndex: chain.CurrentIndex,
			CapturedTurn: after.Turn,
		}
		for _, playerID := range []models.PlayerID{army.OwnerID, noble.OwnerID} {
			if playerID == "" {
				continue
			}
			if after.Privacy.ChainKnowledge[playerID] == nil {
				after.Privacy.ChainKnowledge[playerID] = make(map[models.ChainID]models.ChainSnapshot)
			}
			after.Privacy.ChainKnowledge[playerID][chain.ID] = snapshot
		}
	}
}

// now is the store's clock, in UTC.
func (s *MemoryStore) now() time.Time {
	return s.options.Now().UTC()
}

func (s *MemoryStore) Create(_ context.Context, actor Actor, request CreateRequest) (GameSnapshot, error) {
	var gameRhythm *rhythm.Rhythm
	if request.Rhythm != nil {
		if err := request.Rhythm.Validate(); err != nil {
			return GameSnapshot{}, err
		}
		copied := *request.Rhythm
		gameRhythm = &copied
	}
	if request.Incognito {
		// Houses start under the engine placeholders; the players name them.
		blanked := make([]engine.PlayerInit, len(request.Players))
		copy(blanked, request.Players)
		for index := range blanked {
			blanked[index].Name = ""
		}
		request.Players = blanked
	}
	players, err := normalizePlayers(request.Players)
	if err != nil {
		return GameSnapshot{}, err
	}
	yearCount, err := normalizeYearCount(request.YearCount)
	if err != nil {
		return GameSnapshot{}, err
	}
	s.idMu.Lock()
	id, err := s.options.IDGenerator()
	s.idMu.Unlock()
	if err != nil {
		return GameSnapshot{}, fmt.Errorf("store: generate game id: %w", err)
	}
	if id == "" {
		return GameSnapshot{}, fmt.Errorf("store: generated empty game id")
	}
	seed := strings.TrimSpace(request.Seed)
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = "Crown & Borough"
	}
	strictMembership := s.options.StrictMembership || request.StrictMembership

	// An online (strict membership) game starts in a lobby: its board is built
	// when the last slot is taken. The local hotseat builds it at once.
	var (
		state   *models.GameState
		mapData mapgen.MapData
		roster  []models.Player
		phase   = PhaseStarted
	)
	if strictMembership {
		phase = PhaseLobby
		roster = make([]models.Player, len(players))
		for index, init := range players {
			roster[index] = engine.SeatPlayer(index, init)
		}
	} else {
		if seed == "" {
			seed = string(id)
		}
		mapData, err = engine.GenerateMap(seed, len(players), s.assets)
		if err != nil {
			return GameSnapshot{}, err
		}
		state, err = engine.CreateGameFromMap(seed, mapData, players, yearCount, s.balance, s.assets)
		if err != nil {
			return GameSnapshot{}, err
		}
		roster = state.Players
	}

	actorID := strings.TrimSpace(actor.ID)
	if actorID == "" {
		actorID = string(roster[0].ID)
	}
	slots := make([]PlayerSlot, len(roster))
	joinedAt := make(map[models.PlayerID]time.Time, len(roster))
	now := s.now()
	for index, player := range roster {
		slotActorID := ""
		if !strictMembership {
			slotActorID = string(player.ID)
			if index == 0 && !request.Spectate {
				slotActorID = actorID
			} else if slotActorID == actorID {
				// The creator owns the first slot. Avoid assigning the same actor to
				// a later development slot when the creator ID happens to be P2, P3,
				// and so on.
				slotActorID = "slot:" + string(player.ID)
			}
		} else if index == 0 && !request.Spectate {
			slotActorID = actorID
		}
		if slotActorID != "" && !strings.HasPrefix(slotActorID, "slot:") {
			joinedAt[player.ID] = now
		}
		slots[index] = PlayerSlot{
			ID:      player.ID,
			Name:    player.Name,
			ActorID: slotActorID,
		}
		if phase == PhaseStarted {
			slots[index].Color = player.Color
		}
	}

	game := &memoryGame{
		id:               id,
		name:             name,
		seed:             seed,
		status:           StatusPlaying,
		phase:            phase,
		players:          slots,
		mapData:          mapData,
		state:            state,
		submissions:      make(map[models.PlayerID]engine.OrdersInput),
		revision:         1,
		createdBy:        actorID,
		spectatorUID:     spectatorUID(actorID, request.Spectate),
		joinedAt:         joinedAt,
		strictMembership: strictMembership,
		incognito:        request.Incognito,
		yearCount:        yearCount,
		rhythm:           gameRhythm,
	}
	if phase == PhaseStarted {
		game.startedAt = now
		if game.deadline, err = FirstDeadline(gameRhythm, now); err != nil {
			return GameSnapshot{}, err
		}
	}
	if strictMembership {
		game.fixedSeed = seed
		game.seed = ""
		game.lobby = make(map[string]LobbyEntry)
		game.awaitingCreator = !request.Spectate
	}

	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	if _, exists := s.games[id]; exists {
		return GameSnapshot{}, fmt.Errorf("store: generated duplicate game id %q", id)
	}
	s.games[id] = game
	return s.snapshotLocked(game, actor)
}

func (s *MemoryStore) CreateWithInvitation(ctx context.Context, actor Actor, request CreateRequest) (GameCreation, error) {
	snapshot, err := s.Create(ctx, actor, request)
	if err != nil {
		return GameCreation{}, err
	}
	invitation, err := s.CreateInvitation(ctx, actor, snapshot.ID)
	if err != nil {
		s.indexMu.Lock()
		delete(s.games, snapshot.ID)
		s.indexMu.Unlock()
		return GameCreation{}, err
	}
	return GameCreation{Snapshot: snapshot, Invitation: invitation}, nil
}

func (s *MemoryStore) GetProfile(ctx context.Context, uid string) (PlayerProfile, error) {
	return s.profiles.GetProfile(ctx, uid)
}

func (s *MemoryStore) EnsureProfile(ctx context.Context, actor Actor) (PlayerProfile, error) {
	return s.profiles.EnsureProfile(ctx, actor)
}

func (s *MemoryStore) UpdateNotifications(ctx context.Context, uid string, update NotificationsUpdate) (PlayerProfile, error) {
	return s.profiles.UpdateNotifications(ctx, uid, update)
}

func (s *MemoryStore) UpdateReleaseNotes(ctx context.Context, uid string, update ReleaseNotesUpdate) (PlayerProfile, error) {
	return s.profiles.UpdateReleaseNotes(ctx, uid, update)
}

// UpdateProfile records the new display name as the account name of the
// member's houses, outside incognito games. It never renames a house: the
// house name is the member's own choice, per game.
func (s *MemoryStore) UpdateProfile(ctx context.Context, uid, displayName string) (PlayerProfile, error) {
	profile, err := s.profiles.UpdateProfile(ctx, uid, displayName)
	if err != nil {
		return PlayerProfile{}, err
	}
	uid = strings.TrimSpace(uid)
	s.indexMu.RLock()
	games := make([]*memoryGame, 0, len(s.games))
	for _, game := range s.games {
		games = append(games, game)
	}
	s.indexMu.RUnlock()
	for _, game := range games {
		game.mu.Lock()
		// An incognito game never recorded an account name: nothing to refresh.
		for index := range game.players {
			if game.players[index].ActorID == uid && game.players[index].AccountName != "" {
				game.players[index].AccountName = profile.DisplayName
			}
		}
		game.mu.Unlock()
	}
	return profile, nil
}

func (s *MemoryStore) ListMemberships(_ context.Context, id GameID) ([]Membership, error) {
	game, err := s.game(id)
	if err != nil {
		return nil, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	memberships := make([]Membership, 0, len(game.players))
	for _, player := range game.players {
		if !player.Assigned() {
			continue
		}
		joinedAt := game.joinedAt[player.ID]
		memberships = append(memberships, Membership{GameID: id, UID: player.ActorID, PlayerID: player.ID, JoinedAt: joinedAt})
	}
	if game.spectatorUID != "" {
		memberships = append(memberships, Membership{GameID: id, UID: game.spectatorUID, Spectator: true})
	}
	return memberships, nil
}

func (s *MemoryStore) ListActorMemberships(_ context.Context, uid string) ([]Membership, error) {
	uid = strings.TrimSpace(uid)
	s.indexMu.RLock()
	games := make([]*memoryGame, 0, len(s.games))
	for _, game := range s.games {
		games = append(games, game)
	}
	s.indexMu.RUnlock()
	result := make([]Membership, 0)
	for _, game := range games {
		game.mu.RLock()
		if game.spectatorUID == uid {
			result = append(result, Membership{GameID: game.id, UID: uid, Spectator: true})
		}
		for _, player := range game.players {
			if !player.Assigned() || player.ActorID != uid {
				continue
			}
			result = append(result, Membership{GameID: game.id, UID: uid, PlayerID: player.ID, JoinedAt: game.joinedAt[player.ID]})
		}
		game.mu.RUnlock()
	}
	slices.SortFunc(result, func(left, right Membership) int {
		return strings.Compare(string(left.GameID), string(right.GameID))
	})
	return result, nil
}

func (s *MemoryStore) CreateInvitation(ctx context.Context, actor Actor, id GameID) (InvitationSecret, error) {
	game, err := s.game(id)
	if err != nil {
		return InvitationSecret{}, err
	}
	game.mu.RLock()
	createdBy := game.createdBy
	hasFreeSlot := !SlotsFilled(game.players)
	game.mu.RUnlock()
	if strings.TrimSpace(actor.ID) == "" || strings.TrimSpace(actor.ID) != createdBy {
		return InvitationSecret{}, ErrNotCreator
	}
	if game.strictMembership && !hasFreeSlot {
		return InvitationSecret{}, ErrGameFull
	}
	return s.invitations.CreateInvitation(ctx, id, createdBy)
}

// Join takes the first free slot of a game with a live invitation code. In a
// lobby the joiner's entry (house name, seed ranking) is validated and kept,
// and the last join starts the game.
func (s *MemoryStore) Join(ctx context.Context, actor Actor, id GameID, code string, options JoinOptions) (JoinResult, error) {
	if err := contextError(ctx); err != nil {
		return JoinResult{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return JoinResult{}, err
	}
	actorID := strings.TrimSpace(actor.ID)
	if actorID == "" {
		return JoinResult{}, ErrNotMember
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	if game.spectatorForActorLocked(actor) {
		return JoinResult{}, ErrSpectator
	}
	if playerID, ok := game.playerForActorLocked(actor); ok {
		snapshot, snapshotErr := s.snapshotLocked(game, actor)
		if snapshotErr != nil {
			return JoinResult{}, snapshotErr
		}
		return JoinResult{Snapshot: snapshot, Player: playerSlotForID(game.players, playerID), Joined: false}, nil
	}
	if err := s.checkInvitation(ctx, id, code); err != nil {
		return JoinResult{}, err
	}
	if game.status == StatusFinished {
		return JoinResult{}, ErrGameFinished
	}
	// A started game with a free slot is a development game (see
	// MemoryStoreOptions.StrictMembership): the slot is simply claimed.
	var step JoinStep
	seat := slices.IndexFunc(game.players, func(player PlayerSlot) bool { return !player.Assigned() })
	if !game.started() {
		if step, err = PlanJoin(game.players, actorID, options, OtherHouseNames(PendingHouseNames(game.lobby), ""), s.balance.SeedCandidateCount(), game.awaitingCreator); err != nil {
			return JoinResult{}, err
		}
		seat = step.Seat
	} else if seat < 0 {
		return JoinResult{}, ErrGameFull
	}
	previous := slices.Clone(game.players)
	game.players[seat].ActorID = actorID
	slotID := game.players[seat].ID
	if step.Entry != nil {
		game.lobby[actorID] = *step.Entry
	}
	if game.joinedAt == nil {
		game.joinedAt = make(map[models.PlayerID]time.Time)
	}
	game.joinedAt[slotID] = s.now()
	if step.Final {
		if err := s.startLocked(ctx, game); err != nil {
			game.players = previous
			delete(game.joinedAt, slotID)
			delete(game.lobby, actorID)
			return JoinResult{}, err
		}
	}
	game.revision++
	snapshot, err := s.snapshotLocked(game, actor)
	if err != nil {
		return JoinResult{}, err
	}
	slot := playerSlotForID(game.players, slotID)
	if playerID, ok := game.playerForActorLocked(actor); ok {
		slot = playerSlotForID(game.players, playerID)
	}
	return JoinResult{Snapshot: snapshot, Player: slot, Joined: true, Started: step.Final}, nil
}

// JoinPreview describes a game to a member or to the holder of its
// invitation code.
func (s *MemoryStore) JoinPreview(ctx context.Context, actor Actor, id GameID, code string) (JoinPreview, error) {
	game, err := s.game(id)
	if err != nil {
		return JoinPreview{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	member := game.viewerForActorLocked(actor)
	if !member {
		if err := s.checkInvitation(ctx, id, code); err != nil {
			return JoinPreview{}, err
		}
	}
	preview := JoinPreview{
		ID:        id,
		Name:      game.name,
		Players:   len(game.players),
		Incognito: game.incognito,
		Started:   game.started(),
		Member:    member,
		Rhythm:    cloneRhythm(game.rhythm),
	}
	preview.Seated = SeatedCount(game.players)
	if !game.started() && game.fixedSeed == "" {
		preview.SeedCandidates = SeedCandidates(id, s.balance.SeedCandidateCount(), s.assets)
	}
	return preview, nil
}

// checkInvitation accepts a live invitation code of the game.
func (s *MemoryStore) checkInvitation(ctx context.Context, id GameID, code string) error {
	invitation, err := s.invitations.LookupInvitation(ctx, code)
	if err != nil {
		return err
	}
	if invitation.GameID != id {
		return ErrInvalidInvitation
	}
	return nil
}

// startLocked closes the lobby: it resolves the seed, seats the members and
// builds the map and the state. The game is left untouched on failure.
func (s *MemoryStore) startLocked(ctx context.Context, game *memoryGame) error {
	displayNames := make(map[string]string, len(game.players))
	for _, slot := range game.players {
		if profile, err := s.profiles.GetProfile(ctx, slot.ActorID); err == nil {
			displayNames[slot.ActorID] = profile.DisplayName
		}
	}
	plan, err := PlanStart(StartInput{
		GameID:       game.id,
		FixedSeed:    game.fixedSeed,
		Incognito:    game.incognito,
		YearCount:    game.yearCount,
		Slots:        game.players,
		Entries:      game.lobby,
		DisplayNames: displayNames,
		Balance:      s.balance,
		Assets:       s.assets,
	})
	if err != nil {
		return err
	}
	// joinedAt follows the members through the draw.
	joinedByActor := make(map[string]time.Time, len(game.players))
	for _, slot := range game.players {
		joinedByActor[slot.ActorID] = game.joinedAt[slot.ID]
	}
	for _, slot := range plan.Slots {
		game.joinedAt[slot.ID] = joinedByActor[slot.ActorID]
	}
	startedAt := s.now()
	deadline, err := FirstDeadline(game.rhythm, startedAt)
	if err != nil {
		return err
	}
	game.players = plan.Slots
	game.seed = plan.Seed
	game.state = plan.State
	game.mapData = plan.Map
	game.phase = PhaseStarted
	game.lobby = nil
	game.startedAt, game.deadline = startedAt, deadline
	return nil
}

// engagedLocked reports whether the turn deadline has passed: the automatic
// resolution is engaged and orders can no longer change.
func (game *memoryGame) engagedLocked(now time.Time) bool {
	return DeadlinePassed(game.deadline, now)
}

// ConfirmLobby is the creator's confirmation that their house name and vote
// are final: the game starts once every slot is taken.
func (s *MemoryStore) ConfirmLobby(ctx context.Context, actor Actor, id GameID) (JoinResult, error) {
	if err := contextError(ctx); err != nil {
		return JoinResult{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return JoinResult{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	playerID, ok := game.playerForActorLocked(actor)
	if !ok {
		return JoinResult{}, ErrNotMember
	}
	if strings.TrimSpace(actor.ID) != game.createdBy {
		return JoinResult{}, ErrNotCreator
	}
	if game.started() {
		return JoinResult{}, ErrGameStarted
	}
	started := false
	if game.awaitingCreator {
		game.awaitingCreator = false
		if SlotsFilled(game.players) {
			previous := game.players
			if err := s.startLocked(ctx, game); err != nil {
				game.players, game.awaitingCreator = previous, true
				return JoinResult{}, err
			}
			started = true
		}
		game.revision++
	}
	snapshot, err := s.snapshotLocked(game, actor)
	if err != nil {
		return JoinResult{}, err
	}
	if started {
		playerID, _ = game.playerForActorLocked(actor)
	}
	return JoinResult{Snapshot: snapshot, Player: playerSlotForID(game.players, playerID), Started: started}, nil
}

// RenameHouse names the actor's house. In the lobby it records the name the
// house takes when the game starts; once started it renames the house, until
// the house submits its first orders.
func (s *MemoryStore) RenameHouse(ctx context.Context, actor Actor, id GameID, name string) (RenameResult, error) {
	if err := contextError(ctx); err != nil {
		return RenameResult{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return RenameResult{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	playerID, ok := game.playerForActorLocked(actor)
	if !ok {
		return RenameResult{}, ErrNotMember
	}
	if !game.started() {
		uid := strings.TrimSpace(actor.ID)
		normalized, err := ValidatePendingHouseName(name, OtherHouseNames(PendingHouseNames(game.lobby), uid))
		if err != nil {
			return RenameResult{}, err
		}
		entry := game.lobby[uid]
		entry.HouseName = normalized
		game.lobby[uid] = entry
		snapshot, err := s.snapshotLocked(game, actor)
		if err != nil {
			return RenameResult{}, err
		}
		return RenameResult{Snapshot: snapshot, Player: playerSlotForID(game.players, playerID), PreviousName: normalized}, nil
	}
	normalized, err := ValidateHouseRename(game.players, playerID, name)
	if err != nil {
		return RenameResult{}, err
	}
	previous := playerSlotForID(game.players, playerID).Name
	if normalized != previous {
		for index := range game.players {
			if game.players[index].ID == playerID {
				game.players[index].Name = normalized
			}
		}
		for index := range game.state.Players {
			if game.state.Players[index].ID == playerID {
				game.state.Players[index].Name = normalized
			}
		}
		game.revision++
	}
	snapshot, err := s.snapshotLocked(game, actor)
	if err != nil {
		return RenameResult{}, err
	}
	return RenameResult{Snapshot: snapshot, Player: playerSlotForID(game.players, playerID), PreviousName: previous}, nil
}

// updateLobbyEntry is the edit shared by the lobby changes of a member's private
// entry (the seed vote, the arms preferences): the actor must be a member of a
// game whose lobby is open; change validates and edits their entry.
func (s *MemoryStore) updateLobbyEntry(ctx context.Context, actor Actor, id GameID, change func(*LobbyEntry) error) (GameSnapshot, error) {
	if err := contextError(ctx); err != nil {
		return GameSnapshot{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return GameSnapshot{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	if _, ok := game.playerForActorLocked(actor); !ok {
		return GameSnapshot{}, ErrNotMember
	}
	if game.started() {
		return GameSnapshot{}, ErrGameStarted
	}
	uid := strings.TrimSpace(actor.ID)
	entry := game.lobby[uid]
	if err := change(&entry); err != nil {
		return GameSnapshot{}, err
	}
	game.lobby[uid] = entry
	return s.snapshotLocked(game, actor)
}

// SetSeedVote records the actor's ranking of the candidate seeds while the
// lobby is open; an empty ranking withdraws the vote.
func (s *MemoryStore) SetSeedVote(ctx context.Context, actor Actor, id GameID, ranking []int) (GameSnapshot, error) {
	return s.updateLobbyEntry(ctx, actor, id, func(entry *LobbyEntry) error {
		return entry.SetSeedVote(ranking, s.balance.SeedCandidateCount())
	})
}

// SetArmsPreferences records the actor's arms preferences while the lobby is
// open; empty preferences withdraw them.
func (s *MemoryStore) SetArmsPreferences(ctx context.Context, actor Actor, id GameID, preferences ArmsPreferences) (GameSnapshot, error) {
	return s.updateLobbyEntry(ctx, actor, id, func(entry *LobbyEntry) error {
		return entry.SetArms(preferences)
	})
}

// SeedCandidateMap generates the map of candidate seed index for a game of
// the given player count.
func (s *MemoryStore) SeedCandidateMap(id GameID, players, index int) (CandidateMap, error) {
	return GenerateCandidateMap(id, index, players, s.balance, s.assets)
}

func playerSlotForID(players []PlayerSlot, id models.PlayerID) PlayerSlot {
	if index := slotIndex(players, id); index >= 0 {
		return players[index]
	}
	return PlayerSlot{ID: id}
}

func slotIndex(players []PlayerSlot, id models.PlayerID) int {
	return slices.IndexFunc(players, func(player PlayerSlot) bool { return player.ID == id })
}

func (s *MemoryStore) List(_ context.Context, actor Actor) ([]GameSnapshot, error) {
	s.indexMu.RLock()
	games := make([]*memoryGame, 0, len(s.games))
	for _, game := range s.games {
		games = append(games, game)
	}
	s.indexMu.RUnlock()

	result := make([]GameSnapshot, 0, len(games))
	for _, game := range games {
		game.mu.RLock()
		if !game.viewerForActorLocked(actor) {
			game.mu.RUnlock()
			continue
		}
		snapshot, err := s.snapshotLocked(game, actor)
		game.mu.RUnlock()
		if err != nil {
			return nil, err
		}
		result = append(result, snapshot)
	}
	// UUIDs are random, so sort explicitly to keep list responses stable.
	sortSnapshots(result)
	return result, nil
}

func (s *MemoryStore) Get(_ context.Context, actor Actor, id GameID) (GameSnapshot, error) {
	game, err := s.game(id)
	if err != nil {
		return GameSnapshot{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if !game.viewerForActorLocked(actor) {
		return GameSnapshot{}, ErrNotMember
	}
	return s.snapshotLocked(game, actor)
}

func (s *MemoryStore) Map(_ context.Context, actor Actor, id GameID) (mapgen.MapData, error) {
	game, err := s.game(id)
	if err != nil {
		return mapgen.MapData{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if !game.viewerForActorLocked(actor) {
		return mapgen.MapData{}, ErrNotMember
	}
	if err := game.requireStartedLocked(); err != nil {
		return mapgen.MapData{}, err
	}
	return cloneMap(game.mapData), nil
}

// State is Get for the projections of the game: an incognito game keeps its
// placement secret until every slot is taken.
func (s *MemoryStore) State(ctx context.Context, actor Actor, id GameID) (GameSnapshot, error) {
	snapshot, err := s.Get(ctx, actor, id)
	if err != nil {
		return GameSnapshot{}, err
	}
	if !snapshot.Started() {
		return GameSnapshot{}, ErrGameNotStarted
	}
	return snapshot, nil
}

func (s *MemoryStore) Supply(_ context.Context, actor Actor, id GameID, territoryID models.TerritoryID, special string) (engine.SupplyLine, error) {
	game, err := s.game(id)
	if err != nil {
		return engine.SupplyLine{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if !game.viewerForActorLocked(actor) {
		return engine.SupplyLine{}, ErrNotMember
	}
	if err := game.requireStartedLocked(); err != nil {
		return engine.SupplyLine{}, err
	}
	playerID, _ := game.playerForActorLocked(actor)
	return engine.FindPlayerSupply(game.state, s.balance, territoryID, playerID, special)
}

func (s *MemoryStore) TransferSupply(_ context.Context, actor Actor, id GameID, sourceID, targetID models.TerritoryID) (engine.TransferLine, error) {
	game, err := s.game(id)
	if err != nil {
		return engine.TransferLine{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if !game.viewerForActorLocked(actor) {
		return engine.TransferLine{}, ErrNotMember
	}
	if err := game.requireStartedLocked(); err != nil {
		return engine.TransferLine{}, err
	}
	return engine.FindTransfer(game.state, s.balance, sourceID, targetID)
}

func (s *MemoryStore) Submit(_ context.Context, actor Actor, id GameID, request SubmitRequest) (SubmitResult, error) {
	game, err := s.game(id)
	if err != nil {
		return SubmitResult{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	playerID, ok := game.playerForActorLocked(actor)
	if !ok {
		return SubmitResult{}, ErrNotMember
	}
	if request.Force && strings.TrimSpace(game.createdBy) != strings.TrimSpace(actor.ID) {
		return SubmitResult{}, ErrNotCreator
	}
	if err := game.requireStartedLocked(); err != nil {
		return SubmitResult{}, err
	}
	return s.submitLocked(game, actor, playerID, request)
}

func (s *MemoryStore) Resolve(ctx context.Context, actor Actor, id GameID) (SubmitResult, error) {
	return s.ResolveAt(ctx, actor, id, 0)
}

func (s *MemoryStore) ResolveAt(_ context.Context, actor Actor, id GameID, expected Revision) (SubmitResult, error) {
	game, err := s.game(id)
	if err != nil {
		return SubmitResult{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	playerID, ok := game.playerForActorLocked(actor)
	if !ok && !game.spectatorForActorLocked(actor) {
		return SubmitResult{}, ErrNotMember
	}
	if strings.TrimSpace(game.createdBy) != strings.TrimSpace(actor.ID) {
		return SubmitResult{}, ErrNotCreator
	}
	if err := game.requireStartedLocked(); err != nil {
		return SubmitResult{}, err
	}
	if game.status == StatusFinished {
		return SubmitResult{}, ErrGameFinished
	}
	if expected != 0 && expected != game.revision {
		return SubmitResult{}, ErrRevisionConflict
	}
	return s.resolveLocked(game, actor, playerID, true, false, s.now())
}

// ResolveDue resolves every started game whose deadline is at or before now.
func (s *MemoryStore) ResolveDue(ctx context.Context, now time.Time) ([]SubmitResult, error) {
	now = now.UTC()
	s.indexMu.RLock()
	candidates := make([]*memoryGame, 0, len(s.games))
	for _, game := range s.games {
		candidates = append(candidates, game)
	}
	s.indexMu.RUnlock()
	var (
		results []SubmitResult
		errs    []error
	)
	for _, game := range candidates {
		if err := contextError(ctx); err != nil {
			errs = append(errs, err)
			break
		}
		result, resolved, err := s.resolveDueGame(game, now)
		if err != nil {
			errs = append(errs, fmt.Errorf("resolve due game %s: %w", game.id, err))
			continue
		}
		if resolved {
			results = append(results, result)
		}
	}
	return results, errors.Join(errs...)
}

// resolveDueGame resolves game when its deadline has passed. The check is made
// under the game lock, so a game resolved meanwhile (its deadline moved on) is
// left alone.
func (s *MemoryStore) resolveDueGame(game *memoryGame, now time.Time) (SubmitResult, bool, error) {
	game.mu.Lock()
	defer game.mu.Unlock()
	if !game.started() || game.status == StatusFinished || !game.engagedLocked(now) {
		return SubmitResult{}, false, nil
	}
	result, err := s.resolveLocked(game, Actor{}, "", true, true, now)
	if err != nil {
		return SubmitResult{}, false, err
	}
	return result, true, nil
}

func (s *MemoryStore) ReportHeaders(_ context.Context, actor Actor, id GameID) ([]models.CalendarPosition, error) {
	game, err := s.game(id)
	if err != nil {
		return nil, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if !game.viewerForActorLocked(actor) {
		return nil, ErrNotMember
	}
	headers := make([]models.CalendarPosition, len(game.reports))
	for index, record := range game.reports {
		headers[index] = record.Report.Header
	}
	return headers, nil
}

func (s *MemoryStore) Report(_ context.Context, actor Actor, id GameID, index int) (ReportRecord, models.PlayerID, error) {
	game, err := s.game(id)
	if err != nil {
		return ReportRecord{}, "", err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	viewer, ok := game.viewerIDForActorLocked(actor)
	if !ok {
		return ReportRecord{}, "", ErrNotMember
	}
	if index < 0 || index >= len(game.reports) {
		return ReportRecord{}, "", ErrInvalidReport
	}
	record := game.reports[index]
	record.Report = cloneReport(record.Report)
	record.Privacy = clonePrivacy(record.Privacy)
	return record, viewer, nil
}

func (s *MemoryStore) ChronicleMeta(_ context.Context, actor Actor, id GameID) (ChronicleMeta, error) {
	game, err := s.game(id)
	if err != nil {
		return ChronicleMeta{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	viewer, ok := game.viewerIDForActorLocked(actor)
	if !ok {
		return ChronicleMeta{}, ErrNotMember
	}
	return ChronicleMeta{Viewer: viewer, Status: game.status, Reports: len(game.reports), Revision: game.revision}, nil
}

func (s *MemoryStore) Chronicle(_ context.Context, _ Actor, id GameID, _ ChronicleMeta) (ChronicleSource, error) {
	game, err := s.game(id)
	if err != nil {
		return ChronicleSource{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	source := ChronicleSource{ID: game.id, Status: game.status, Reports: cloneReports(game.reports)}
	if game.status == StatusFinished && game.state != nil {
		source.State = ChronicleStateOf(game.state)
	}
	return source, nil
}

func (s *MemoryStore) MySubmission(_ context.Context, actor Actor, id GameID) (PlayerSubmission, error) {
	game, err := s.game(id)
	if err != nil {
		return PlayerSubmission{}, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	playerID, ok := game.playerForActorLocked(actor)
	if !ok {
		return PlayerSubmission{}, ErrNotMember
	}
	if err := game.requireStartedLocked(); err != nil {
		return PlayerSubmission{}, err
	}
	submission := PlayerSubmission{Turn: game.state.Turn, Season: game.state.Season, Status: OrdersPending}
	if input, sealed := game.submissions[playerID]; sealed {
		submission.Status, submission.Orders = OrdersSubmitted, turn.CloneOrders(input)
	} else if input, drafted := game.drafts[playerID]; drafted {
		submission.Status, submission.Orders = OrdersDraft, turn.CloneOrders(input)
	}
	return submission, nil
}

func (s *MemoryStore) game(id GameID) (*memoryGame, error) {
	s.indexMu.RLock()
	game := s.games[id]
	s.indexMu.RUnlock()
	if game == nil {
		return nil, ErrUnknownGame
	}
	return game, nil
}

func (s *MemoryStore) submitLocked(game *memoryGame, actor Actor, playerID models.PlayerID, request SubmitRequest) (SubmitResult, error) {
	if game.status == StatusFinished {
		return SubmitResult{}, ErrGameFinished
	}
	if game.engagedLocked(s.now()) {
		return SubmitResult{}, ErrResolutionEngaged
	}
	if !game.isAliveLocked(playerID) {
		return SubmitResult{}, ErrEliminated
	}
	if request.ExpectedRevision != 0 && request.ExpectedRevision != game.revision {
		return SubmitResult{}, ErrRevisionConflict
	}

	input, err := turn.NormalizeSubmission(playerID, engine.OrdersInput{
		Chains:  request.Chains,
		Winter:  request.Winter,
		Special: request.Special,
	})
	if err != nil {
		return SubmitResult{}, err
	}
	if request.Status == OrdersDraft {
		return s.saveDraftLocked(game, actor, playerID, input)
	}
	if game.submissions == nil {
		game.submissions = make(map[models.PlayerID]engine.OrdersInput)
	}
	previous, replaced := game.submissions[playerID]
	previousDraft, hadDraft := game.drafts[playerID]
	game.submissions[playerID] = input
	delete(game.drafts, playerID)
	slot := slotIndex(game.players, playerID)
	wasLocked := slot >= 0 && game.players[slot].NameLocked
	if slot >= 0 {
		game.players[slot].NameLocked = true
	}
	rollback := func() {
		if replaced {
			game.submissions[playerID] = previous
		} else {
			delete(game.submissions, playerID)
		}
		if hadDraft {
			game.drafts[playerID] = previousDraft
		}
		if slot >= 0 && !wasLocked {
			game.players[slot].NameLocked = false
		}
	}

	submitted, remaining := game.submissionStatusLocked()
	if request.Force || len(remaining) == 0 {
		result, resolveErr := s.resolveLocked(game, actor, playerID, request.Force, false, s.now())
		if resolveErr != nil {
			rollback()
			return SubmitResult{}, resolveErr
		}
		return result, nil
	}
	if err := turn.ValidateSubmission(game.state, s.balance, input); err != nil {
		rollback()
		return SubmitResult{}, err
	}
	game.revision++
	snapshot, snapshotErr := s.snapshotLocked(game, actor)
	if snapshotErr != nil {
		game.revision--
		rollback()
		return SubmitResult{}, snapshotErr
	}
	return SubmitResult{
		Status:    "pending",
		Player:    playerID,
		Submitted: submitted,
		Remaining: remaining,
		Snapshot:  snapshot,
	}, nil
}

// saveDraftLocked stores input as the unsealed orders of playerID, as they
// are: no engine validation. A house that had sealed orders breaks its seal.
func (s *MemoryStore) saveDraftLocked(game *memoryGame, actor Actor, playerID models.PlayerID, input engine.OrdersInput) (SubmitResult, error) {
	if game.drafts == nil {
		game.drafts = make(map[models.PlayerID]engine.OrdersInput)
	}
	game.drafts[playerID] = input
	if _, wasSealed := game.submissions[playerID]; wasSealed && turn.NameUnlockedOnSealBreak(game.state.Turn) {
		// The first sealing of a house locks its name; breaking that seal in
		// the first turn gives it back (no turn resolved with the name yet).
		if slot := slotIndex(game.players, playerID); slot >= 0 {
			game.players[slot].NameLocked = false
		}
	}
	delete(game.submissions, playerID)
	game.revision++
	snapshot, err := s.snapshotLocked(game, actor)
	if err != nil {
		return SubmitResult{}, err
	}
	submitted, remaining := game.submissionStatusLocked()
	return SubmitResult{
		Status:    string(OrdersDraft),
		Player:    playerID,
		Submitted: submitted,
		Remaining: remaining,
		Snapshot:  snapshot,
	}, nil
}

// resolveLocked resolves the current turn at now. auto marks a resolution
// triggered by the deadline rather than by a player or the host.
func (s *MemoryStore) resolveLocked(game *memoryGame, actor Actor, playerID models.PlayerID, forced, auto bool, now time.Time) (SubmitResult, error) {
	before := game.state
	// The host's resolution seals the drafts that pass validation.
	sealed, discards := turn.SealDraftsReport(before, s.balance, game.submissions, game.drafts)
	submitted, remaining := turn.Progress(before, func(playerID models.PlayerID) bool {
		_, ok := sealed[playerID]
		return ok
	})
	resolution, err := turn.Resolve(before, s.balance, sealed, s.options.PrivacyTracker)
	if err != nil {
		return SubmitResult{}, err
	}
	report := resolution.Report
	report.Discards = append(report.Discards, discards...)
	report.NoOrders = append([]models.PlayerID{}, remaining...)
	record := ReportRecord{
		Report:  cloneReport(report),
		Privacy: clonePrivacy(report.State.Privacy),
	}
	nextReports := append(cloneReports(game.reports), record)
	nextRevision := game.revision + 1
	nextGame := &memoryGame{
		id:               game.id,
		name:             game.name,
		seed:             game.seed,
		status:           game.status,
		phase:            game.phase,
		winner:           clonePlayerID(game.winner),
		players:          append([]PlayerSlot(nil), game.players...),
		mapData:          game.mapData,
		state:            report.State,
		submissions:      make(map[models.PlayerID]engine.OrdersInput),
		reports:          nextReports,
		revision:         nextRevision,
		createdBy:        game.createdBy,
		spectatorUID:     game.spectatorUID,
		strictMembership: game.strictMembership,
		incognito:        game.incognito,
		joinedAt:         cloneJoinedAt(game.joinedAt),
		rhythm:           game.rhythm,
		startedAt:        game.startedAt,
	}
	// Sealing, by the house or by the host's resolution, locks the house name.
	for playerID := range sealed {
		if slot := slotIndex(nextGame.players, playerID); slot >= 0 {
			nextGame.players[slot].NameLocked = true
		}
	}
	nextGame.updateStatusLocked(s.balance)
	if nextGame.status != StatusFinished {
		// A turn resolved before its deadline pushes the next one a slot further.
		if nextGame.deadline, err = NextDeadline(game.rhythm, game.startedAt, game.deadline, now); err != nil {
			return SubmitResult{}, err
		}
	}
	snapshot, err := s.snapshotLocked(nextGame, actor)
	if err != nil {
		return SubmitResult{}, err
	}
	game.state = nextGame.state
	game.reports = nextReports
	game.submissions = nextGame.submissions
	game.drafts = nil
	game.players = nextGame.players
	game.revision = nextGame.revision
	game.status = nextGame.status
	game.winner = nextGame.winner
	game.deadline = nextGame.deadline

	result := SubmitResult{
		Status:    "resolved",
		Player:    playerID,
		Submitted: submitted,
		Remaining: remaining,
		Resolved:  true,
		Forced:    forced,
		Auto:      auto,
		Report:    &ReportRecord{Report: cloneReport(record.Report), Privacy: clonePrivacy(record.Privacy)},
		Snapshot:  snapshot,
	}
	return result, nil
}

func cloneJoinedAt(source map[models.PlayerID]time.Time) map[models.PlayerID]time.Time {
	if source == nil {
		return nil
	}
	clone := make(map[models.PlayerID]time.Time, len(source))
	for playerID, joinedAt := range source {
		clone[playerID] = joinedAt
	}
	return clone
}

// started reports whether the game has left its lobby.
func (game *memoryGame) started() bool {
	return game.phase == PhaseStarted
}

// requireStartedLocked fails with ErrGameNotStarted while the game is in its
// lobby.
func (game *memoryGame) requireStartedLocked() error {
	if !game.started() {
		return ErrGameNotStarted
	}
	return nil
}

func (game *memoryGame) playerForActorLocked(actor Actor) (models.PlayerID, bool) {
	return PlayerForActor(game.players, actor)
}

func (game *memoryGame) spectatorForActorLocked(actor Actor) bool {
	return IsSpectator(game.spectatorUID, actor)
}

func (game *memoryGame) viewerForActorLocked(actor Actor) bool {
	_, ok := game.viewerIDForActorLocked(actor)
	return ok
}

// viewerIDForActorLocked is the identity the game is projected as for actor:
// its house, or models.SpectatorViewer for the observer host.
func (game *memoryGame) viewerIDForActorLocked(actor Actor) (models.PlayerID, bool) {
	if playerID, ok := game.playerForActorLocked(actor); ok {
		return playerID, true
	}
	if game.spectatorForActorLocked(actor) {
		return models.SpectatorViewer, true
	}
	return "", false
}

func (game *memoryGame) isAliveLocked(playerID models.PlayerID) bool {
	return engine.PlayerAlive(game.state, playerID)
}

func (game *memoryGame) submissionStatusLocked() ([]models.PlayerID, []models.PlayerID) {
	return turn.Progress(game.state, func(playerID models.PlayerID) bool {
		_, ok := game.submissions[playerID]
		return ok
	})
}

func (game *memoryGame) updateStatusLocked(balance assetgen.Balance) {
	finished, winner := turn.Outcome(game.state, balance)
	game.winner = winner
	game.status = StatusPlaying
	if finished {
		game.status = StatusFinished
	}
}

// snapshotLocked is the snapshot of the game as actor sees it: the lobby of a
// game still waiting for players carries the actor's own entry.
func (s *MemoryStore) snapshotLocked(game *memoryGame, actor Actor) (GameSnapshot, error) {
	state, err := cloneState(game.state)
	if err != nil {
		return GameSnapshot{}, err
	}
	var scores map[models.PlayerID]engine.ScoreBreakdown
	yearCount := game.yearCount
	if game.started() {
		scores = engine.ComputeScores(game.state, s.balance)
		yearCount = game.state.YearCount
	}
	snapshot := GameSnapshot{
		ID:           game.id,
		Name:         game.name,
		Seed:         game.seed,
		YearCount:    yearCount,
		Status:       game.status,
		Phase:        game.phase,
		Winner:       clonePlayerID(game.winner),
		Scores:       scores,
		Players:      append([]PlayerSlot(nil), game.players...),
		Map:          cloneMap(game.mapData),
		State:        state,
		Submissions:  cloneSubmissions(game.submissions),
		Drafted:      draftedPlayers(game.drafts),
		Reports:      cloneReports(game.reports),
		Revision:     game.revision,
		CreatedBy:    game.createdBy,
		SpectatorUID: game.spectatorUID,
		Incognito:    game.incognito,
		FixedSeed:    game.fixedSeed,
		Rhythm:       cloneRhythm(game.rhythm),
		StartedAt:    game.startedAt,
	}
	if game.deadline != nil {
		deadline := *game.deadline
		snapshot.TurnDeadline = &deadline
	}
	if !game.started() {
		snapshot.AwaitingCreator = game.awaitingCreator
		if _, member := game.playerForActorLocked(actor); member {
			entry := game.lobby[strings.TrimSpace(actor.ID)]
			view := &LobbyView{SeedCandidates: []string{}, SeedRanking: append([]int{}, entry.SeedRanking...), HouseName: entry.HouseName, Arms: entry.Arms.Normalized()}
			if game.fixedSeed == "" {
				view.SeedCandidates = SeedCandidates(game.id, s.balance.SeedCandidateCount(), s.assets)
			}
			snapshot.Lobby = view
		}
	}
	return snapshot, nil
}

func cloneRhythm(source *rhythm.Rhythm) *rhythm.Rhythm {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}

func normalizePlayers(players []engine.PlayerInit) ([]engine.PlayerInit, error) {
	if len(players) < MinimumPlayers || len(players) > MaximumPlayers {
		return nil, ErrInvalidPlayers
	}
	result := make([]engine.PlayerInit, len(players))
	for index, player := range players {
		result[index] = player
		result[index].Name = strings.TrimSpace(result[index].Name)
		if result[index].Name == "" {
			result[index].Name = fmt.Sprintf("P%d", index+1)
		}
	}
	return result, nil
}

func spectatorUID(actorID string, spectate bool) string {
	if !spectate {
		return ""
	}
	return strings.TrimSpace(actorID)
}

func cloneState(source *models.GameState) (*models.GameState, error) {
	if source == nil {
		return nil, nil
	}
	return cloneJSON(source)
}

func cloneMap(source mapgen.MapData) mapgen.MapData {
	clone, err := cloneJSON(source)
	if err != nil {
		panic(err)
	}
	return clone
}

func draftedPlayers(drafts map[models.PlayerID]engine.OrdersInput) map[models.PlayerID]bool {
	if len(drafts) == 0 {
		return nil
	}
	drafted := make(map[models.PlayerID]bool, len(drafts))
	for playerID := range drafts {
		drafted[playerID] = true
	}
	return drafted
}

func cloneSubmissions(source map[models.PlayerID]engine.OrdersInput) map[models.PlayerID]engine.OrdersInput {
	if source == nil {
		return nil
	}
	clone, err := cloneJSON(source)
	if err != nil {
		panic(err)
	}
	return clone
}

func cloneReports(source []ReportRecord) []ReportRecord {
	if source == nil {
		return nil
	}
	clone := make([]ReportRecord, len(source))
	for index, record := range source {
		clone[index] = record
		clone[index].Report = cloneReport(record.Report)
		clone[index].Privacy = clonePrivacy(record.Privacy)
	}
	return clone
}

func cloneReport(source engine.TurnReport) engine.TurnReport {
	clone, err := cloneJSON(source)
	if err != nil {
		panic(err)
	}
	return clone
}

func clonePrivacy(source *models.PrivacyMeta) *models.PrivacyMeta {
	if source == nil {
		return nil
	}
	clone, err := cloneJSON(source)
	if err != nil {
		panic(err)
	}
	return clone
}

func clonePlayerID(source *models.PlayerID) *models.PlayerID {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}

func cloneJSON[T any](source T) (T, error) {
	data, err := jsonMarshal(source)
	if err != nil {
		var zero T
		return zero, err
	}
	var clone T
	if err := jsonUnmarshal(data, &clone); err != nil {
		var zero T
		return zero, err
	}
	return clone, nil
}

// These small variables keep the cloning helpers easy to replace with a
// persistence codec later without coupling the store to an HTTP package.
var jsonMarshal = func(value any) ([]byte, error) {
	return json.Marshal(value)
}

var jsonUnmarshal = func(data []byte, value any) error {
	return json.Unmarshal(data, value)
}

func newUUIDv4() (GameID, error) {
	var bytes [16]byte
	if _, err := cryptorand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(bytes[:])
	return GameID(encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]), nil
}

func sortSnapshots(snapshots []GameSnapshot) {
	slices.SortFunc(snapshots, func(left, right GameSnapshot) int {
		return strings.Compare(string(left.ID), string(right.ID))
	})
}
