package api

import (
	"cmp"
	"math"
	"net/http"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// The chronicle of a game: the series, highlights, statistics and awards that
// the client draws from the turn reports. It carries codes and numbers only;
// the client words them in the reader's language.
//
// While the game is running, every figure is read from the report as the
// viewer receives it (projectReport): public facts plus the viewer's own
// battles. Once the game is finished, combats and orders are revealed to every
// member and the chronicle reads the full reports. The reports are the only
// source of the series: the per-turn state of a report is not stored, so the
// engine records the head alliances in each report.

// Kinds of highlight.
const (
	HighlightMarriage          = "marriage"
	HighlightMarriageDissolved = "marriage_dissolved"
	HighlightElection          = "election"
	HighlightFiefConquered     = "fief_conquered"
	HighlightCalamity          = "calamity"
	HighlightExecution         = "execution"
	HighlightBattle            = "battle"
	HighlightDeath             = "death"
	HighlightElimination       = "elimination"
	// Kinds read from the winter orders, the captures and the season effects.
	// Each carries data.house, the house the event is about (the founder, the
	// captor, the annexer, the heir's house, the house that lost the troops).
	HighlightFiefFounded     = "fief_founded"
	HighlightHostageCaptured = "hostage_captured"
	HighlightAnnexation      = "annexation"
	HighlightClaim           = "claim"
	HighlightBastard         = "bastard"
	HighlightDignity         = "dignity"
	HighlightTroopLoss       = "troop_loss"
	// HighlightTax is a tax a house levied: data.house is the house, Territory
	// the fief capital taxed (the seed of the bishopric for a tithe), data.tax
	// the kind (see taxSeigneurial), data.fief the title of the taxed fief when
	// there is one. Read from the season effects, which every viewer sees.
	HighlightTax = "tax"
	// HighlightProsperity is a new village the winter conservation loss makes
	// appear: data.reason is the engine's prosperity reason (prosperity_fief,
	// prosperity_controlled or prosperity_free; the other reasons, a village or
	// a building lifted a level, are not told), Territory the village, data.source
	// the territory whose loss drew it, data.house the house that held the
	// village at the start of the winter (absent when none did).
	HighlightProsperity = "prosperity"
)

// newVillageReasons are the prosperity reasons that make a village appear.
var newVillageReasons = []string{"prosperity_fief", "prosperity_controlled", "prosperity_free"}

// Kinds of a tax highlight (data.tax).
const (
	taxSeigneurial = "seigneurial" // a lord taxes his own fief
	taxTithe       = "tithe"       // a bishopric's mills pay the tithe
	taxRoyal       = "royal"       // the king taxes a fief he does not hold
)

// Causes of a troop_loss highlight.
const (
	TroopLossSacrifice = "sacrifice"
	TroopLossSlaughter = "slaughter"
	TroopLossPlague    = "plague"
)

// Award categories.
const (
	AwardCategoryPersonage = "personage"
	AwardCategoryTerritory = "territory"
	AwardCategoryHouse     = "house"
)

// Kinds of award.
const (
	AwardSwordOfHonor      = "sword_of_honor"
	AwardRisingStar        = "rising_star"
	AwardLastBreath        = "last_breath"
	AwardGallant           = "gallant"
	AwardMaskedLady        = "masked_lady"
	AwardFieldOfMars       = "field_of_mars"
	AwardLandOfPlenty      = "land_of_plenty"
	AwardWanderingBanner   = "wandering_banner"
	AwardUnbreachedRampart = "unbreached_rampart"
	AwardCursedFief        = "cursed_fief"
	AwardPhoenix           = "phoenix"
	AwardWheelOfFortune    = "wheel_of_fortune"
	AwardKingmaker         = "kingmaker"
)

// Thresholds under which an award has no case.
const (
	minContestedCombats  = 2 // field of mars
	minChangesOfHands    = 2 // wandering banner
	minAttacksRampart    = 2 // unbreached rampart
	minMarriagesGallant  = 2 // gallant
	minCursedRawEvents   = 3 // cursed fief: calamities + changes of hands + occupied turns
	maxRunnersUp         = 2
	chronicleScoreFactor = 100 // cursed fief value is the normalized sum times this, rounded
)

type chronicleView struct {
	// Finished tells that the game is over: the awards are given and the
	// combats and orders are revealed to every member.
	Finished   bool                 `json:"finished"`
	Players    []models.PlayerID    `json:"players"`
	Turns      []chronicleTurnView  `json:"turns"`
	Highlights []chronicleHighlight `json:"highlights"`
	Stats      []chronicleStats     `json:"stats"`
	Awards     []chronicleAward     `json:"awards"`
}

type chronicleTurnView struct {
	Index   int                     `json:"index"`
	Header  models.CalendarPosition `json:"header"`
	Players []chroniclePoint        `json:"players"`
	// Alliances are the head alliances of the turn: the pairs of houses joined
	// by their active head marriage, one partner per house.
	Alliances []chronicleAlliance `json:"alliances"`
}

// chroniclePoint is one house at the end of a turn.
//
// Score is the house's own share of influence: its titles plus the influence
// marriage and hostage bonuses (engine.ScoreBreakdown Titles + Alliance +
// Hostages). Ally is what the head-alliance partner brings to the house in the
// engine's victory total (absent outside an alliance): the two houses of a pair
// each carry Score + Ally = the pair's combined score, so the pair curve is the
// sum of their two Score values.
type chroniclePoint struct {
	Player      models.PlayerID `json:"player"`
	Score       int             `json:"score"`
	Titles      int             `json:"titles"`
	Alliance    int             `json:"alliance"`
	Hostages    int             `json:"hostages"`
	Ally        int             `json:"ally"`
	Territories int             `json:"territories"`
	Marriages   int             `json:"marriages"`
	Troops      int             `json:"troops"`
	Resources   int             `json:"resources"`
	Nobles      int             `json:"nobles"`
}

type chronicleAlliance struct {
	Players   [2]models.PlayerID `json:"players"`
	Marriages int                `json:"marriages"`
}

type chronicleHighlight struct {
	Turn      int                     `json:"turn"`
	Header    models.CalendarPosition `json:"header"`
	Kind      string                  `json:"kind"`
	Players   []models.PlayerID       `json:"players"`
	Territory models.TerritoryID      `json:"territory,omitempty"`
	Nobles    []models.NobleCode      `json:"nobles,omitempty"`
	Data      map[string]any          `json:"data,omitempty"`
}

type chroniclePeak struct {
	Value int `json:"value"`
	Turn  int `json:"turn"`
}

// chronicleStats are the totals of one house. BattlesFought and BattlesWon are
// null when the viewer cannot know them.
type chronicleStats struct {
	Player          models.PlayerID `json:"player"`
	FiefsGained     int             `json:"fiefsGained"`
	FiefsLost       int             `json:"fiefsLost"`
	Marriages       int             `json:"marriages"`
	ElectionsWon    int             `json:"electionsWon"`
	PeakScore       chroniclePeak   `json:"peakScore"`
	PeakTerritories chroniclePeak   `json:"peakTerritories"`
	BattlesFought   *int            `json:"battlesFought"`
	BattlesWon      *int            `json:"battlesWon"`
}

type chronicleLaureate struct {
	Player    models.PlayerID  `json:"player,omitempty"`
	Noble     models.NobleCode `json:"noble,omitempty"`
	NobleName string           `json:"nobleName,omitempty"`
	// Sex is the noble's, for the client to word the award in the right gender.
	// A D'Eon is a lady whatever her public identity (her secret sex).
	Sex       models.Sex         `json:"sex,omitempty"`
	Territory models.TerritoryID `json:"territory,omitempty"`
}

// Kinds of chronicleEvent.
const (
	EventCombat  = "combat"  // a combat of a territory (field of mars, unbreached rampart)
	EventVictory = "victory" // a combat won under a noble (sword of honor, rising star)
	EventTitle   = "title"   // a title obtained (rising star)
	// Kinds of the events of the territory and house awards.
	EventHandover   = "handover"   // a territory changes hands (wandering banner); a fief changes lord (cursed fief)
	EventCalamity   = "calamity"   // a calamity hits the fief's region (cursed fief)
	EventOccupation = "occupation" // a turn the fief is occupied (cursed fief)
	EventElection   = "election"   // an election the house decided (kingmaker)
)

// Sources of a title event.
const (
	TitleSourceConquest   = "conquest"
	TitleSourceElection   = "election"
	TitleSourceAssignment = "assignment"
	TitleSourceFoundation = "foundation"
)

// chronicleEvent is one dated feat behind an award, listed in the award's
// data.events in chronological order: who, where, when and how it ended.
type chronicleEvent struct {
	// Turn is the index of the turn report, Header its date.
	Turn   int                     `json:"turn"`
	Header models.CalendarPosition `json:"header"`
	Kind   string                  `json:"kind"`
	// Territory is where the combat took place, or the seat of the title.
	Territory models.TerritoryID `json:"territory,omitempty"`
	// Houses are all the houses of the combat, Attackers those that were not
	// defending, Winner the house of the winning army.
	Houses    []models.PlayerID `json:"houses,omitempty"`
	Attackers []models.PlayerID `json:"attackers,omitempty"`
	Winner    models.PlayerID   `json:"winner,omitempty"`
	// Nobles are the nobles that led the winning army (combat) or won the title.
	Nobles []models.NobleCode `json:"nobles,omitempty"`
	// Outcome is "attack_wins", "defense_holds" or "standoff" for a combat.
	Outcome string `json:"outcome,omitempty"`
	// Title and Source tell a title event: the fief title ("barony"...) or the
	// election kind ("king"...), and how it was obtained (the TitleSource* values).
	Title  string `json:"title,omitempty"`
	Source string `json:"source,omitempty"`
	// From, To and Reason tell a change of hands or of lord: the house that
	// lost the land (empty when it was free), the house that took it, and how
	// ("army" when an army took control of it, else the engine's reason:
	// conquest, claim, crown, fief_transferred, abandoned). For an occupation,
	// From is the lord and To the occupant.
	From   models.PlayerID `json:"from,omitempty"`
	To     models.PlayerID `json:"to,omitempty"`
	Reason string          `json:"reason,omitempty"`
	// Calamity is the card of a calamity event (Territory is then the seed of
	// the region it hit).
	Calamity models.CardKind `json:"calamity,omitempty"`
	// Office, CandidateName and Voices tell an election: its kind (king, pope,
	// bishop), the name of the candidate elected (Nobles holds the code, Winner
	// the house) and the voices the laureate house gave them.
	Office        string `json:"office,omitempty"`
	CandidateName string `json:"candidateName,omitempty"`
	Voices        int    `json:"voices,omitempty"`
}

type chronicleAward struct {
	Kind      string              `json:"kind"`
	Category  string              `json:"category"`
	Laureate  chronicleLaureate   `json:"laureate"`
	RunnersUp []chronicleRunnerUp `json:"runnersUp,omitempty"`
	Value     float64             `json:"value"`
	Turn      int                 `json:"turn"`
	Data      map[string]any      `json:"data,omitempty"`
}

type chronicleRunnerUp struct {
	Laureate chronicleLaureate `json:"laureate"`
	Value    float64           `json:"value"`
	Turn     int               `json:"turn"`
}

func (h *GamesHandler) chronicle(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	meta, err := h.store.ChronicleMeta(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	view, err := h.chronicles.get(newChronicleKey(id, meta), func() (chronicleView, error) {
		source, err := h.store.Chronicle(r.Context(), actor, id, meta)
		if err != nil {
			return chronicleView{}, err
		}
		return buildChronicle(source, meta.Viewer), nil
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

// chronicleCombat is a contested fight as the chronicle may read it: exact
// when the viewer may know its contenders, general otherwise.
type chronicleCombat struct {
	territory  models.TerritoryID
	exact      bool
	contenders []engine.CombatContender
	winner     models.ArmyID
	outcome    string
}

// winnerOwner is the owner of the winning army of an exact combat.
func (combat chronicleCombat) winnerOwner() models.PlayerID {
	if combat.winner == "" {
		return ""
	}
	for _, contender := range combat.contenders {
		if contender.ArmyID == combat.winner {
			return contender.OwnerID
		}
	}
	return ""
}

// defended tells that an attacker met a defender and did not prevail: nobody
// won (a standoff) or the winning army was the defender's.
func (combat chronicleCombat) defended() bool {
	defender, winnerDefends := false, false
	for _, contender := range combat.contenders {
		defender = defender || contender.Defender
		if contender.ArmyID == combat.winner && contender.Defender {
			winnerDefends = true
		}
	}
	return defender && (combat.winner == "" || winnerDefends)
}

func (combat chronicleCombat) owners() []models.PlayerID {
	owners := []models.PlayerID{}
	for _, contender := range combat.contenders {
		if contender.OwnerID != "" && !slices.Contains(owners, contender.OwnerID) {
			owners = append(owners, contender.OwnerID)
		}
	}
	slices.Sort(owners)
	return owners
}

type chronicleOrder struct {
	army  models.ArmyID
	noble models.NobleCode
}

// chronicleTurn is one report in the form the chronicle reads, whichever
// projection it comes from.
type chronicleTurn struct {
	index     int
	header    models.CalendarPosition
	players   []engine.PlayerReport
	income    []engine.IncomeReport
	moves     []engine.MoveReport
	effects   []engine.SeasonEffectReport
	fiefs     []engine.FiefReport
	marriages []engine.MarriageReport
	nobles    []engine.NobleReport
	elections []engine.ElectionResult
	winter    *engine.WinterReport
	combats   []chronicleCombat
	orders    []chronicleOrder
	// heads are the head alliances the engine recorded in the report.
	heads []engine.HeadAlliance
}

// chronicleTurnFromView reads a report as one viewer receives it.
func chronicleTurnFromView(index int, view TurnReportView) chronicleTurn {
	turn := chronicleTurn{
		index: index, header: view.Header, players: view.Players, income: view.Income, moves: view.Moves,
		effects: view.SeasonEffects, fiefs: view.Fiefs, marriages: view.Marriages, nobles: view.Nobles, elections: view.Elections, winter: view.Winter,
		heads: view.HeadAlliances,
	}
	for _, combat := range view.Combats {
		if combat.Visibility == "exact" {
			if len(combat.Contenders) < 2 {
				continue // an unopposed move is no combat
			}
			turn.combats = append(turn.combats, chronicleCombat{
				territory: combat.Territory, exact: true, contenders: combat.Contenders, winner: combat.Winner,
				outcome: exactCombatOutcome(combat.Standoff, combat.Reason, combat.Winner),
			})
			continue
		}
		turn.combats = append(turn.combats, chronicleCombat{territory: combat.Territory, outcome: combat.Outcome})
	}
	for _, order := range view.Orders {
		if order.Visibility != "hidden" {
			turn.orders = append(turn.orders, chronicleOrder{army: order.Army, noble: order.Noble})
		}
	}
	return turn
}

// chronicleTurnFromReport reads a full report, once the game is finished.
func chronicleTurnFromReport(index int, report engine.TurnReport) chronicleTurn {
	turn := chronicleTurn{
		index: index, header: report.Header, players: report.Players, income: report.Income, moves: report.Moves,
		effects: report.SeasonEffects, fiefs: report.Fiefs, marriages: report.Marriages, nobles: report.Nobles, elections: report.Elections, winter: report.Winter,
		heads: report.HeadAlliances,
	}
	for _, combat := range report.Combats {
		if !combat.IsContested() {
			continue
		}
		turn.combats = append(turn.combats, chronicleCombat{
			territory: combat.Territory, exact: true, contenders: combat.Contenders, winner: combat.Winner,
			outcome: generalCombatOutcome(combat),
		})
	}
	for _, order := range report.Orders {
		turn.orders = append(turn.orders, chronicleOrder{army: order.Army, noble: order.Noble})
	}
	return turn
}

func exactCombatOutcome(standoff bool, reason string, winner models.ArmyID) string {
	return generalCombatOutcome(engine.CombatReport{Standoff: standoff, Reason: reason, Winner: winner})
}

// nobleKnown is what the reports tell of a noble.
type nobleKnown struct {
	name       string
	owner      models.PlayerID
	firstIndex int
	// lastIndex is the last report listing the noble, territory where it stood then.
	lastIndex int
	territory models.TerritoryID
}

// chronicleBuilder accumulates the facts of the turns.
type chronicleBuilder struct {
	source   store.ChronicleSource
	viewer   models.PlayerID
	finished bool
	turns    []chronicleTurn

	players  []models.PlayerID
	nobles   map[models.NobleCode]*nobleKnown
	sexes    map[models.NobleCode]models.Sex
	idToCode map[models.NobleID]models.NobleCode
	// score, territories: the series of each house, one value per turn.
	score       map[models.PlayerID][]int
	territories map[models.PlayerID][]int

	view       chronicleView
	deathCause map[models.NobleCode]models.DeathCause
	deathTurn  map[models.NobleCode]int
}

func buildChronicle(source store.ChronicleSource, viewer models.PlayerID) chronicleView {
	finished := source.Status == store.StatusFinished
	builder := &chronicleBuilder{
		source: source, viewer: viewer, finished: finished,
		nobles:      map[models.NobleCode]*nobleKnown{},
		sexes:       map[models.NobleCode]models.Sex{},
		idToCode:    map[models.NobleID]models.NobleCode{},
		score:       map[models.PlayerID][]int{},
		territories: map[models.PlayerID][]int{},
		deathCause:  map[models.NobleCode]models.DeathCause{},
		deathTurn:   map[models.NobleCode]int{},
	}
	for index, record := range source.Reports {
		if finished {
			builder.turns = append(builder.turns, chronicleTurnFromReport(index, record.Report))
		} else {
			builder.turns = append(builder.turns, chronicleTurnFromView(index, projectReport(record.Report, viewer, record.Privacy)))
		}
	}
	if finished {
		for _, removed := range source.State.RemovedNobles {
			code := models.NobleCode(removed.Code)
			builder.deathCause[code] = removed.Cause
			builder.deathTurn[code] = removed.Turn
		}
	}
	builder.view = chronicleView{
		Finished: finished, Players: []models.PlayerID{}, Turns: []chronicleTurnView{},
		Highlights: []chronicleHighlight{}, Stats: []chronicleStats{}, Awards: []chronicleAward{},
	}
	builder.collectNobles()
	builder.buildSeries()
	builder.buildHighlights()
	builder.buildStats()
	if finished {
		builder.buildAwards()
	}
	return builder.view
}

// collectNobles indexes the nobles the reports show: who they are, who owns
// them, and the first turn they appear in.
func (b *chronicleBuilder) collectNobles() {
	for _, turn := range b.turns {
		for _, player := range turn.players {
			if !slices.Contains(b.players, player.ID) {
				b.players = append(b.players, player.ID)
			}
			for _, noble := range player.Nobles {
				known := b.nobles[noble.Code]
				if known == nil {
					known = &nobleKnown{firstIndex: turn.index}
					b.nobles[noble.Code] = known
				}
				known.name, known.owner = noble.Name, noble.Owner
				known.lastIndex, known.territory = turn.index, noble.Territory
				b.idToCode[noble.Noble] = noble.Code
			}
		}
		for _, election := range turn.elections {
			for _, candidate := range election.Candidates {
				b.idToCode[candidate.Noble] = candidate.NobleCode
			}
		}
	}
	b.view.Players = append(b.view.Players, b.players...)
	if b.finished {
		b.collectSexes()
	}
}

// collectSexes reads the sex of the nobles from the final state, living and
// removed (the reports do not carry it); it is told only once the game is
// finished. A D'Eon is a lady: her secret sex counts.
func (b *chronicleBuilder) collectSexes() {
	for _, removed := range b.source.State.RemovedNobles {
		b.sexes[models.NobleCode(removed.Code)] = removed.Sex
	}
	for _, noble := range b.source.State.Nobles {
		sex := noble.Sex
		if noble.SecretSex != "" {
			sex = noble.SecretSex
		}
		b.sexes[models.NobleCode(noble.Code)] = sex
	}
}

// marriageKey identifies a marriage by its two nobles, in order.
type marriageKey [2]models.NobleID

func newMarriageKey(a, b models.NobleID) marriageKey {
	if a > b {
		a, b = b, a
	}
	return marriageKey{a, b}
}

// buildSeries reads the per-house series of each turn. Score, territories,
// resources, troops and nobles come straight from the player reports. The
// active marriages are followed through the marriage reports: a concluded
// marriage stays active until it is dissolved or one of its spouses leaves the
// noble lists of the reports (a death ends a marriage without any report).
func (b *chronicleBuilder) buildSeries() {
	open := map[marriageKey]bool{} // marriages in force
	for _, turn := range b.turns {
		for _, marriage := range turn.marriages {
			key := newMarriageKey(marriage.Noble, marriage.Spouse)
			switch marriage.Outcome {
			case engine.OutcomeSuccess:
				open[key] = true
			case engine.OutcomeDissolved:
				delete(open, key)
			}
		}
		owners := map[models.NobleID]models.PlayerID{}
		for _, player := range turn.players {
			for _, noble := range player.Nobles {
				owners[noble.Noble] = noble.Owner
			}
		}
		perHouse := map[models.PlayerID]int{}
		for key := range open {
			ownerA, aliveA := owners[key[0]]
			ownerB, aliveB := owners[key[1]]
			if !aliveA || !aliveB {
				delete(open, key)
				continue
			}
			perHouse[ownerA]++
			if ownerB != ownerA {
				perHouse[ownerB]++
			}
		}
		view := chronicleTurnView{Index: turn.index, Header: turn.header, Players: []chroniclePoint{}, Alliances: turn.alliances()}
		for _, player := range turn.players {
			troops := 0
			for _, army := range player.Armies {
				troops += army.Size
			}
			score := player.ScoreAfter
			own := score.Titles + score.Alliance + score.Hostages
			view.Players = append(view.Players, chroniclePoint{
				Player: player.ID, Score: own, Titles: score.Titles,
				Alliance: score.Alliance, Hostages: score.Hostages, Ally: score.Ally,
				Territories: player.ControlledAfter, Marriages: perHouse[player.ID], Troops: troops,
				Resources: player.ResourcesAfter, Nobles: len(player.Nobles),
			})
			b.score[player.ID] = append(b.score[player.ID], own)
			b.territories[player.ID] = append(b.territories[player.ID], player.ControlledAfter)
		}
		b.view.Turns = append(b.view.Turns, view)
	}
}

// alliances are the head alliances of the turn, as the engine recorded them in
// the report.
func (turn chronicleTurn) alliances() []chronicleAlliance {
	alliances := []chronicleAlliance{}
	for _, head := range turn.heads {
		alliances = append(alliances, chronicleAlliance{Players: head.Players, Marriages: head.Marriages})
	}
	return alliances
}

func (b *chronicleBuilder) highlight(turn chronicleTurn, kind string, players []models.PlayerID) *chronicleHighlight {
	players = slices.DeleteFunc(slices.Clone(players), func(player models.PlayerID) bool { return player == "" })
	slices.Sort(players)
	players = slices.Compact(players)
	if players == nil {
		players = []models.PlayerID{}
	}
	b.view.Highlights = append(b.view.Highlights, chronicleHighlight{Turn: turn.index, Header: turn.header, Kind: kind, Players: players})
	return &b.view.Highlights[len(b.view.Highlights)-1]
}

func (b *chronicleBuilder) buildHighlights() {
	previous := map[models.NobleCode]models.PlayerID{} // nobles listed by the previous report
	eliminated := map[models.PlayerID]bool{}
	for position, turn := range b.turns {
		for _, marriage := range turn.marriages {
			kind := HighlightMarriage
			switch marriage.Outcome {
			case engine.OutcomeSuccess:
			case engine.OutcomeDissolved:
				kind = HighlightMarriageDissolved
			default:
				continue
			}
			entry := b.highlight(turn, kind, []models.PlayerID{marriage.Owner, marriage.SpouseOwner})
			entry.Nobles = []models.NobleCode{marriage.NobleCode, marriage.SpouseCode}
			entry.Data = map[string]any{"names": []string{marriage.NobleName, marriage.SpouseName}}
		}
		b.winterHighlights(turn)
		b.captureHighlights(turn)
		for _, election := range turn.elections {
			entry := b.highlight(turn, HighlightElection, nil)
			entry.Data = map[string]any{"election": election.Kind, "result": election.Result, "cast": election.Cast}
			if election.Region != "" {
				entry.Data["region"] = election.Region
			}
			if election.Seat != "" {
				entry.Territory = election.Seat
			}
			if election.Winner != "" {
				entry.Nobles = []models.NobleCode{b.idToCode[election.Winner]}
				entry.Players = electionWinnerOwners(election)
			}
		}
		for _, fief := range turn.fiefs {
			if fief.Kind != engine.EventTypeFiefConquered {
				continue
			}
			entry := b.highlight(turn, HighlightFiefConquered, []models.PlayerID{fief.Owner, fief.PreviousOwner})
			entry.Territory = fief.Capital
			entry.Data = map[string]any{"title": fief.Title, "reason": fief.Reason, "conqueror": fief.Owner}
			if fief.PreviousOwner != "" {
				entry.Data["previousOwner"] = fief.PreviousOwner
			}
			if code := b.idToCode[fief.Noble]; code != "" {
				entry.Nobles = []models.NobleCode{code}
			}
		}
		calamities := map[[2]string]bool{}
		executed := map[models.NobleCode]bool{}
		causes := map[models.NobleCode]models.DeathCause{}
		plagueLosses := map[[2]string]int{} // house and region -> troops the plague took
		for _, effect := range turn.effects {
			if effect.Kind == engine.EventTypeCalamityApplied && effect.CardKind == models.CardKindPlague && effect.Army != "" && effect.SizeBefore > effect.SizeAfter {
				plagueLosses[[2]string{string(effect.Owner), string(effect.Region)}] += effect.SizeBefore - effect.SizeAfter
			}
			switch {
			case effect.Kind == engine.EventTypeCalamityApplied && effect.CardKind.IsCalamity():
				key := [2]string{string(effect.Region), string(effect.CardKind)}
				if calamities[key] {
					continue
				}
				calamities[key] = true
				entry := b.highlight(turn, HighlightCalamity, b.calamityHouses(turn, effect.Region, effect.CardKind, previous))
				entry.Territory = effect.Region
				entry.Data = map[string]any{"cardKind": effect.CardKind}
			case effect.Kind == engine.EventTypeTrial && effect.Reason == "trial_executed",
				effect.Kind == engine.EventTypeJustice && effect.Reason == engine.JusticeExecutedReason:
				executed[effect.Noble] = true
				reason := "trial"
				if effect.Kind == engine.EventTypeJustice {
					reason = "justice"
				}
				entry := b.highlight(turn, HighlightExecution, []models.PlayerID{previous[effect.Noble]})
				entry.Nobles = []models.NobleCode{effect.Noble}
				entry.Data = map[string]any{"reason": reason}
			case effect.Kind == engine.EventTypeBonusEffect && effect.CardKind == models.CardKindSeigneurialTax:
				tax := taxSeigneurial
				switch effect.Reason {
				case engine.EffectReasonTithe:
					tax = taxTithe
				case engine.EffectReasonRoyalTax:
					tax = taxRoyal
				}
				entry := b.highlight(turn, HighlightTax, []models.PlayerID{effect.Owner})
				entry.Territory = effect.Territory
				entry.Data = map[string]any{"house": effect.Owner, "tax": tax}
				if effect.Fief != "" {
					entry.Data["fief"] = effect.Fief
				}
			case effect.Kind == engine.EventTypeSacrifice && effect.Troops > 0:
				entry := b.highlight(turn, HighlightTroopLoss, []models.PlayerID{effect.Owner})
				entry.Territory = effect.Territory
				entry.Data = map[string]any{"house": effect.Owner, "cause": TroopLossSacrifice, "troops": effect.Troops}
			case effect.Kind == engine.EventTypeSlaughter && effect.Troops > 0 && effect.Reason != engine.SlaughterVoidReason:
				// The slaughtered house loses the troops; Owner played the cards.
				entry := b.highlight(turn, HighlightTroopLoss, []models.PlayerID{effect.VictimOwner})
				entry.Territory = effect.Territory
				entry.Data = map[string]any{"house": effect.VictimOwner, "cause": TroopLossSlaughter, "troops": effect.Troops, "cards": effect.Cards}
			case !b.finished && (effect.Kind == engine.EventTypeDignityRevealed || effect.Kind == engine.EventTypeEonUnmasked) && effect.Dignity != "":
				// A hidden dignity is told only once revealed, while the game runs.
				entry := b.highlight(turn, HighlightDignity, []models.PlayerID{effect.Owner})
				entry.Nobles = []models.NobleCode{effect.Noble}
				entry.Data = map[string]any{"house": effect.Owner, "dignity": effect.Dignity, "revealed": true, "names": []string{effect.NobleName}}
			case effect.Kind == engine.EventTypePlagueDeath:
				causes[effect.Noble] = models.DeathCauseNatural
			case effect.Kind == engine.EventTypeAssassination:
				causes[effect.Noble] = models.DeathCauseAssassination
			}
		}
		plagueKeys := make([][2]string, 0, len(plagueLosses))
		for key := range plagueLosses {
			plagueKeys = append(plagueKeys, key)
		}
		slices.SortFunc(plagueKeys, func(a, b [2]string) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
		for _, key := range plagueKeys {
			house := models.PlayerID(key[0])
			entry := b.highlight(turn, HighlightTroopLoss, []models.PlayerID{house})
			entry.Territory = models.TerritoryID(key[1])
			entry.Data = map[string]any{"house": house, "cause": TroopLossPlague, "troops": plagueLosses[key]}
		}
		for _, combat := range turn.combats {
			entry := b.highlight(turn, HighlightBattle, combat.owners())
			entry.Territory = combat.territory
			entry.Data = map[string]any{"visibility": "general", "outcome": combat.outcome}
			if !combat.exact {
				continue
			}
			entry.Data["visibility"] = "exact"
			forces := []map[string]any{}
			for _, contender := range combat.contenders {
				forces = append(forces, map[string]any{"player": contender.OwnerID, "force": contender.Force, "defender": contender.Defender})
			}
			entry.Data["contenders"] = forces
			if winner := combat.winnerOwner(); winner != "" {
				entry.Data["winner"] = winner
			}
		}
		current := map[models.NobleCode]models.PlayerID{}
		for _, player := range turn.players {
			for _, noble := range player.Nobles {
				current[noble.Code] = noble.Owner
			}
		}
		if position > 0 {
			codes := make([]models.NobleCode, 0, len(previous))
			for code := range previous {
				codes = append(codes, code)
			}
			slices.Sort(codes)
			for _, code := range codes {
				if _, alive := current[code]; alive || executed[code] {
					continue
				}
				entry := b.highlight(turn, HighlightDeath, []models.PlayerID{previous[code]})
				entry.Nobles = []models.NobleCode{code}
				cause := causes[code]
				if known, ok := b.deathCause[code]; ok {
					cause = known
				}
				if cause != "" {
					entry.Data = map[string]any{"cause": cause}
				}
			}
		}
		previous = current
		for _, player := range turn.players {
			if eliminated[player.ID] || player.ControlledAfter > 0 || len(player.Armies) > 0 {
				continue
			}
			eliminated[player.ID] = true
			b.highlight(turn, HighlightElimination, []models.PlayerID{player.ID})
		}
	}
}

// calamityHouses are the houses a calamity of a region concerns, as the
// reports tell them (so, to a running game's viewer, only what the viewer
// sees): the owners of the armies the effects name, of the nobles the plague
// killed or spared, and the houses whose fief or region income lines cover
// the hit territories. A running game does not know the territories of a
// region, so it only matches the territories the effects name.
func (b *chronicleBuilder) calamityHouses(turn chronicleTurn, region models.TerritoryID, kind models.CardKind, noblesBefore map[models.NobleCode]models.PlayerID) []models.PlayerID {
	members := regionTerritories(b.source.State.Regions, region)
	hit := map[models.TerritoryID]bool{region: true}
	for _, id := range members {
		hit[id] = true
	}
	var houses []models.PlayerID
	for _, effect := range turn.effects {
		if effect.Region != region || !effectOfCalamity(effect, kind) {
			continue
		}
		if effect.Territory != "" {
			hit[effect.Territory] = true
		}
		houses = append(houses, effect.Owner)
		if effect.Kind == engine.EventTypePlagueDeath || effect.Kind == engine.EventTypePlagueSurvived {
			houses = append(houses, noblesBefore[effect.Noble])
		}
	}
	for _, line := range turn.income {
		if line.Region == region || slices.ContainsFunc(line.FiefTerritories, func(id models.TerritoryID) bool { return hit[id] }) {
			houses = append(houses, line.Owner)
		}
	}
	return houses
}

// effectOfCalamity tells whether a season effect belongs to the calamity of
// that kind: the effect that applies it, or what it does to armies, nobles and
// villages.
func effectOfCalamity(effect engine.SeasonEffectReport, kind models.CardKind) bool {
	switch effect.Kind {
	case engine.EventTypeCalamityApplied:
		return effect.CardKind == kind
	case engine.EventTypePlagueDeath, engine.EventTypePlagueSurvived:
		return kind == models.CardKindPlague
	case engine.EventTypeFamineLoss:
		return kind == models.CardKindFamine
	case engine.EventTypeBadWeatherLoss, engine.EventTypeBadWeatherBlocked:
		return kind == models.CardKindBadWeather
	}
	return false
}

// winterHighlights reads the foundations, annexations, claims and dignities of
// the winter orders. A hidden dignity (and a D'Eon's identity) is told at the
// turn of its conferral only once the game is finished; while it runs, it is
// told when an inquiry or an unmasking reveals it (see buildHighlights), for
// every viewer, whatever their own hands hold.
func (b *chronicleBuilder) winterHighlights(turn chronicleTurn) {
	if turn.winter == nil {
		return
	}
	for _, investment := range turn.winter.Investments {
		if investment.Outcome != engine.OutcomeSuccess {
			continue
		}
		code := []models.NobleCode{investment.NobleCode}
		switch investment.Kind {
		case engine.EventTypeFiefFounded:
			entry := b.highlight(turn, HighlightFiefFounded, []models.PlayerID{investment.Player})
			entry.Territory, entry.Nobles = investment.Territory, code
			entry.Data = map[string]any{"house": investment.Player, "title": investment.Title, "names": []string{investment.NobleName}}
		case engine.EventTypeFiefAnnexed:
			entry := b.highlight(turn, HighlightAnnexation, []models.PlayerID{investment.Player})
			entry.Territory, entry.Nobles = investment.Territory, code
			entry.Data = map[string]any{"house": investment.Player, "title": investment.Title, "names": []string{investment.NobleName}}
		case engine.EventTypeProsperityFounded:
			if !slices.Contains(newVillageReasons, investment.Reason) {
				continue
			}
			entry := b.highlight(turn, HighlightProsperity, []models.PlayerID{investment.Player})
			entry.Territory = investment.Target
			entry.Data = map[string]any{"reason": investment.Reason, "source": investment.Source}
			if investment.Player != "" {
				entry.Data["house"] = investment.Player
			}
		case engine.EventTypeClaim:
			if investment.Reason != "" {
				continue // a claim lost to a married D'Eon is told by the bastard it makes
			}
			entry := b.highlight(turn, HighlightClaim, []models.PlayerID{investment.Player})
			entry.Nobles = []models.NobleCode{investment.NobleCode, investment.ClaimTarget}
			entry.Data = map[string]any{"house": investment.Player, "names": []string{investment.NobleName, investment.ClaimTargetName}}
		case engine.EventTypeDignity:
			if investment.Dignity.Effect().Hidden && !b.finished {
				continue
			}
			kind := HighlightDignity
			if investment.Dignity == models.DignityBastard {
				kind = HighlightBastard
			}
			entry := b.highlight(turn, kind, []models.PlayerID{investment.Player})
			entry.Nobles = code
			entry.Data = map[string]any{"house": investment.Player, "dignity": investment.Dignity, "names": []string{investment.NobleName}}
			if investment.Reason != "" {
				entry.Data["reason"] = investment.Reason
			}
		case engine.EventTypeEonIdentity:
			if !b.finished {
				continue
			}
			entry := b.highlight(turn, HighlightDignity, []models.PlayerID{investment.Player})
			entry.Nobles = []models.NobleCode{investment.SecretCode}
			entry.Data = map[string]any{"house": investment.Player, "dignity": models.DignityDEon, "names": []string{investment.SecretName}}
		}
	}
}

// captureHighlights reads the nobles a house took hostage: a capture of a free
// noble, not the move of a prisoner to the dungeon.
func (b *chronicleBuilder) captureHighlights(turn chronicleTurn) {
	for _, noble := range turn.nobles {
		if noble.Kind != engine.EventTypeCapture || noble.PreviousStatus != models.NobleStatusFree && noble.PreviousStatus != "" {
			continue
		}
		entry := b.highlight(turn, HighlightHostageCaptured, []models.PlayerID{noble.Captor, noble.Owner})
		entry.Territory = noble.Territory
		entry.Nobles = []models.NobleCode{noble.Code}
		entry.Data = map[string]any{"house": noble.Captor, "victim": noble.Owner, "status": noble.Status, "names": []string{noble.Name}}
	}
}

// electionWinnerOwners is the owner of the elected candidate.
func electionWinnerOwners(election engine.ElectionResult) []models.PlayerID {
	for _, candidate := range election.Candidates {
		if candidate.Noble == election.Winner {
			return []models.PlayerID{candidate.Owner}
		}
	}
	return nil
}

func (b *chronicleBuilder) buildStats() {
	stats := map[models.PlayerID]*chronicleStats{}
	fought := map[models.PlayerID]int{}
	won := map[models.PlayerID]int{}
	for _, player := range b.players {
		entry := &chronicleStats{Player: player}
		for index, value := range b.score[player] {
			if index == 0 || value > entry.PeakScore.Value {
				entry.PeakScore = chroniclePeak{Value: value, Turn: index}
			}
		}
		for index, value := range b.territories[player] {
			if index == 0 || value > entry.PeakTerritories.Value {
				entry.PeakTerritories = chroniclePeak{Value: value, Turn: index}
			}
		}
		stats[player] = entry
	}
	for _, turn := range b.turns {
		for _, fief := range turn.fiefs {
			if fief.Kind != engine.EventTypeFiefConquered {
				continue
			}
			if entry := stats[fief.Owner]; entry != nil {
				entry.FiefsGained++
			}
			if entry := stats[fief.PreviousOwner]; entry != nil {
				entry.FiefsLost++
			}
		}
		for _, marriage := range turn.marriages {
			if marriage.Outcome != engine.OutcomeSuccess {
				continue
			}
			for _, owner := range uniquePlayers(marriage.Owner, marriage.SpouseOwner) {
				if entry := stats[owner]; entry != nil {
					entry.Marriages++
				}
			}
		}
		for _, election := range turn.elections {
			for _, owner := range electionWinnerOwners(election) {
				if entry := stats[owner]; entry != nil {
					entry.ElectionsWon++
				}
			}
		}
		for _, combat := range turn.combats {
			if !combat.exact {
				continue
			}
			for _, owner := range combat.owners() {
				fought[owner]++
			}
			if winner := combat.winnerOwner(); winner != "" {
				won[winner]++
			}
		}
	}
	for _, player := range b.players {
		entry := stats[player]
		if b.finished || b.viewer == models.SpectatorViewer || b.viewer == player {
			entry.BattlesFought, entry.BattlesWon = intPointer(fought[player]), intPointer(won[player])
		}
		b.view.Stats = append(b.view.Stats, *entry)
	}
}

func uniquePlayers(players ...models.PlayerID) []models.PlayerID {
	unique := []models.PlayerID{}
	for _, player := range players {
		if player != "" && !slices.Contains(unique, player) {
			unique = append(unique, player)
		}
	}
	return unique
}

func intPointer(value int) *int { return &value }

// awardCandidate is one contender for an award. Key orders contenders that
// tie on both value and turn; such a tie is no clear laureate.
type awardCandidate struct {
	laureate chronicleLaureate
	value    float64
	turn     int
	key      string
	data     map[string]any
}

// pickAward rules on the contenders: the highest value wins (the lowest when
// lowerWins), the earliest turn breaking a tie. When the two best still tie it
// gives no award, unless the key may settle it (settleByKey).
func pickAward(kind, category string, candidates []awardCandidate, lowerWins, settleByKey bool, runnersUp int) (chronicleAward, bool) {
	if len(candidates) == 0 {
		return chronicleAward{}, false
	}
	slices.SortFunc(candidates, func(a, b awardCandidate) int {
		valueOrder := cmp.Compare(b.value, a.value)
		if lowerWins {
			valueOrder = cmp.Compare(a.value, b.value)
		}
		return cmp.Or(valueOrder, cmp.Compare(a.turn, b.turn), cmp.Compare(a.key, b.key))
	})
	best := candidates[0]
	if len(candidates) > 1 && !settleByKey && candidates[1].value == best.value && candidates[1].turn == best.turn {
		return chronicleAward{}, false
	}
	award := chronicleAward{Kind: kind, Category: category, Laureate: best.laureate, Value: best.value, Turn: best.turn, Data: best.data}
	for _, other := range candidates[1:min(len(candidates), 1+runnersUp)] {
		award.RunnersUp = append(award.RunnersUp, chronicleRunnerUp{Laureate: other.laureate, Value: other.value, Turn: other.turn})
	}
	return award, true
}

func (b *chronicleBuilder) award(kind, category string, candidates []awardCandidate, lowerWins, settleByKey bool) {
	runnersUp := 0
	if category == AwardCategoryPersonage {
		runnersUp = maxRunnersUp
	}
	if award, ok := pickAward(kind, category, candidates, lowerWins, settleByKey, runnersUp); ok {
		b.view.Awards = append(b.view.Awards, award)
	}
}

func (b *chronicleBuilder) nobleLaureate(code models.NobleCode) chronicleLaureate {
	laureate := chronicleLaureate{Noble: code, Sex: b.sexes[code]}
	if known := b.nobles[code]; known != nil {
		laureate.NobleName, laureate.Player = known.name, known.owner
	}
	return laureate
}

// turnIndexOf maps an absolute turn to the index of its report.
func (b *chronicleBuilder) turnIndexOf(absolute int) (int, bool) {
	for _, turn := range b.turns {
		if turn.header.Turn == absolute {
			return turn.index, true
		}
	}
	return 0, false
}

// armyNoble is the noble whose chain moved the army during the turn.
func armyNoble(turn chronicleTurn, army models.ArmyID) models.NobleCode {
	for _, order := range turn.orders {
		if order.army == army && order.noble != "" {
			return order.noble
		}
	}
	return ""
}

func (b *chronicleBuilder) buildAwards() {
	b.personageAwards()
	b.territoryAwards()
	b.houseAwards()
}

// combatEvent is a contested combat as an award lists it.
func (b *chronicleBuilder) combatEvent(turn chronicleTurn, combat chronicleCombat, kind string) chronicleEvent {
	event := chronicleEvent{
		Turn: turn.index, Header: turn.header, Kind: kind, Territory: combat.territory,
		Houses: combat.owners(), Outcome: combat.outcome, Winner: combat.winnerOwner(),
	}
	for _, contender := range combat.contenders {
		if !contender.Defender && contender.OwnerID != "" && !slices.Contains(event.Attackers, contender.OwnerID) {
			event.Attackers = append(event.Attackers, contender.OwnerID)
		}
	}
	slices.Sort(event.Attackers)
	if combat.winner != "" {
		if code := armyNoble(turn, combat.winner); code != "" {
			event.Nobles = []models.NobleCode{code}
		}
	}
	return event
}

// titleEvent is a title obtained as the rising star award lists it.
func titleEvent(turn chronicleTurn, territory models.TerritoryID, title, source string, house models.PlayerID, code models.NobleCode) chronicleEvent {
	event := chronicleEvent{Turn: turn.index, Header: turn.header, Kind: EventTitle, Territory: territory, Title: title, Source: source, Winner: house}
	if code != "" {
		event.Nobles = []models.NobleCode{code}
	}
	return event
}

// chronicleUnion is one marriage of the gallant, with how it ended.
type chronicleUnion struct {
	Turn   int                     `json:"turn"`
	Header models.CalendarPosition `json:"header"`
	// Spouse, SpouseName and House tell the other spouse and their house.
	Spouse     models.NobleCode `json:"spouse"`
	SpouseName string           `json:"spouseName,omitempty"`
	House      models.PlayerID  `json:"house,omitempty"`
	// End is "dissolved", "death" (one of the spouses died) or "ongoing" (still
	// in force when the game ended); EndTurn and EndHeader date the end.
	End       string                   `json:"end"`
	EndTurn   int                      `json:"endTurn,omitempty"`
	EndHeader *models.CalendarPosition `json:"endHeader,omitempty"`
}

// Ends of a marriage.
const (
	UnionDissolved = "dissolved"
	UnionDeath     = "death"
	UnionOngoing   = "ongoing"
)

// marriageRecord is a marriage concluded in the reports, between two nobles.
type marriageRecord struct {
	turn    int
	nobles  [2]models.NobleCode
	names   [2]string
	owners  [2]models.PlayerID
	end     string
	endTurn int
}

// deathIndex is the report index at which a noble is no longer listed: the
// turn of its recorded death, else the report after the last one listing it.
func (b *chronicleBuilder) deathIndex(code models.NobleCode) (int, bool) {
	if index, ok := b.turnIndexOf(b.deathTurn[code]); ok && b.deathTurn[code] != 0 {
		return index, true
	}
	if known := b.nobles[code]; known != nil && known.lastIndex < len(b.turns)-1 {
		return known.lastIndex + 1, true
	}
	return 0, false
}

// deathPlace is where and by whose hand a noble died, as far as the reports
// and the lineage tell: the territory of the effect that killed it, else the
// last one it stood on, and the house that played the card that killed it.
func (b *chronicleBuilder) deathPlace(code models.NobleCode, index int) (models.TerritoryID, models.PlayerID) {
	place := models.TerritoryID("")
	if known := b.nobles[code]; known != nil {
		place = known.territory
	}
	var by models.PlayerID
	for _, removed := range b.source.State.RemovedNobles {
		if models.NobleCode(removed.Code) == code && removed.Cause == models.DeathCauseAssassination {
			by = removed.Author
		}
	}
	turn := b.turns[index]
	for _, effect := range turn.effects {
		if effect.Noble == code && effect.Territory != "" {
			place = effect.Territory
		}
		if effect.Noble == code && effect.Kind == engine.EventTypeJustice {
			by = effect.Owner
		}
	}
	if b.deathCause[code] == models.DeathCauseSlaughter {
		victim := b.nobles[code]
		for _, effect := range turn.effects {
			if effect.Kind == engine.EventTypeSlaughter && effect.Territory == place && victim != nil && effect.VictimOwner == victim.owner {
				by = effect.Owner
			}
		}
	}
	return place, by
}

func (b *chronicleBuilder) personageAwards() {
	wins := map[models.NobleCode][]chronicleEvent{}   // the combats won under a noble
	titles := map[models.NobleCode][]chronicleEvent{} // the titles obtained
	var records []*marriageRecord
	open := map[marriageKey]*marriageRecord{}
	hiddenFrom := map[models.NobleCode]int{}
	hiddenDignities := map[models.NobleCode][]models.Dignity{}
	revealedAt := map[models.NobleCode]int{}
	for _, turn := range b.turns {
		for _, combat := range turn.combats {
			if combat.winner == "" {
				continue
			}
			if code := armyNoble(turn, combat.winner); code != "" {
				wins[code] = append(wins[code], b.combatEvent(turn, combat, EventVictory))
			}
		}
		for _, marriage := range turn.marriages {
			key := newMarriageKey(marriage.Noble, marriage.Spouse)
			switch marriage.Outcome {
			case engine.OutcomeSuccess:
				record := &marriageRecord{
					turn: turn.index, nobles: [2]models.NobleCode{marriage.NobleCode, marriage.SpouseCode},
					names: [2]string{marriage.NobleName, marriage.SpouseName}, owners: [2]models.PlayerID{marriage.Owner, marriage.SpouseOwner},
				}
				records = append(records, record)
				open[key] = record
			case engine.OutcomeDissolved:
				if record := open[key]; record != nil {
					record.end, record.endTurn = UnionDissolved, turn.index
					delete(open, key)
				}
			}
		}
		for _, fief := range turn.fiefs {
			if fief.Kind == engine.EventTypeFiefConquered && fief.Noble != "" {
				code := b.idToCode[fief.Noble]
				titles[code] = append(titles[code], titleEvent(turn, fief.Capital, string(fief.Title), TitleSourceConquest, fief.Owner, code))
			}
		}
		for _, election := range turn.elections {
			if election.Winner != "" {
				code := b.idToCode[election.Winner]
				house := models.PlayerID("")
				if owners := electionWinnerOwners(election); len(owners) > 0 {
					house = owners[0]
				}
				titles[code] = append(titles[code], titleEvent(turn, election.Seat, string(election.Kind), TitleSourceElection, house, code))
			}
		}
		if turn.winter != nil {
			for _, investment := range turn.winter.Investments {
				if investment.NobleCode == "" {
					continue
				}
				switch investment.Kind {
				case engine.EventTypeFiefAssigned, engine.EventTypeFiefGranted, engine.EventTypeFiefAutoAssigned:
					titles[investment.NobleCode] = append(titles[investment.NobleCode], titleEvent(turn, investment.Territory, string(investment.Title), TitleSourceAssignment, investment.Player, investment.NobleCode))
				case engine.EventTypeFiefFounded:
					titles[investment.NobleCode] = append(titles[investment.NobleCode], titleEvent(turn, investment.Territory, string(investment.Title), TitleSourceFoundation, investment.Player, investment.NobleCode))
				case engine.EventTypeDignity:
					if investment.Dignity.Effect().Hidden {
						if _, known := hiddenFrom[investment.NobleCode]; !known {
							hiddenFrom[investment.NobleCode] = turn.index
						}
						if !slices.Contains(hiddenDignities[investment.NobleCode], investment.Dignity) {
							hiddenDignities[investment.NobleCode] = append(hiddenDignities[investment.NobleCode], investment.Dignity)
						}
					}
				case engine.EventTypeEonIdentity:
					if _, known := hiddenFrom[investment.NobleCode]; !known {
						hiddenFrom[investment.NobleCode] = turn.index
					}
					if !slices.Contains(hiddenDignities[investment.NobleCode], models.DignityDEon) {
						hiddenDignities[investment.NobleCode] = append(hiddenDignities[investment.NobleCode], models.DignityDEon)
					}
				}
			}
		}
		for _, effect := range turn.effects {
			if effect.Kind == engine.EventTypeEonUnmasked || effect.Kind == engine.EventTypeDignityRevealed {
				if _, known := revealedAt[effect.Noble]; !known {
					revealedAt[effect.Noble] = turn.index
				}
			}
		}
	}
	// A marriage still in force ends with the death of a spouse, else it lasts.
	for _, record := range records {
		if record.end != "" {
			continue
		}
		record.end = UnionOngoing
		end := -1
		for _, code := range record.nobles {
			if index, dead := b.deathIndex(code); dead && index >= record.turn && (end < 0 || index < end) {
				end = index
			}
		}
		if end >= 0 {
			record.end, record.endTurn = UnionDeath, end
		}
	}
	unions := map[models.NobleCode][]chronicleUnion{}
	for _, record := range records {
		for side, code := range record.nobles {
			other := 1 - side
			union := chronicleUnion{
				Turn: record.turn, Header: b.turns[record.turn].header, Spouse: record.nobles[other], SpouseName: record.names[other],
				House: record.owners[other], End: record.end,
			}
			if record.end != UnionOngoing {
				header := b.turns[record.endTurn].header
				union.EndTurn, union.EndHeader = record.endTurn, &header
			}
			unions[code] = append(unions[code], union)
		}
	}

	// Sword of honor: the noble who led the armies to the most won combats. The
	// award lists every one of them.
	var candidates []awardCandidate
	for code, events := range wins {
		candidates = append(candidates, awardCandidate{
			laureate: b.nobleLaureate(code), value: float64(len(events)), turn: events[len(events)-1].Turn, key: string(code),
			data: map[string]any{"events": events},
		})
	}
	b.award(AwardSwordOfHonor, AwardCategoryPersonage, candidates, false, false)

	// Rising star: the noble recruited during the game who got a title or won a
	// combat the soonest after being placed. A noble placed at the start (listed
	// by the first report) has no recruitment turn and does not compete. The award
	// tells that first feat: the combat won (where, against whom) or the title.
	candidates = nil
	for code, known := range b.nobles {
		if known.firstIndex == 0 {
			continue
		}
		placed := b.turns[known.firstIndex].header.Turn
		var feat *chronicleEvent
		for _, feats := range [][]chronicleEvent{wins[code], titles[code]} {
			for _, event := range feats {
				if b.turns[event.Turn].header.Turn >= placed && (feat == nil || event.Turn < feat.Turn) {
					feat = &event
				}
			}
		}
		if feat != nil {
			candidates = append(candidates, awardCandidate{
				laureate: b.nobleLaureate(code), value: float64(b.turns[feat.Turn].header.Turn - placed), turn: feat.Turn, key: string(code),
				data: map[string]any{"placedTurn": placed, "feat": *feat},
			})
		}
	}
	b.award(AwardRisingStar, AwardCategoryPersonage, candidates, true, false)

	// Last breath: the most notable death. A killing (assassination, sacrifice,
	// slaughter, execution) outweighs a death of want (famine, revolt, martyr);
	// the earliest then settles a tie. A natural death is no notable one.
	candidates = nil
	for code, cause := range b.deathCause {
		weight := 0.0
		switch cause {
		case models.DeathCauseAssassination, models.DeathCauseSacrifice, models.DeathCauseSlaughter, models.DeathCauseExecution:
			weight = 2
		case models.DeathCauseFamine, models.DeathCauseRevolt, models.DeathCauseMartyr:
			weight = 1
		default:
			continue
		}
		index, ok := b.turnIndexOf(b.deathTurn[code])
		if !ok || b.nobles[code] == nil {
			continue
		}
		data := map[string]any{"cause": cause}
		place, by := b.deathPlace(code, index)
		if place != "" {
			data["territory"] = place
		}
		if by != "" {
			data["by"] = by
		}
		candidates = append(candidates, awardCandidate{laureate: b.nobleLaureate(code), value: weight, turn: index, key: string(code), data: data})
	}
	b.award(AwardLastBreath, AwardCategoryPersonage, candidates, false, true)

	// Gallant: the noble with the most marriages concluded, dissolved or not.
	// The award lists the spouses, with the date and the end of each marriage.
	candidates = nil
	for code, list := range unions {
		if len(list) >= minMarriagesGallant {
			candidates = append(candidates, awardCandidate{
				laureate: b.nobleLaureate(code), value: float64(len(list)), turn: list[len(list)-1].Turn, key: string(code),
				data: map[string]any{"marriages": list},
			})
		}
	}
	b.award(AwardGallant, AwardCategoryPersonage, candidates, false, false)

	// Masked lady: the lady whose hidden dignity stayed hidden the longest, from
	// the turn it was conferred to its reveal, her death, or the end of the game.
	// The award names the dignities she carried.
	candidates = nil
	last := len(b.turns) - 1
	for code, from := range hiddenFrom {
		end, how := last, MaskEndOfGame
		if index, revealed := revealedAt[code]; revealed {
			end, how = index, MaskRevealed
		} else if index, dead := b.turnIndexOf(b.deathTurn[code]); dead && b.deathTurn[code] != 0 {
			end, how = index, MaskDeath
		}
		if end <= from || b.nobles[code] == nil {
			continue
		}
		candidates = append(candidates, awardCandidate{
			laureate: b.nobleLaureate(code), value: float64(end - from), turn: from, key: string(code),
			data: map[string]any{"dignities": hiddenDignities[code], "until": end, "end": how},
		})
	}
	b.award(AwardMaskedLady, AwardCategoryPersonage, candidates, false, false)
}

// Ends of a masked lady's secret.
const (
	MaskRevealed  = "revealed"
	MaskDeath     = "death"
	MaskEndOfGame = "end_of_game"
)

// fiefLedger is what the reports tell of one fief, by its capital.
type fiefLedger struct {
	territories []models.TerritoryID
	title       models.FiefTitle
	owner       models.PlayerID
	rent        int
	rentTurn    int
	handovers   []chronicleEvent
	occupied    map[int]chronicleEvent // by turn index: one event per turn occupied
}

func (b *chronicleBuilder) territoryAwards() {
	combats := map[models.TerritoryID][]chronicleEvent{} // every contested combat of a territory
	attacks := map[models.TerritoryID][]chronicleEvent{} // those where an army attacked a defender
	changes := map[models.TerritoryID][]chronicleEvent{} // every change of hands of a territory
	lost := map[models.TerritoryID]bool{}
	fiefs := map[models.TerritoryID]*fiefLedger{}
	ledger := func(capital models.TerritoryID) *fiefLedger {
		if fiefs[capital] == nil {
			fiefs[capital] = &fiefLedger{occupied: map[int]chronicleEvent{}}
		}
		return fiefs[capital]
	}
	type calamityHit struct {
		turn   int
		region models.TerritoryID
		kind   models.CardKind
	}
	var calamities []calamityHit
	for _, turn := range b.turns {
		for _, combat := range turn.combats {
			event := b.combatEvent(turn, combat, EventCombat)
			combats[combat.territory] = append(combats[combat.territory], event)
			if combat.defended() {
				attacks[combat.territory] = append(attacks[combat.territory], event)
			}
		}
		for _, move := range turn.moves {
			if move.Kind == engine.EventTypeControlChanged && move.Territory != "" {
				reason := "army"
				if move.Reason != "" {
					reason = move.Reason
				}
				for _, entry := range turn.fiefs {
					if entry.Kind == engine.EventTypeFiefConquered && entry.Capital == move.Territory && entry.Reason != "" {
						reason = entry.Reason
					}
				}
				changes[move.Territory] = append(changes[move.Territory], chronicleEvent{
					Turn: turn.index, Header: turn.header, Kind: EventHandover, Territory: move.Territory,
					From: move.PreviousOwner, To: move.Owner, Reason: reason,
				})
				if move.PreviousOwner != "" {
					lost[move.Territory] = true
				}
			}
		}
		for _, line := range turn.income {
			if line.Fief == "" || line.Kind != engine.IncomeKindRent {
				continue
			}
			fief := ledger(line.Fief)
			fief.rent += line.Credited
			fief.rentTurn = turn.index
			fief.title, fief.owner = line.Title, line.Owner
			if len(line.FiefTerritories) > 0 {
				fief.territories = line.FiefTerritories
			}
		}
		for _, entry := range turn.fiefs {
			switch entry.Kind {
			case engine.EventTypeFiefConquered:
				fief := ledger(entry.Capital)
				fief.handovers = append(fief.handovers, chronicleEvent{
					Turn: turn.index, Header: turn.header, Kind: EventHandover, Territory: entry.Capital,
					From: entry.PreviousOwner, To: entry.Owner, Reason: cmp.Or(entry.Reason, "army"),
				})
				if len(entry.Territories) > 0 {
					fief.territories = entry.Territories
				}
			case engine.EventTypeFiefMemberOccupied:
				if fief := ledger(entry.Capital); fief.occupied[turn.index].Kind == "" {
					fief.occupied[turn.index] = chronicleEvent{
						Turn: turn.index, Header: turn.header, Kind: EventOccupation, Territory: entry.Territory,
						From: entry.Owner, To: entry.Occupant,
					}
				}
			}
		}
		seen := map[[2]string]bool{}
		for _, effect := range turn.effects {
			key := [2]string{string(effect.Region), string(effect.CardKind)}
			if effect.Kind == engine.EventTypeCalamityApplied && effect.CardKind.IsCalamity() && !seen[key] {
				seen[key] = true
				calamities = append(calamities, calamityHit{turn: turn.index, region: effect.Region, kind: effect.CardKind})
			}
		}
	}

	var candidates []awardCandidate
	for territory, events := range combats {
		if len(events) >= minContestedCombats {
			candidates = append(candidates, awardCandidate{
				laureate: chronicleLaureate{Territory: territory}, value: float64(len(events)), turn: events[len(events)-1].Turn, key: string(territory),
				data: map[string]any{"events": events},
			})
		}
	}
	b.award(AwardFieldOfMars, AwardCategoryTerritory, candidates, false, false)

	candidates = nil
	for territory, events := range changes {
		if len(events) >= minChangesOfHands {
			holder := events[len(events)-1].To
			candidates = append(candidates, awardCandidate{
				laureate: chronicleLaureate{Territory: territory, Player: holder}, value: float64(len(events)), turn: events[len(events)-1].Turn, key: string(territory),
				data: map[string]any{"events": events},
			})
		}
	}
	b.award(AwardWanderingBanner, AwardCategoryTerritory, candidates, false, false)

	candidates = nil
	for territory, events := range attacks {
		if len(events) >= minAttacksRampart && !lost[territory] {
			candidates = append(candidates, awardCandidate{
				laureate: chronicleLaureate{Territory: territory}, value: float64(len(events)), turn: events[len(events)-1].Turn, key: string(territory),
				data: map[string]any{"events": events},
			})
		}
	}
	b.award(AwardUnbreachedRampart, AwardCategoryTerritory, candidates, false, false)

	candidates = nil
	for capital, fief := range fiefs {
		if fief.rent > 0 {
			candidates = append(candidates, awardCandidate{
				laureate: chronicleLaureate{Territory: capital, Player: fief.owner}, value: float64(fief.rent), turn: fief.rentTurn, key: string(capital),
				data: map[string]any{"title": fief.title},
			})
		}
	}
	b.award(AwardLandOfPlenty, AwardCategoryTerritory, candidates, false, false)

	// Cursed fief: each of the three ills (calamities that hit a region holding
	// one of its territories, changes of hands, turns spent occupied) is divided
	// by the worst fief's, and the three shares are added up. A fief needs at
	// least minCursedRawEvents ills in all to be cursed.
	type ills struct{ calamities, handovers, occupied int }
	tally := map[models.TerritoryID]ills{}
	listed := map[models.TerritoryID][]chronicleEvent{} // the events behind each tally
	worst := ills{}
	for capital, fief := range fiefs {
		count := ills{handovers: len(fief.handovers), occupied: len(fief.occupied)}
		events := slices.Clone(fief.handovers)
		for _, event := range fief.occupied {
			events = append(events, event)
		}
		for _, hit := range calamities {
			region := regionTerritories(b.source.State.Regions, hit.region)
			if slices.ContainsFunc(fief.territories, func(id models.TerritoryID) bool { return slices.Contains(region, id) }) {
				count.calamities++
				events = append(events, chronicleEvent{Turn: hit.turn, Header: b.turns[hit.turn].header, Kind: EventCalamity, Territory: hit.region, Calamity: hit.kind})
			}
		}
		slices.SortStableFunc(events, func(x, y chronicleEvent) int { return cmp.Compare(x.Turn, y.Turn) })
		listed[capital] = events
		tally[capital] = count
		worst = ills{max(worst.calamities, count.calamities), max(worst.handovers, count.handovers), max(worst.occupied, count.occupied)}
	}
	share := func(value, worst int) float64 {
		if worst == 0 {
			return 0
		}
		return float64(value) / float64(worst)
	}
	candidates = nil
	for capital, count := range tally {
		if count.calamities+count.handovers+count.occupied < minCursedRawEvents {
			continue
		}
		normalized := share(count.calamities, worst.calamities) + share(count.handovers, worst.handovers) + share(count.occupied, worst.occupied)
		fief := fiefs[capital]
		candidates = append(candidates, awardCandidate{
			laureate: chronicleLaureate{Territory: capital, Player: fief.owner},
			value:    math.Round(normalized*chronicleScoreFactor) / chronicleScoreFactor, turn: max(fief.rentTurn, lastKey(fief.occupied)), key: string(capital),
			data: map[string]any{"calamities": count.calamities, "handovers": count.handovers, "turnsOccupied": count.occupied, "events": listed[capital]},
		})
	}
	b.award(AwardCursedFief, AwardCategoryTerritory, candidates, false, false)
}

func lastKey(set map[int]chronicleEvent) int {
	last := 0
	for key := range set {
		last = max(last, key)
	}
	return last
}

func (b *chronicleBuilder) houseAwards() {
	var phoenix, wheel []awardCandidate
	for _, player := range b.players {
		series := b.score[player]
		if len(series) < 2 {
			continue
		}
		low, high := 0, 0
		for index, value := range series {
			if value < series[low] {
				low = index
			}
			if value > series[high] {
				high = index
			}
		}
		end := series[len(series)-1]
		if recovery := end - series[low]; recovery > 0 {
			phoenix = append(phoenix, awardCandidate{
				laureate: chronicleLaureate{Player: player}, value: float64(recovery), turn: low, key: string(player),
				data: map[string]any{"from": series[low], "to": end},
			})
		}
		if fall := series[high] - end; fall > 0 {
			wheel = append(wheel, awardCandidate{
				laureate: chronicleLaureate{Player: player}, value: float64(fall), turn: high, key: string(player),
				data: map[string]any{"from": series[high], "to": end},
			})
		}
	}
	b.award(AwardPhoenix, AwardCategoryHouse, phoenix, false, false)
	b.award(AwardWheelOfFortune, AwardCategoryHouse, wheel, false, false)

	// Kingmaker: the house that most often voted for the winning candidate of an
	// election without being its house. The ballots are public.
	votes := map[models.PlayerID][]chronicleEvent{}
	for _, turn := range b.turns {
		for _, election := range turn.elections {
			owners := electionWinnerOwners(election)
			if election.Winner == "" || len(owners) == 0 {
				continue
			}
			for _, ballot := range election.Ballots {
				if ballot.Noble == election.Winner && ballot.Player != owners[0] {
					event := chronicleEvent{
						Turn: turn.index, Header: turn.header, Kind: EventElection, Territory: election.Seat, Office: string(election.Kind),
						Winner: owners[0], Nobles: []models.NobleCode{b.idToCode[election.Winner]}, Voices: ballot.Voices,
					}
					for _, candidate := range election.Candidates {
						if candidate.Noble == election.Winner {
							event.CandidateName = candidate.NobleName
						}
					}
					votes[ballot.Player] = append(votes[ballot.Player], event)
				}
			}
		}
	}
	var kings []awardCandidate
	for player, events := range votes {
		kings = append(kings, awardCandidate{
			laureate: chronicleLaureate{Player: player}, value: float64(len(events)), turn: events[len(events)-1].Turn, key: string(player),
			data: map[string]any{"events": events},
		})
	}
	b.award(AwardKingmaker, AwardCategoryHouse, kings, false, false)
}
