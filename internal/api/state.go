package api

import (
	"encoding/json"
	"maps"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// StateView is the state.json representation served to the frontend. It keeps
// dynamic entities nested under their territory instead of serializing the
// storage-oriented GameState directly, and includes the public calendar and
// score snapshot.
type StateView struct {
	// CalendarPosition is flattened (turn, calendarTurn, year, season, phase).
	// On the candidacy turn (the call to candidacies before a winter with an
	// election) Season is winter, Year the year of that winter and Phase
	// "candidacy".
	models.CalendarPosition
	YearCount int `json:"yearCount"`
	// Candidacies are the candidacies declared so far, public; they exist from
	// the end of the candidacy turn to the end of the winter.
	Candidacies []CandidacyView                           `json:"candidacies,omitempty"`
	Scores      map[models.PlayerID]engine.ScoreBreakdown `json:"scores"`
	Victory     engine.VictoryStatus                      `json:"victory"`
	Finished    bool                                      `json:"finished"`
	Winner      *models.PlayerID                          `json:"winner,omitempty"`
	// Winners lists every major winner (two spouses for a joint victory);
	// MinorWinner is the player granted the minor victory, if any.
	Winners     []models.PlayerID `json:"winners,omitempty"`
	MinorWinner *models.PlayerID  `json:"minorWinner,omitempty"`
	Players     []PlayerView      `json:"players"`
	Territories []TerritoryView   `json:"territories"`
	Nobles      []NobleView       `json:"nobles"`
	Fiefs       []FiefView        `json:"fiefs"`
	Marriages   []MarriageView    `json:"marriages"`
	// Deceased lists the nobles removed from the game, so the lineage can
	// still show them and the marriages they were part of.
	Deceased []DeceasedView `json:"deceased"`
	Claims   []ClaimView    `json:"claims"`
	// Bishoprics lists every bishopric (the regions of the map) with its
	// bishop, and Cardinals, Pope and Excommunicated give the other religious
	// standings; all are public (specs/religieux.md).
	Bishoprics     []BishopricView       `json:"bishoprics"`
	Cardinals      []models.NobleCode    `json:"cardinals"`
	Pope           *models.NobleCode     `json:"pope,omitempty"`
	Excommunicated []ExcommunicationView `json:"excommunicated"`
	// King is the noble who holds the crown, absent while the throne is
	// vacant; it is public (specs/politique.md § Roi).
	King *models.NobleCode `json:"king,omitempty"`
	// Queen is the noble who holds the queen's title, a dowager queen included
	// (the widow of a king while no married king is in place); QueenDowager
	// tells she is not the spouse of the king in place.
	Queen        *models.NobleCode `json:"queen,omitempty"`
	QueenDowager bool              `json:"queenDowager,omitempty"`
	// HandLimit is special_orders.hand_limit: the cap on the cards a player
	// holds, special-orders hand and noble hand together.
	HandLimit        int               `json:"handLimit"`
	SpecialHand      []models.CardKind `json:"specialHand"`
	NobleHand        []NobleCardView   `json:"nobleHand"`
	NobleDeckSize    int               `json:"nobleDeckSize"`
	NobleDiscardSize int               `json:"nobleDiscardSize"`
	// SpecialDeckSize is the number of cards left in the draw pile of the
	// shared special deck (bonus cards and calamities together).
	SpecialDeckSize int `json:"specialDeckSize"`
	// SpecialDeckCards and NobleDeckCards list the whole content of each shared
	// deck (draw pile, discard pile, hands, cards in play and the reserve), by card kind: the
	// same for every viewer, and independent of where each card lies. The noble
	// deck changes when a noble dies: its card leaves and a new one replaces it.
	SpecialDeckCards []SpecialDeckEntryView `json:"specialDeckCards"`
	NobleDeckCards   []NobleDeckEntryView   `json:"nobleDeckCards"`
	// CalamityForecast lists, in winter, the next calamity cards of the draw
	// pile that a free astrologue of the viewer reveals (specs/dames.md
	// § Astrologue). It is private to that player.
	CalamityForecast []models.CardKind `json:"calamityForecast,omitempty"`
	// OpenElections lists, in winter, the elections the registry frozen at
	// the start of the winter holds, with the viewer's own voices and eligible
	// nobles (see engine.ForecastWinterElections). Ballots are never part of
	// it.
	OpenElections []engine.OpenElection `json:"openElections,omitempty"`
	// WinterAids lists, in winter, the possible winter orders of the viewer
	// (papal sanctions, cardinal purchase, fief sites) with their prices.
	WinterAids *engine.WinterAids `json:"winterAids,omitempty"`
	// TroopCaps gives every house its troop cap, its troop total and, in winter,
	// the troops marked for demobilization per army (specs/plafond-troupes.md).
	// Armies being public, so are the marks.
	TroopCaps map[models.PlayerID]engine.TroopCapStatus `json:"troopCaps"`
	// RevoltTargets lists, outside winter, the territories a Révolte card can
	// be played on (a public rule: famine, recent tax or trial in the region,
	// or a player army that starved last turn).
	RevoltTargets []models.TerritoryID `json:"revoltTargets,omitempty"`
	// AppeasementCostBase is the base of the paid revolt appeasement price:
	// base^size R for a rebel army of that size.
	AppeasementCostBase int                         `json:"appeasementCostBase,omitempty"`
	ActiveRegionEffects []models.ActiveRegionEffect `json:"activeRegionEffects"`
	// ForecastEffects explains the income, mill and ration projections: the
	// weather effects they apply, with the viewer's drafted bonus cards in a
	// projection response (see engine.ForecastWeatherEffects).
	ForecastEffects []engine.ForecastEffect     `json:"forecastEffects"`
	Announcements   []engine.AnnouncementReport `json:"announcements"`
	// SupplyGrid feeds the grid and supply line map layers with the grids of
	// every player, the cells an enemy army cuts, the mill destinations and
	// the supply lines of the armies (see engine.ForecastSupplyWith). In
	// winter it carries the grids and cuts only, no mill or supply line.
	SupplyGrid *engine.SupplyGridForecast `json:"supplyGrid,omitempty"`
}

// PlayerView contains the public player metadata needed by the hotseat
// selector. Player-specific filtering is a future server concern.
// ProjectedIncome is the territory income the player would receive on the
// next action turn if nothing changes, including the calamity already
// scheduled for the season (see engine.ForecastIncome). ProjectedMillIncome is
// the separate mill production their own settlements and self-supplied mills
// would receive over the same turn (see engine.ForecastMillIncome): it is not
// included in ProjectedIncome since mills do not route through the capital
// and, since #195, each mill credits exactly one destination.
// ProjectedConsumption and ArmiesAtRisk are the equivalent projection for
// ravitaillement: the net rations every army the player controls will draw
// from stock or the supply network beyond what its own territory already
// produces for it, and the ones that would starve if nothing changes before
// resolution (see engine.ForecastFamineRisk). Both are zero-valued in
// winter, since ravitaillement never happens then.
type PlayerView struct {
	ID    models.PlayerID `json:"id"`
	Name  string          `json:"name"`
	Color string          `json:"color"`
	Arms  *models.Arms    `json:"arms,omitempty"`
	// EmbassyTokens is the house's embassy tokens, which a card gift spends:
	// public, like the identifier ID the gift order names (G KIND ID).
	EmbassyTokens int `json:"embassyTokens"`
	// NobleCount, NobleLimit and NobleLimitMax are the house's nobles, its
	// current cap (raised by its bastards) and the highest cap the balance
	// allows: public, like the nobles themselves.
	NobleCount          int                 `json:"nobleCount"`
	NobleLimit          int                 `json:"nobleLimit"`
	NobleLimitMax       int                 `json:"nobleLimitMax"`
	CapitalTerritory    *models.TerritoryID `json:"capitalTerritory,omitempty"`
	ProjectedIncome     int                 `json:"projectedIncome"`
	ProjectedMillIncome int                 `json:"projectedMillIncome"`
	// ProjectedRoyalRent is the rent of the king or of the queen the player
	// would receive this turn (see engine.ForecastRoyalRent).
	ProjectedRoyalRent   int `json:"projectedRoyalRent,omitempty"`
	ProjectedConsumption int `json:"projectedConsumption"`
	// ConsumingArmies details ProjectedConsumption: one line per army drawing
	// rations from a stock or the supply network, largest first. Their
	// rations sum to ProjectedConsumption.
	ConsumingArmies []ArmyConsumptionView `json:"consumingArmies,omitempty"`
	ArmiesAtRisk    []ArmyRiskView        `json:"armiesAtRisk,omitempty"`
	// Succession lists the codes of the player's living nobles in line of
	// succession order (specs/succession.md § Lignée).
	Succession []models.NobleCode `json:"succession"`
}

// ArmyConsumptionView is the public shape of engine.ArmyConsumption.
type ArmyConsumptionView struct {
	TerritoryID models.TerritoryID `json:"territoryId"`
	Size        int                `json:"size"`
	Rations     int                `json:"rations"`
}

// ArmyRiskView is the public shape of engine.ArmyFamineRisk: one army the
// famine risk forecast flags as starving, addressed by its territory the
// way the rest of the frontend addresses armies.
type ArmyRiskView struct {
	TerritoryID models.TerritoryID `json:"territoryId"`
	Size        int                `json:"size"`
	Deficit     int                `json:"deficit"`
	// SuppliedStrength and ExpectedLoss mirror engine.ArmyFamineRisk.
	SuppliedStrength      int              `json:"suppliedStrength"`
	ExpectedLoss          int              `json:"expectedLoss"`
	PillageInfrastructure models.InfraType `json:"pillageInfrastructure,omitempty"`
	SavedByPillage        bool             `json:"savedByPillage,omitempty"`
}

// TerritoryView is the live state displayed on one map territory.
// ProjectedIncome and IncomeDestination back the territory detail panel's
// "rapporte X R à YYY" line; IncomeDestination is empty when the income
// would be lost (see engine.ForecastTerritoryIncome). MillProduction and
// MillDestination are the equivalent projection for a mill on this
// territory (see engine.ForecastMillProduction): MillDestination is this
// same territory when no eligible village or castle lies within supply
// range and the mill stocks itself instead (see engine.millRecipient).
type TerritoryView struct {
	ID                models.TerritoryID  `json:"id"`
	Owner             *models.PlayerID    `json:"owner"`
	Resources         int                 `json:"resources"`
	Army              *ArmyView           `json:"army"`
	Infrastructures   []InfraView         `json:"infrastructures"`
	ProjectedIncome   int                 `json:"projectedIncome,omitempty"`
	IncomeDestination *models.TerritoryID `json:"incomeDestination,omitempty"`
	MillProduction    int                 `json:"millProduction,omitempty"`
	MillDestination   *models.TerritoryID `json:"millDestination,omitempty"`
}

// ArmyView contains the visible owner, size, and current chain of an army. Its
// ID is an internal storage detail: the frontend addresses an army by territory.
// The current v1 endpoint exposes every chain; server-side player filtering is
// tracked as a later online feature. Starving mirrors models.Army.Starving:
// set by last turn's ravitaillement when this army's demand went unmet, it
// fights at no more than StarvingStrength this turn until ravitaillement
// re-evaluates it at the turn's own end (#208).
type ArmyView struct {
	Owner    models.PlayerID `json:"owner"`
	Size     int             `json:"size"`
	Chain    *ChainView      `json:"chain"`
	Starving bool            `json:"starving,omitempty"`
	// StarvingStrength is the force ceiling of a starving army.
	StarvingStrength int `json:"starvingStrength,omitempty"`
}

// ChainView is the public, code-addressed representation of an active chain.
// It intentionally omits storage IDs for the chain, its orders, and its army.
type ChainView struct {
	Noble        models.NobleCode `json:"noble"`
	CurrentIndex int              `json:"currentIndex"`
	Orders       []OrderView      `json:"orders"`
	Visibility   string           `json:"visibility,omitempty"`
}

// MarshalJSON keeps the public chain shape compact while making an existing
// but undisclosed chain distinguishable from an absent chain. The zero-value
// visibility is retained for the legacy global hotseat projection.
func (view ChainView) MarshalJSON() ([]byte, error) {
	if view.Visibility == "hidden" {
		return json.Marshal(struct {
			Visibility string `json:"visibility"`
		}{Visibility: view.Visibility})
	}
	return json.Marshal(struct {
		Noble        models.NobleCode `json:"noble"`
		CurrentIndex int              `json:"currentIndex"`
		Orders       []OrderView      `json:"orders"`
		Visibility   string           `json:"visibility,omitempty"`
	}{
		Noble:        view.Noble,
		CurrentIndex: view.CurrentIndex,
		Orders:       view.Orders,
		Visibility:   view.Visibility,
	})
}

// OrderView is one public order. Territory and noble references use their
// trigrams instead of internal IDs so the frontend can address map entities.
type OrderView struct {
	Type             models.OrderType                          `json:"type"`
	Position         models.TerritoryID                        `json:"position"`
	Targets          []models.TerritoryID                      `json:"targets,omitempty"`
	Counts           []int                                     `json:"counts,omitempty"`
	NobleAssignments map[models.TerritoryID][]models.NobleCode `json:"nobleAssignments,omitempty"`
	// Legs is where a maneuver sends its troops, nobles and order sheet (see
	// engine.PlanManeuver); the map only draws it.
	Legs    []ManeuverLegView  `json:"legs,omitempty"`
	Liaison models.LiaisonMode `json:"liaison"`
	Amount  int                `json:"amount,omitempty"`
	// Stake is the troops an attack wagers (specs/sacrifice.md).
	Stake int `json:"stake,omitempty"`
	// Path is the route of a transfer order, from the sending position to
	// the destination.
	Path []models.TerritoryID `json:"path,omitempty"`
}

// ManeuverLegView is what one destination of a maneuver receives: the troops,
// the codes of the nobles that travel with them (AnyNobles when a "*" takes
// nobles that are not known yet) and whether the order sheet follows the group.
type ManeuverLegView struct {
	Target       models.TerritoryID `json:"target"`
	Troops       int                `json:"troops"`
	Nobles       []models.NobleCode `json:"nobles,omitempty"`
	AnyNobles    bool               `json:"anyNobles,omitempty"`
	CarriesChain bool               `json:"carriesChain,omitempty"`
}

func projectLegs(legs []engine.ManeuverLeg) []ManeuverLegView {
	if len(legs) == 0 {
		return nil
	}
	views := make([]ManeuverLegView, len(legs))
	for index, leg := range legs {
		views[index] = ManeuverLegView{
			Target:       leg.Target,
			Troops:       leg.Troops,
			Nobles:       append([]models.NobleCode(nil), leg.Nobles...),
			AnyNobles:    leg.AnyNobles,
			CarriesChain: leg.CarriesChain,
		}
	}
	return views
}

// InfraView contains the visible kind and level of an infrastructure.
// Fortified is only ever true on a village (#193): a village fortified
// through C C keeps its type but gains a castle's defensive bonus.
type InfraView struct {
	Type      models.InfraType `json:"type"`
	Level     int              `json:"level"`
	Fortified bool             `json:"fortified,omitempty"`
	// Ruined marks a pillaged castle or an unfortified level-0 village.
	Ruined bool `json:"ruined,omitempty"`
}

// NobleView contains the visible identity, code, status, owner, and location
// of a noble.
type NobleView struct {
	ID   models.NobleID   `json:"id"`
	Code models.NobleCode `json:"code"`
	Name string           `json:"name"`
	// FirstName is the noble's first name alone, for short labels.
	FirstName string             `json:"firstName"`
	Owner     models.PlayerID    `json:"owner"`
	Location  models.TerritoryID `json:"location"`
	Status    models.NobleStatus `json:"status"`
	Sex       models.Sex         `json:"sex"`
	// PlacedTurn is the turn the noble was recruited; owner only.
	PlacedTurn int `json:"placedTurn,omitempty"`
	// Spouse is the code of the noble this one is married to, set only while
	// the marriage is active (both spouses alive).
	Spouse *models.NobleCode `json:"spouse,omitempty"`
	// Dignities are the permanent distinctions the noble carries (the
	// bastard); they are public.
	Dignities []models.Dignity `json:"dignities,omitempty"`
	// ReligiousTitle is the highest religious title the noble holds, if any.
	ReligiousTitle models.ReligiousTitle `json:"religiousTitle,omitempty"`
	// Secret is the private identity a D'Éon replaced; owner only.
	Secret *SecretIdentityView `json:"secret,omitempty"`
	// Commissioned are the victims of the assassinations this noble
	// commissioned, listed only to the viewers who know the link (see
	// models.GameState.KnowsAssassination).
	Commissioned []models.NobleCode `json:"commissioned,omitempty"`
}

// NobleCardView is one card of the viewer's own noble hand. The hands of the
// other players and the order of the draw pile are never projected.
type NobleCardView struct {
	ID      models.NobleCardID   `json:"id"`
	Kind    models.NobleCardKind `json:"kind"`
	Code    string               `json:"code"`
	Name    string               `json:"name,omitempty"`
	Sex     models.Sex           `json:"sex,omitempty"`
	Dignity models.Dignity       `json:"dignity,omitempty"`
}

// SpecialDeckEntryView is one kind of card of the special deck and the number
// of its copies.
type SpecialDeckEntryView struct {
	Kind  models.CardKind `json:"kind"`
	Count int             `json:"count"`
}

// NobleDeckEntryView is a distinct card of the noble deck (a noble, a
// dignity, a claim) and the number of its copies.
type NobleDeckEntryView struct {
	Kind    models.NobleCardKind `json:"kind"`
	Code    string               `json:"code"`
	Name    string               `json:"name,omitempty"`
	Sex     models.Sex           `json:"sex,omitempty"`
	Dignity models.Dignity       `json:"dignity,omitempty"`
	Count   int                  `json:"count"`
}

// specialDeckEntries counts the cards of the special deck by kind, in the order
// of their first card.
func specialDeckEntries(deck *models.SpecialDeck) []SpecialDeckEntryView {
	entries := []SpecialDeckEntryView{}
	index := map[models.CardKind]int{}
	for _, card := range deck.Cards {
		if at, seen := index[card.Kind]; seen {
			entries[at].Count++
			continue
		}
		index[card.Kind] = len(entries)
		entries = append(entries, SpecialDeckEntryView{Kind: card.Kind, Count: 1})
	}
	return entries
}

// nobleDeckEntries groups the cards of the noble deck that read the same (same
// kind and code), in the order of their first card.
func nobleDeckEntries(deck *models.NobleDeck) []NobleDeckEntryView {
	entries := []NobleDeckEntryView{}
	type key struct {
		kind models.NobleCardKind
		code string
	}
	index := map[key]int{}
	for _, card := range deck.Cards {
		k := key{card.Kind, card.Code}
		if at, seen := index[k]; seen {
			entries[at].Count++
			continue
		}
		index[k] = len(entries)
		entries = append(entries, NobleDeckEntryView{Kind: card.Kind, Code: card.Code, Name: card.Name, Sex: card.Sex, Dignity: card.Dignity, Count: 1})
	}
	return entries
}

// BishopricView is a bishopric: a region of the map, named after its seed
// commune, with its bishop (nil when vacant).
type BishopricView struct {
	Region      models.RegionID      `json:"region"`
	Name        string               `json:"name"`
	Territories []models.TerritoryID `json:"territories"`
	Bishop      *models.NobleCode    `json:"bishop,omitempty"`
	// Abbesses are the abbesses whose abbey stands in the bishopric.
	Abbesses []models.NobleCode `json:"abbesses,omitempty"`
}

// ExcommunicationView is an excommunicated noble with the reason (ex officio
// or papal).
type ExcommunicationView struct {
	Noble  models.NobleCode             `json:"noble"`
	Reason models.ExcommunicationReason `json:"reason"`
	Turn   int                          `json:"turn"`
}

// FiefView is a fief addressed by its capital's trigram: no internal fief id
// is exposed to the client (titres.md, #194). Holder is nil when the fief is
// vacant. ProjectedIncome sums engine.ForecastTerritoryIncome's rent over
// every member territory (an occupier's income on a member is not the fief's): the fief's own income projection, distinct from
// the capital territory's own projected income since it also receives every
// other member's income (titres.md, #196).
type FiefView struct {
	Capital     models.TerritoryID   `json:"capital"`
	Title       models.FiefTitle     `json:"title"`
	Territories []models.TerritoryID `json:"territories"`
	Owner       models.PlayerID      `json:"owner"`
	Holder      *models.NobleCode    `json:"holder,omitempty"`
	// Crown marks a vacant fief returned to the crown player (politique.md).
	Crown bool `json:"crown,omitempty"`
	// Exiled is the noble a usurpation ousted; when set, Holder is the usurper.
	// The exiled title has no game effect (titres.md "Conquête d'un fief par un
	// noble"). Both codes come from the public code map, so a masked D'Éon
	// keeps her public identity.
	Exiled          *models.NobleCode `json:"exiled,omitempty"`
	ProjectedIncome int               `json:"projectedIncome"`
}

// MarriageView is one concluded marriage, public to every viewer
// (specs/succession.md § Conclusion d'un mariage). The marriage outlives its
// spouses, so a dead spouse is still named by its code.
//
// Active is false once a spouse has died. Category and Weight are set only
// for an active marriage (a bastard's is always secondary): Category is the
// marriage's own category (head or secondary) and Weight its alliance
// weight. ActiveHeadFor lists the houses for which this marriage is the
// active head (specs/succession.md § Tête active).
type MarriageView struct {
	NobleA        models.NobleCode        `json:"nobleA"`
	NobleB        models.NobleCode        `json:"nobleB"`
	Turn          int                     `json:"turn"`
	Active        bool                    `json:"active"`
	Category      engine.AllianceCategory `json:"category,omitempty"`
	Weight        int                     `json:"weight,omitempty"`
	ActiveHeadFor []models.PlayerID       `json:"activeHeadFor,omitempty"`
	// HeadSuccessors tells, for each house this marriage is the active head
	// of, which marriage would become that house's active head if this one
	// ended (no marriage when none would).
	HeadSuccessors []HeadSuccessorView `json:"headSuccessors,omitempty"`
}

// HeadSuccessorView is the marriage that would take over as a house's active
// head. Marriage is nil when the house would be left without a head.
type HeadSuccessorView struct {
	Player   models.PlayerID `json:"player"`
	Marriage *MarriageRef    `json:"marriage,omitempty"`
}

// MarriageRef names a marriage by its two spouses' codes.
type MarriageRef struct {
	NobleA models.NobleCode `json:"nobleA"`
	NobleB models.NobleCode `json:"nobleB"`
}

// ClaimView is a pretension staked by Heir on the titles of Target
// (specs/succession.md § Prétentions), public to every viewer. Rank is the
// heir's position among the claims on Target, 1 being the first to inherit.
// An ended claim is kept with Ended set, the turn it ended on and its outcome,
// and no rank.
type ClaimView struct {
	Heir      models.NobleCode    `json:"heir"`
	Target    models.NobleCode    `json:"target"`
	Spouse    models.NobleCode    `json:"spouse"`
	Turn      int                 `json:"turn"`
	WifeSide  bool                `json:"wifeSide,omitempty"`
	Rank      int                 `json:"rank"`
	Ended     bool                `json:"ended,omitempty"`
	EndedTurn int                 `json:"endedTurn,omitempty"`
	Outcome   models.ClaimOutcome `json:"outcome,omitempty"`
}

// DeceasedView is a noble that has left the game, public to every viewer
// like the marriages it appears in.
type DeceasedView struct {
	Code  models.NobleCode  `json:"code"`
	Name  string            `json:"name"`
	Owner models.PlayerID   `json:"owner"`
	Sex   models.Sex        `json:"sex"`
	Cause models.DeathCause `json:"cause"`
	Turn  int               `json:"turn"`
	// Commissioner is the noble who commissioned this noble's assassination,
	// and Commissioned the victims of those a dead noble commissioned; both
	// are set only for the viewers who know the link.
	Commissioner *models.NobleCode  `json:"commissioner,omitempty"`
	Commissioned []models.NobleCode `json:"commissioned,omitempty"`
}

func projectState(state *models.GameState, balance assetgen.Balance) StateView {
	return projectStateForViewer(state, nil, balance)
}

// CandidacyView is a candidacy declared during the candidacy turn: public and
// binding. Region and Seat name a bishop election (Seat is the seed village the
// orders name); Noble is the candidate's code.
type CandidacyView struct {
	Kind      models.ElectionKind `json:"kind"`
	Region    models.RegionID     `json:"region,omitempty"`
	Seat      models.TerritoryID  `json:"seat,omitempty"`
	Noble     models.NobleCode    `json:"noble"`
	NobleName string              `json:"nobleName"`
	Owner     models.PlayerID     `json:"owner"`
}

// ProjectState returns the public state projection used by the development
// session. Hosted callers should use ProjectStateForPlayer so chain knowledge
// is applied to the viewer.
func ProjectState(state *models.GameState, balance assetgen.Balance) StateView {
	return projectState(state, balance)
}

func projectStateForPlayer(state *models.GameState, playerID models.PlayerID, balance assetgen.Balance) StateView {
	return projectStateForViewer(state, &playerID, balance)
}

// ProjectStateForPlayer returns the server-filtered state projection for one
// player. It is exported so persistence adapters can materialize the same
// projection that the REST API returns without importing Firestore into the
// engine or models packages.
func ProjectStateForPlayer(state *models.GameState, playerID models.PlayerID, balance assetgen.Balance) StateView {
	return projectStateForPlayer(state, playerID, balance)
}

// ProjectStateForPlayerWith is ProjectStateForPlayer given the forecast
// ForecastSupply returned for the same state and balance. Persistence adapters
// projecting every viewer of one revision compute it once and share it.
func ProjectStateForPlayerWith(state *models.GameState, playerID models.PlayerID, balance assetgen.Balance, forecast SupplyForecast) StateView {
	return projectStateWithForecast(state, &playerID, balance, nil, forecast)
}

func projectStateForViewer(state *models.GameState, viewer *models.PlayerID, balance assetgen.Balance) StateView {
	return projectStateForViewerWith(state, viewer, balance, nil)
}

// projectStateForViewerWith is projectStateForViewer whose income, mill and
// ration projections also reflect the regional bonus cards (fair weather,
// abundant harvest) the viewer drafted in deckOrders.
func projectStateForViewerWith(state *models.GameState, viewer *models.PlayerID, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) StateView {
	var forecast SupplyForecast
	if len(deckOrders) == 0 {
		forecast = ForecastSupply(state, balance)
	} else {
		forecast = forecastSupplyWith(state, balance, deckOrders)
	}
	return projectStateWithForecast(state, viewer, balance, deckOrders, forecast)
}

// projectStateWithForecast is projectStateForViewerWith given the supply
// forecast of the state, so that the projections of several viewers share one
// replay of the supply phase. The forecast must have been computed with the
// same deckOrders.
func projectStateWithForecast(state *models.GameState, viewer *models.PlayerID, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder, forecast SupplyForecast) StateView {
	famineRiskByPlayer, supplyGrid := forecast.famineRisk, forecast.grid
	view := StateView{
		Players:             []PlayerView{},
		Territories:         []TerritoryView{},
		Nobles:              []NobleView{},
		Fiefs:               []FiefView{},
		Bishoprics:          []BishopricView{},
		Cardinals:           []models.NobleCode{},
		Excommunicated:      []ExcommunicationView{},
		HandLimit:           balance.SpecialOrders.HandLimit,
		SpecialHand:         []models.CardKind{},
		NobleHand:           []NobleCardView{},
		SpecialDeckCards:    []SpecialDeckEntryView{},
		NobleDeckCards:      []NobleDeckEntryView{},
		ActiveRegionEffects: []models.ActiveRegionEffect{},
		ForecastEffects:     engine.ForecastWeatherEffects(state, balance, deckOrders, viewer),
		SupplyGrid:          supplyGrid,
		Announcements:       []engine.AnnouncementReport{},
		Scores:              map[models.PlayerID]engine.ScoreBreakdown{},
		Victory:             engine.VictoryStatus{Players: map[models.PlayerID]engine.PlayerVictory{}},
	}
	if state == nil {
		return view
	}

	view.CalendarPosition = state.Calendar()
	view.YearCount = state.YearCount
	view.Candidacies = projectCandidacies(state)
	view.Scores = engine.ComputeScores(state, balance)
	view.Victory = engine.ComputeVictoryStatus(state, balance)
	view.Finished = engine.GameFinished(state, balance)
	if view.Finished {
		outcome := engine.ResolveVictory(state, balance)
		view.Winners, view.MinorWinner = outcome.Major, outcome.Minor
		if len(outcome.Major) == 1 {
			view.Winner = &outcome.Major[0]
		}
	}
	view.Players = make([]PlayerView, 0, len(state.Players))
	view.Territories = make([]TerritoryView, 0, len(state.Territories))
	view.Nobles = make([]NobleView, 0, len(state.Nobles))

	armiesByID := make(map[models.ArmyID]models.Army, len(state.Armies))
	for _, army := range state.Armies {
		armiesByID[army.ID] = army
	}
	nobleCodesByID := make(map[models.NobleID]models.NobleCode, len(state.Nobles))
	for _, noble := range state.Nobles {
		nobleCodesByID[noble.ID] = models.NobleCode(noble.Code)
	}
	transferRouter := engine.NewTransferRouter(state, balance)
	chainsByArmyID := make(map[models.ArmyID]models.Chain, len(state.Chains))
	for _, chain := range state.Chains {
		chainsByArmyID[chain.ArmyID] = chain
	}
	infrastructuresByID := make(map[models.InfraID]models.Infrastructure, len(state.Infrastructures))
	for _, infrastructure := range state.Infrastructures {
		infrastructuresByID[infrastructure.ID] = infrastructure
	}
	territoryIncome := engine.ForecastTerritoryIncomeWith(state, balance, deckOrders)
	projectedIncomeByPlayer := make(map[models.PlayerID]int, len(state.Players))
	millIncomeByPlayer := engine.ForecastMillIncomeWith(state, balance, deckOrders)
	royalRentByPlayer := engine.ForecastRoyalRent(state)
	millProduction := engine.ForecastMillProductionWith(state, balance, deckOrders)

	// Control is not stored: the projected owner is derived here from the
	// fiefs, the capitals and the stationed armies.
	controllers := state.TerritoryControllers()
	for _, territory := range state.Territories {
		territoryState := state.TerritoryStates[territory.ID]
		var owner *models.PlayerID
		if controller, controlled := controllers[territory.ID]; controlled {
			owner = &controller
		}
		territoryView := TerritoryView{
			ID:              territory.ID,
			Owner:           owner,
			Resources:       territoryState.Resources,
			Infrastructures: make([]InfraView, 0, 1),
		}
		if forecast, ok := territoryIncome[territory.ID]; ok {
			territoryView.ProjectedIncome = forecast.Amount
			if forecast.Destination != "" {
				destination := forecast.Destination
				territoryView.IncomeDestination = &destination
			}
			if forecast.Beneficiary != "" {
				projectedIncomeByPlayer[forecast.Beneficiary] += forecast.Amount
			}
		}
		if forecast, ok := millProduction[territory.ID]; ok {
			territoryView.MillProduction = forecast.Production
			destination := forecast.Destination
			territoryView.MillDestination = &destination
		}
		if territoryState.Army != nil {
			if army, ok := armiesByID[*territoryState.Army]; ok {
				armyView := &ArmyView{
					Owner:    army.OwnerID,
					Size:     army.Size,
					Starving: army.Starving,

					StarvingStrength: army.StarvingStrength,
				}
				if chain, exists := chainsByArmyID[army.ID]; exists {
					if viewer != nil && !viewerKnowsChain(state, *viewer, chain) {
						armyView.Chain = &ChainView{Visibility: "hidden"}
					} else {
						armyView.Chain = projectChain(chain, nobleCodesByID, engine.PlanChainManeuvers(state, army, chain.Orders, chain.CurrentIndex), transferRouter.Paths(army.OwnerID, chain.Orders))
						if viewer != nil {
							armyView.Chain.Visibility = "known"
						}
					}
				}
				territoryView.Army = armyView
			}
		}
		if territoryState.Infrastructures != nil {
			if infrastructure, ok := infrastructuresByID[*territoryState.Infrastructures]; ok {
				territoryView.Infrastructures = append(territoryView.Infrastructures, InfraView{
					Type:      infrastructure.Type,
					Level:     infrastructure.Level,
					Fortified: infrastructure.Fortified,
					Ruined:    infrastructure.IsRuined(),
				})
			}
		}
		view.Territories = append(view.Territories, territoryView)
	}
	for _, player := range state.Players {
		playerView := PlayerView{ID: player.ID, Name: player.Name, Color: player.Color, Arms: player.Arms, EmbassyTokens: engine.EmbassyTokensOf(state, balance, player.ID), NobleCount: engine.NobleCountOf(state, player.ID), NobleLimit: engine.NobleLimitOf(state, balance, player.ID), NobleLimitMax: balance.NobleLimitMax, ProjectedIncome: projectedIncomeByPlayer[player.ID], ProjectedMillIncome: millIncomeByPlayer[player.ID], ProjectedRoyalRent: royalRentByPlayer[player.ID]}
		if famineRisk, ok := famineRiskByPlayer[player.ID]; ok {
			playerView.ProjectedConsumption = famineRisk.NetConsumption
			for _, consumer := range famineRisk.Consumers {
				playerView.ConsumingArmies = append(playerView.ConsumingArmies, ArmyConsumptionView{
					TerritoryID: consumer.TerritoryID,
					Size:        consumer.Size,
					Rations:     consumer.Rations,
				})
			}
			for _, risk := range famineRisk.ArmiesAtRisk {
				playerView.ArmiesAtRisk = append(playerView.ArmiesAtRisk, ArmyRiskView{
					TerritoryID: risk.TerritoryID,
					Size:        risk.Size,
					Deficit:     risk.Deficit,

					SuppliedStrength:      risk.SuppliedStrength,
					ExpectedLoss:          risk.ExpectedLoss,
					PillageInfrastructure: risk.PillageInfrastructure,
					SavedByPillage:        risk.SavedByPillage,
				})
			}
		}
		playerView.Succession = []models.NobleCode{}
		for _, noble := range state.SuccessionLine(player.ID) {
			playerView.Succession = append(playerView.Succession, models.NobleCode(noble.Code))
		}
		if player.CapitalCastleID != nil {
			if infrastructure, ok := infrastructuresByID[*player.CapitalCastleID]; ok && infrastructure.Type == models.InfraTypeCastle {
				capitalTerritory := infrastructure.TerritoryID
				playerView.CapitalTerritory = &capitalTerritory
			}
		}
		view.Players = append(view.Players, playerView)
	}
	for _, noble := range state.Nobles {
		nobleView := NobleView{
			ID:        noble.ID,
			Code:      models.NobleCode(noble.Code),
			Name:      state.NobleDisplayName(noble),
			FirstName: noble.FirstName(),
			Owner:     noble.OwnerID,
			Location:  noble.LocationID,
			Status:    noble.Status,
			Sex:       noble.Sex,
		}
		revealHidden := viewer != nil && (*viewer == noble.OwnerID || *viewer == models.SpectatorViewer)
		for _, dignity := range noble.Dignities {
			hidden := dignity.Effect().Hidden && !noble.DignityRevealed && !(dignity == models.DignityDEon && noble.EonUnmasked)
			if hidden && !revealHidden {
				continue
			}
			nobleView.Dignities = append(nobleView.Dignities, dignity)
		}
		if revealHidden {
			// A claim needs an heir placed while the target was married to one of
			// the player's nobles: the owner reads it to offer the right heirs.
			nobleView.PlacedTurn = noble.PlacedTurn
		}
		if noble.SecretCode != "" && (revealHidden || noble.EonUnmasked) {
			nobleView.Secret = &SecretIdentityView{Code: models.NobleCode(noble.SecretCode), Name: noble.SecretName, Sex: noble.SecretSex}
		}
		if marriage, married := state.MarriageOf(noble.ID); married {
			spouseID := marriage.NobleA
			if spouseID == noble.ID {
				spouseID = marriage.NobleB
			}
			spouseCode := nobleCodesByID[spouseID]
			nobleView.Spouse = &spouseCode
		}
		view.Nobles = append(view.Nobles, nobleView)
	}
	for _, fief := range state.Fiefs {
		fiefView := FiefView{
			Capital:     fief.CapitalTerritoryID,
			Title:       fief.Title,
			Territories: append([]models.TerritoryID(nil), fief.Territories...),
			Owner:       fief.OwnerID,
			Crown:       fief.Crown,
		}
		if fief.HolderNobleID != nil {
			if code, exists := nobleCodesByID[*fief.HolderNobleID]; exists {
				fiefView.Holder = &code
			}
		}
		if fief.ExiledNobleID != nil {
			if code, exists := nobleCodesByID[*fief.ExiledNobleID]; exists {
				fiefView.Exiled = &code
			}
		}
		for _, territoryID := range fief.Territories {
			if forecast, ok := territoryIncome[territoryID]; ok && forecast.Kind == engine.IncomeKindRent {
				fiefView.ProjectedIncome += forecast.Amount
			}
		}
		view.Fiefs = append(view.Fiefs, fiefView)
	}
	view.Deceased = []DeceasedView{}
	for _, removed := range state.RemovedNobles {
		view.Deceased = append(view.Deceased, DeceasedView{Code: models.NobleCode(removed.Code), Name: removed.Name, Owner: removed.OwnerID, Sex: removed.Sex, Cause: removed.Cause, Turn: removed.Turn})
	}
	projectAssassinationKnowledge(&view, state, viewer)
	view.Bishoprics, view.Cardinals, view.Pope, view.Excommunicated = projectReligion(state, nobleCodesByID)
	if state.King != nil {
		code := nobleCodesByID[*state.King]
		view.King = &code
	}
	if state.Queen != nil {
		code := nobleCodesByID[*state.Queen]
		view.Queen = &code
		view.QueenDowager = state.IsDowagerQueen(*state.Queen)
	}
	for i, noble := range view.Nobles {
		view.Nobles[i].ReligiousTitle = state.ReligiousTitleOf(noble.ID)
	}
	view.Claims = []ClaimView{}
	for _, claim := range state.Claims {
		rank := 0
		for i, other := range state.ClaimsOn(claim.Target) {
			if other.Heir == claim.Heir {
				rank = i + 1
			}
		}
		view.Claims = append(view.Claims, ClaimView{Heir: nobleCodesByID[claim.Heir], Target: nobleCodesByID[claim.Target], Spouse: nobleCodesByID[claim.Spouse], Turn: claim.Turn, WifeSide: claim.WifeSide, Rank: rank})
	}
	if len(state.ExpiredClaims) != 0 {
		codes := make(map[models.NobleID]models.NobleCode, len(nobleCodesByID)+len(state.RemovedNobles))
		for _, removed := range state.RemovedNobles {
			codes[removed.ID] = models.NobleCode(removed.Code)
		}
		maps.Copy(codes, nobleCodesByID)
		for _, expired := range state.ExpiredClaims {
			view.Claims = append(view.Claims, ClaimView{
				Heir: codes[expired.Heir], Target: codes[expired.Target], Spouse: codes[expired.Spouse],
				Turn: expired.Turn, WifeSide: expired.WifeSide, Ended: true, EndedTurn: expired.EndedTurn, Outcome: expired.Outcome,
			})
		}
	}
	view.Marriages = []MarriageView{}
	if len(state.Marriages) != 0 {
		codes := make(map[models.NobleID]models.NobleCode, len(state.Nobles)+len(state.RemovedNobles))
		for _, noble := range state.Nobles {
			codes[noble.ID] = models.NobleCode(noble.Code)
		}
		for _, removed := range state.RemovedNobles {
			codes[removed.ID] = models.NobleCode(removed.Code)
		}
		for _, marriage := range state.Marriages {
			marriageView := MarriageView{NobleA: codes[marriage.NobleA], NobleB: codes[marriage.NobleB], Turn: marriage.Turn, Active: marriage.Active(state)}
			if category, ok := engine.MarriageCategory(state, balance, marriage); ok {
				marriageView.Category = category
				marriageView.Weight, _ = engine.AllianceWeight(state, balance, marriage)
				for _, player := range state.Players {
					if head, found := engine.ActiveHeadMarriage(state, balance, player.ID); found && head.NobleA == marriage.NobleA && head.NobleB == marriage.NobleB {
						marriageView.ActiveHeadFor = append(marriageView.ActiveHeadFor, player.ID)
						marriageView.HeadSuccessors = append(marriageView.HeadSuccessors, headSuccessor(state, balance, player.ID, marriage, codes))
					}
				}
			}
			view.Marriages = append(view.Marriages, marriageView)
		}
	}
	if viewer != nil && state.SpecialDeck != nil {
		cardKinds := make(map[models.SpecialCardID]models.CardKind, len(state.SpecialDeck.Cards))
		for _, card := range state.SpecialDeck.Cards {
			cardKinds[card.ID] = card.Kind
		}
		for _, cardID := range state.SpecialDeck.Hands[*viewer] {
			if kind, exists := cardKinds[cardID]; exists && kind.IsBonus() {
				view.SpecialHand = append(view.SpecialHand, kind)
			}
		}
	}
	if state.SpecialDeck != nil {
		view.SpecialDeckSize = len(state.SpecialDeck.DrawPile)
		view.SpecialDeckCards = specialDeckEntries(state.SpecialDeck)
	}
	if state.NobleDeck != nil {
		view.NobleDeckSize = len(state.NobleDeck.DrawPile)
		view.NobleDiscardSize = len(state.NobleDeck.Discard)
		view.NobleDeckCards = nobleDeckEntries(state.NobleDeck)
		if viewer != nil {
			for _, cardID := range state.NobleDeck.Hands[*viewer] {
				if card, exists := state.NobleDeck.Card(cardID); exists {
					view.NobleHand = append(view.NobleHand, NobleCardView{
						ID: card.ID, Kind: card.Kind, Code: card.Code, Name: card.Name, Sex: card.Sex, Dignity: card.Dignity,
					})
				}
			}
		}
	}
	if viewer != nil {
		view.CalamityForecast = calamityForecastFor(state, *viewer)
		view.OpenElections = engine.ForecastWinterElections(state, balance, *viewer)
		view.WinterAids = engine.ForecastWinterAids(state, balance, *viewer)
	}
	view.TroopCaps = engine.TroopCapStatuses(state, balance)
	view.RevoltTargets = engine.ForecastRevoltTargets(state, balance)
	view.AppeasementCostBase = balance.Religion.AppeasementCostBase
	view.ActiveRegionEffects = append([]models.ActiveRegionEffect(nil), state.ActiveRegionEffects...)
	view.Announcements = engine.CurrentAnnouncements(state)
	return view
}

// viewerKnowsChain reports whether the viewer may read the chain: always for
// the house of the noble who emitted it (a noble never changes house, and its
// chains stay known when it is captured or dies), otherwise through the
// knowledge recorded in the privacy metadata.
func viewerKnowsChain(state *models.GameState, viewer models.PlayerID, chain models.Chain) bool {
	if viewer == models.SpectatorViewer {
		return true
	}
	if state == nil {
		return false
	}
	if noble, exists := nobleByID(state, chain.NobleID); exists && noble.OwnerID == viewer {
		return true
	}
	for _, removed := range state.RemovedNobles {
		if removed.ID == chain.NobleID && removed.OwnerID == viewer {
			return true
		}
	}
	if state.Privacy == nil {
		return false
	}
	_, known := state.Privacy.ChainKnowledge[viewer][chain.ID]
	return known
}

func projectChain(
	chain models.Chain,
	nobleCodesByID map[models.NobleID]models.NobleCode,
	legs [][]engine.ManeuverLeg,
	paths [][]models.TerritoryID,
) *ChainView {
	view := &ChainView{
		Noble:        nobleCodesByID[chain.NobleID],
		CurrentIndex: chain.CurrentIndex,
		Orders:       make([]OrderView, 0, len(chain.Orders)),
	}
	for index, order := range chain.Orders {
		view.Orders = append(view.Orders, projectOrder(order, legsOf(legs, index), pathOf(paths, index)))
	}
	return view
}

func pathOf(paths [][]models.TerritoryID, index int) []models.TerritoryID {
	if index < len(paths) {
		return paths[index]
	}
	return nil
}

func legsOf(legs [][]engine.ManeuverLeg, index int) []engine.ManeuverLeg {
	if index < len(legs) {
		return legs[index]
	}
	return nil
}

// projectOrder converts one parsed or installed order to its public shape.
func projectOrder(order models.Order, legs []engine.ManeuverLeg, path []models.TerritoryID) OrderView {
	orderView := OrderView{
		Legs:     projectLegs(legs),
		Type:     order.Type,
		Position: order.PositionID,
		Liaison:  order.Liaison,
		Amount:   order.Amount,
		Stake:    order.Stake,
	}
	if len(order.TargetIDs) != 0 {
		orderView.Targets = append([]models.TerritoryID(nil), order.TargetIDs...)
	}
	if len(path) != 0 {
		orderView.Path = append([]models.TerritoryID(nil), path...)
	}
	if len(order.Counts) != 0 {
		orderView.Counts = append([]int(nil), order.Counts...)
	}
	if len(order.NobleAssignments) != 0 {
		orderView.NobleAssignments = make(map[models.TerritoryID][]models.NobleCode, len(order.NobleAssignments))
		for destination, nobleCodes := range order.NobleAssignments {
			orderView.NobleAssignments[destination] = append([]models.NobleCode(nil), nobleCodes...)
		}
	}
	return orderView
}

// calamityForecastFor is the next calamities of the special deck draw pile
// the astrologues serving the viewer reveal in winter: her own, or one she
// holds hostage.
func calamityForecastFor(state *models.GameState, viewer models.PlayerID) []models.CardKind {
	if state.Phase() != models.TurnPhaseWinter {
		return nil
	}
	forecast := 0
	for _, noble := range state.Nobles {
		if noble.OwnerID == viewer || hostHolder(state, noble) == viewer {
			forecast = max(forecast, noble.CalamityForecast())
		}
	}
	var kinds []models.CardKind
	for _, calamity := range engine.CalamityForecast(state, forecast) {
		kinds = append(kinds, calamity.Kind)
	}
	return kinds
}

// SecretIdentityView is the private identity of a noble replaced by a
// D'Éon.
type SecretIdentityView struct {
	Code models.NobleCode `json:"code"`
	Name string           `json:"name"`
	Sex  models.Sex       `json:"sex"`
}

// headSuccessor simulates the end of marriage and returns the marriage that
// would then be player's active head. The simulation drops the marriage from a
// copy of the state, so alliance weights (density bonus included) are
// recomputed without it.
func headSuccessor(state *models.GameState, balance assetgen.Balance, player models.PlayerID, marriage models.Marriage, codes map[models.NobleID]models.NobleCode) HeadSuccessorView {
	without := *state
	without.Marriages = make([]models.Marriage, 0, len(state.Marriages))
	for _, other := range state.Marriages {
		if other.NobleA != marriage.NobleA || other.NobleB != marriage.NobleB {
			without.Marriages = append(without.Marriages, other)
		}
	}
	view := HeadSuccessorView{Player: player}
	if next, found := engine.ActiveHeadMarriage(&without, balance, player); found {
		view.Marriage = &MarriageRef{NobleA: codes[next.NobleA], NobleB: codes[next.NobleB]}
	}
	return view
}

// projectReligion exposes the bishoprics and the religious standings, all
// public, naming nobles by their public code.
func projectReligion(state *models.GameState, codes map[models.NobleID]models.NobleCode) ([]BishopricView, []models.NobleCode, *models.NobleCode, []ExcommunicationView) {
	bishoprics := make([]BishopricView, 0, len(state.Regions))
	abbesses := make(map[models.TerritoryID][]models.NobleCode)
	for _, noble := range state.Nobles {
		if noble.Has(models.DignityAbbess) && noble.AbbeyRegion != "" {
			abbesses[noble.AbbeyRegion] = append(abbesses[noble.AbbeyRegion], models.NobleCode(noble.Code))
		}
	}
	for _, region := range state.Regions {
		bishopric := BishopricView{Region: region.ID, Name: region.Name, Territories: append([]models.TerritoryID(nil), region.Territories...)}
		if bishop, exists := state.BishopOf(region.ID); exists {
			code := codes[bishop]
			bishopric.Bishop = &code
		}
		bishopric.Abbesses = abbesses[region.Seed]
		bishoprics = append(bishoprics, bishopric)
	}
	cardinals := make([]models.NobleCode, 0, len(state.Cardinals))
	for _, cardinal := range state.Cardinals {
		cardinals = append(cardinals, codes[cardinal])
	}
	var pope *models.NobleCode
	if state.Pope != nil {
		code := codes[*state.Pope]
		pope = &code
	}
	excommunicated := make([]ExcommunicationView, 0, len(state.Excommunications))
	for _, excommunication := range state.Excommunications {
		excommunicated = append(excommunicated, ExcommunicationView{Noble: codes[excommunication.Noble], Reason: excommunication.Reason, Turn: excommunication.Turn})
	}
	return bishoprics, cardinals, pope, excommunicated
}

// projectAssassinationKnowledge links, for the viewers who know it, each
// assassinated noble to its commissioner (specs/ordres-speciaux.md
// § Assassinat): the player who played the card and every player who inquired
// on the victim or the commissioner. A spectator knows
// every link; an anonymous viewer none.
func projectAssassinationKnowledge(view *StateView, state *models.GameState, viewer *models.PlayerID) {
	if viewer == nil {
		return
	}
	codes := make(map[models.NobleID]models.NobleCode, len(state.Nobles)+len(state.RemovedNobles))
	for _, noble := range state.Nobles {
		codes[noble.ID] = models.NobleCode(noble.Code)
	}
	for _, removed := range state.RemovedNobles {
		codes[removed.ID] = models.NobleCode(removed.Code)
	}
	commissioned := map[models.NobleCode][]models.NobleCode{}
	for index, removed := range state.RemovedNobles {
		if removed.Commissioner == "" || (*viewer != models.SpectatorViewer && !state.KnowsAssassination(*viewer, removed)) {
			continue
		}
		commissioner := codes[removed.Commissioner]
		view.Deceased[index].Commissioner = &commissioner
		commissioned[commissioner] = append(commissioned[commissioner], models.NobleCode(removed.Code))
	}
	for index := range view.Nobles {
		view.Nobles[index].Commissioned = commissioned[view.Nobles[index].Code]
	}
	for index := range view.Deceased {
		view.Deceased[index].Commissioned = commissioned[view.Deceased[index].Code]
	}
}

// projectCandidacies lists the declared candidacies. They are public.
func projectCandidacies(state *models.GameState) []CandidacyView {
	if len(state.Candidacies) == 0 {
		return nil
	}
	nobles := make(map[models.NobleID]*models.Noble, len(state.Nobles))
	for i := range state.Nobles {
		nobles[state.Nobles[i].ID] = &state.Nobles[i]
	}
	seats := make(map[models.RegionID]models.TerritoryID, len(state.Regions))
	for _, region := range state.Regions {
		seats[region.ID] = region.Seed
	}
	var views []CandidacyView
	for _, candidacy := range state.Candidacies {
		noble := nobles[candidacy.NobleID]
		if noble == nil {
			continue
		}
		view := CandidacyView{
			Kind: candidacy.Kind, Region: candidacy.Region, Noble: models.NobleCode(noble.Code),
			NobleName: state.NobleDisplayName(*noble), Owner: candidacy.PlayerID,
		}
		if candidacy.Kind == models.ElectionBishop {
			view.Seat = seats[candidacy.Region]
		}
		views = append(views, view)
	}
	return views
}
