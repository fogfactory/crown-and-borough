package engine

import (
	"fmt"
	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"sort"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TurnReport is the public, typed summary of one resolved season. State is an
// internal handoff for the hotseat session and is intentionally excluded from
// JSON: the API returns the projected state as a separate document.
type TurnReport struct {
	Header      models.CalendarPosition `json:"header"`
	Players     []PlayerReport          `json:"players"`
	Receptions  []ReceptionReport       `json:"receptions"`
	Income      []IncomeReport          `json:"income"`
	Mills       []MillReport            `json:"mills"`
	Tithes      []TitheIncomeReport     `json:"tithes"`
	Production  []ProductionReport      `json:"production"`
	Consumption []ConsumptionReport     `json:"consumption"`
	Combats     []CombatReport          `json:"combats"`
	Orders      []OrderReport           `json:"orders"`
	// Transfers lists the transfer orders of the turn, delivered or not, as
	// the ledger lines of the economy: the API shows each house only those it
	// sent, was addressed or was laid.
	Transfers []TransferReport `json:"transfers"`
	// Movements read the combats and orders as what each army did.
	Movements     []ArmyMovement       `json:"movements"`
	Moves         []MoveReport         `json:"moves"`
	Nobles        []NobleReport        `json:"nobles"`
	SeasonEffects []SeasonEffectReport `json:"seasonEffects"`
	Rumors        []RumorReport        `json:"rumors"`
	// RumorHearing tells how many hand rumors each player hears.
	RumorHearing RumorHearing     `json:"rumorHearing"`
	Cards        []CardReport     `json:"cards"`
	Winter       *WinterReport    `json:"winter,omitempty"`
	Fiefs        []FiefReport     `json:"fiefs"`
	Marriages    []MarriageReport `json:"marriages"`
	// Elections are the public results of the winter elections: candidates
	// and total voices, never the individual ballots.
	Elections []ElectionResult `json:"elections"`
	// Candidacies lists, in the report of a candidacy turn, who stands in which
	// election: public, binding.
	Candidacies []CandidacyReport `json:"candidacies"`
	// Discards lists what a forced resolution (the host's, or the deadline's)
	// set aside when it sealed a house's sketch. Only the house concerned
	// reads its own entries.
	Discards []OrderDiscard `json:"discards"`
	// NoOrders lists the houses expected to submit that had no sealed orders
	// when the turn resolved: they played empty. Always a JSON array.
	NoOrders []models.PlayerID `json:"noOrders"`
	// SpiedHands are the hands the Spies reveal at the end of the turn, each
	// private to the owner of its Spy.
	SpiedHands []SpiedHandReport `json:"spiedHands"`
	// Gifts are the card gifts and the hand overflow discards of the turn,
	// each private to the houses it tells (see GiftReport). Always a JSON
	// array.
	Gifts []GiftReport `json:"gifts"`
	// HeadAlliances are the head alliances of the state after the turn: the
	// pairs of houses scoring and winning as one. Public. Nil only in reports
	// stored before the field existed; a new report always lists it (possibly
	// empty).
	HeadAlliances []HeadAlliance    `json:"headAlliances"`
	State         *models.GameState `json:"-"`
}

// Scopes of an OrderDiscard.
const (
	// DiscardScopeLine means one line or chain of the sketch was not read.
	DiscardScopeLine = "line"
	// DiscardScopeDraft means the whole sketch was not read.
	DiscardScopeDraft = "draft"
)

// OrderDiscard records an order of a sketch that the forced resolution did not
// read, with the error that made it invalid. Source (InputSource*), Noble and
// Line are set when the error points at a line or a chain.
type OrderDiscard struct {
	Player  models.PlayerID  `json:"player"`
	Scope   string           `json:"scope"`
	Source  string           `json:"source,omitempty"`
	Noble   models.NobleCode `json:"noble,omitempty"`
	Line    int              `json:"line,omitempty"`
	Code    string           `json:"code"`
	Message string           `json:"message"`
	// MessageKey and MessageArgs let the API render Message in the reader's
	// language; they are empty for the synthetic codes of the turn package.
	MessageKey  string `json:"messageKey,omitempty"`
	MessageArgs []any  `json:"messageArgs,omitempty"`
}

// ReceptionReport records whether a syntactically valid chain was received by
// an army. A failed reception is a lost chain and does not cancel the turn.
type ReceptionReport struct {
	Player   models.PlayerID  `json:"player"`
	Noble    models.NobleCode `json:"noble"`
	Received bool             `json:"received"`
	// NobleName is the noble's full display name; Noble stays the trigram.
	NobleName  string `json:"nobleName,omitempty"`
	Reason     string `json:"reason,omitempty"`
	ReasonKey  string `json:"reasonKey,omitempty"`
	ReasonArgs []any  `json:"reasonArgs,omitempty"`
}

type PlayerReport struct {
	ID               models.PlayerID        `json:"id"`
	Name             string                 `json:"name"`
	ScoreBefore      ScoreBreakdown         `json:"scoreBefore"`
	ScoreAfter       ScoreBreakdown         `json:"scoreAfter"`
	ResourcesBefore  int                    `json:"resourcesBefore"`
	ResourcesAfter   int                    `json:"resourcesAfter"`
	ControlledBefore int                    `json:"controlledBefore"`
	ControlledAfter  int                    `json:"controlledAfter"`
	Armies           []ArmyReport           `json:"armies"`
	Nobles           []NobleReport          `json:"nobles"`
	Infrastructures  []InfrastructureReport `json:"infrastructures"`
}

type ArmyReport struct {
	ID        models.ArmyID      `json:"id"`
	Owner     models.PlayerID    `json:"owner"`
	Territory models.TerritoryID `json:"territory"`
	Size      int                `json:"size"`
}

type InfrastructureReport struct {
	ID        models.InfraID     `json:"id"`
	Type      models.InfraType   `json:"type"`
	Level     int                `json:"level"`
	Territory models.TerritoryID `json:"territory"`
}

// IncomeVillage is one village's share of an income line.
type IncomeVillage struct {
	Territory models.TerritoryID `json:"territory"`
	Level     int                `json:"level"`
	Amount    int                `json:"amount"`
}

// IncomeReport is one player's territory income credited to one (destination,
// fief) pair this turn: territories and villages counted, the
// harvest-adjusted amounts, and where it landed. Destination is empty and
// Lost is true when the player controlled no capital, castle, or village to
// receive it; several destinations can appear for the same player the same
// turn in that case, since each territory then picks its own closest
// fallback. Fief is the trigram of the fief's capital (equal to Destination
// for that line) and Title its rank, both empty when the territories in this
// line are not part of a fief: a fief whose capital happens to also be the
// player's own capital still gets its own line, distinct from the player's
// non-fief income to the same Destination.
type IncomeReport struct {
	Owner models.PlayerID `json:"owner"`
	// Region is the seed of the region a line outside any fief groups: a
	// player's income is one line per fief and one per region otherwise.
	Region      models.TerritoryID `json:"region,omitempty"`
	Destination models.TerritoryID `json:"destination,omitempty"`
	Fief        models.TerritoryID `json:"fief,omitempty"`
	Title       models.FiefTitle   `json:"title,omitempty"`
	// FiefTerritories lists the members of a fief line, capital first.
	FiefTerritories []models.TerritoryID `json:"fiefTerritories,omitempty"`
	Territories     int                  `json:"territories"`
	Villages        int                  `json:"villages"`
	// VillageIncome details the villages of the line, level 1 and above: the
	// income each brings, harvest and seigneurial tax included. The rest of
	// Base+Bonus comes from the territories themselves.
	VillageIncome []IncomeVillage `json:"villageIncome,omitempty"`
	// Kind is "rent" for a fief's line and "occupation" for an occupation
	// income line. LostRents are the territories whose rent was lost to an
	// occupation, with what each would have paid.
	Kind      IncomeKind   `json:"kind,omitempty"`
	LostRents []IncomeLoss `json:"lostRents,omitempty"`
	// TerritoryAmount is what the territories themselves bring: Base+Bonus
	// minus the villages' income.
	TerritoryAmount int  `json:"territoryAmount,omitempty"`
	Base            int  `json:"base"`
	Bonus           int  `json:"bonus,omitempty"`
	Suppressed      int  `json:"suppressed,omitempty"`
	Credited        int  `json:"credited"`
	StockAfter      int  `json:"stockAfter,omitempty"`
	Lost            bool `json:"lost,omitempty"`
	// Source tells a royal flow apart from territory income: "royal_tax" (the
	// supplement of the king's tax), "royal_rent_king" or "royal_rent_queen".
	// Taxed is, for a royal tax supplement, the capital of the taxed fief.
	Source string             `json:"source,omitempty"`
	Taxed  models.TerritoryID `json:"taxed,omitempty"`
}

// MillReport is one mill's harvest-and-weather-adjusted production and its
// single beneficiary this turn (see #195): the nearest village or castle
// in range under the mill's own allegiance, or the mill's own territory when
// none qualifies. Suppressed is the production lost to bad weather instead.
type MillReport struct {
	Territory models.TerritoryID `json:"territory"`
	Owner     models.PlayerID    `json:"owner,omitempty"`
	Level     int                `json:"level"`
	// Fief is the capital of the owner's fief holding the mill, Region the
	// seed of its region: the income line the mill's output is counted on.
	Fief        models.TerritoryID `json:"fief,omitempty"`
	Region      models.TerritoryID `json:"region,omitempty"`
	Destination models.TerritoryID `json:"destination"`
	Production  int                `json:"production"`
	Bonus       int                `json:"bonus,omitempty"`
	Suppressed  int                `json:"suppressed,omitempty"`
	// Tithed is the production (bonus included) the mill handed over to the
	// players tithing its bishopric; Production counts only what it kept.
	Tithed int `json:"tithed,omitempty"`
}

// TitheIncomeReport is the mill production a tithing player collects at its
// capital from one tithed bishopric (religieux.md "Dîme").
type TitheIncomeReport struct {
	Region  models.TerritoryID `json:"region"`
	Owner   models.PlayerID    `json:"owner"`
	Capital models.TerritoryID `json:"capital"`
	Amount  int                `json:"amount"`
}

// ProductionReport is the per-territory supply ledger: local ration
// production, stockable source production, and the resulting stock movement.
type ProductionReport struct {
	Territory            models.TerritoryID         `json:"territory"`
	Region               models.TerritoryID         `json:"region,omitempty"`
	Owner                models.PlayerID            `json:"owner,omitempty"`
	TerrainRations       int                        `json:"terrainRations"`
	BonusRations         int                        `json:"bonusRations,omitempty"`
	SuppressedRations    int                        `json:"suppressedRations,omitempty"`
	BaseProduction       int                        `json:"baseProduction,omitempty"`
	MillProduction       int                        `json:"millProduction,omitempty"`
	BonusProduction      int                        `json:"bonusProduction,omitempty"`
	SuppressedProduction int                        `json:"suppressedProduction,omitempty"`
	Produced             int                        `json:"produced"`
	SentToRations        map[models.TerritoryID]int `json:"sentToRations,omitempty"`
	StockBefore          int                        `json:"stockBefore,omitempty"`
	StockConsumed        int                        `json:"stockConsumed,omitempty"`
	StockAfter           int                        `json:"stockAfter,omitempty"`
}

// ConsumptionReport is the per-army supply line: what the army demanded, where
// its rations came from, and the famine effects when the demand was not met.
type ConsumptionReport struct {
	Army                  models.ArmyID      `json:"army"`
	Owner                 models.PlayerID    `json:"owner"`
	Territory             models.TerritoryID `json:"territory"`
	Source                models.TerritoryID `json:"source,omitempty"`
	Size                  int                `json:"size"`
	Demand                int                `json:"demand"`
	ReceivedLocal         int                `json:"receivedLocal"`
	ReceivedTransfer      int                `json:"receivedTransfer"`
	TotalReceived         int                `json:"totalReceived"`
	Missing               int                `json:"missing"`
	Famine                bool               `json:"famine,omitempty"`
	Warned                bool               `json:"warned,omitempty"`
	SavedByPillage        bool               `json:"savedByPillage,omitempty"`
	TroopsLost            int                `json:"troopsLost,omitempty"`
	SuppliedStrength      int                `json:"suppliedStrength,omitempty"`
	Destroyed             bool               `json:"destroyed,omitempty"`
	PillageInfrastructure models.InfraType   `json:"pillageInfrastructure,omitempty"`
	ResourceCredit        int                `json:"resourceCredit,omitempty"`
	CreditTerritory       models.TerritoryID `json:"creditTerritory,omitempty"`
}

type CombatReport struct {
	Territory     models.TerritoryID `json:"territory"`
	BaseDefense   int                `json:"baseDefense"`
	Defense       int                `json:"defense"`
	CastleBonus   int                `json:"castleBonus"`
	Contenders    []CombatContender  `json:"contenders"`
	Supporters    []models.ArmyID    `json:"supporters,omitempty"`
	Winner        models.ArmyID      `json:"winner,omitempty"`
	Dislodged     models.ArmyID      `json:"dislodged,omitempty"`
	CutSupporters []models.ArmyID    `json:"cutSupporters"`
	Reason        string             `json:"reason"`
	Standoff      bool               `json:"standoff"`
}

// IsContested is false for an attack on an empty, unfortified territory: a
// plain movement that no one opposed, not a combat. A fight has a defender
// (an army or a fortification) or several attackers.
func (combat CombatReport) IsContested() bool {
	return len(combat.Contenders) > 1
}

type OrderReport struct {
	Army             models.ArmyID                             `json:"army"`
	Chain            models.ChainID                            `json:"chain"`
	Order            models.OrderID                            `json:"order"`
	Owner            models.PlayerID                           `json:"owner"`
	Noble            models.NobleCode                          `json:"noble"`
	NobleName        string                                    `json:"nobleName,omitempty"`
	Type             models.OrderType                          `json:"type"`
	Amount           int                                       `json:"amount,omitempty"`
	Source           models.TerritoryID                        `json:"source"`
	Target           models.TerritoryID                        `json:"target,omitempty"`
	Targets          []models.TerritoryID                      `json:"targets,omitempty"`
	Counts           []int                                     `json:"counts,omitempty"`
	NobleAssignments map[models.TerritoryID][]models.NobleCode `json:"nobleAssignments,omitempty"`
	Liaison          models.LiaisonMode                        `json:"liaison"`
	Outcome          Outcome                                   `json:"outcome"`
	Reason           string                                    `json:"reason,omitempty"`
	// InterceptedAt is the cell where an intercepted transfer laid its stock.
	InterceptedAt models.TerritoryID `json:"interceptedAt,omitempty"`
	Progression   Progression        `json:"progression"`
	IndexBefore   int                `json:"indexBefore"`
	IndexAfter    int                `json:"indexAfter"`
}

// TransferReport is one transfer order of the turn. A delivered transfer
// debits Source and credits Target, or InterceptedAt when an army of another
// house took the stock on its way (InterceptorArmy, InterceptorOwner), by
// Amount, the part of Requested the source stock covered. A failed or invalid
// one carries its Reason and moved nothing (Amount 0).
type TransferReport struct {
	Chain  models.ChainID     `json:"chain,omitempty"`
	Order  models.OrderID     `json:"order,omitempty"`
	Army   models.ArmyID      `json:"army,omitempty"`
	Owner  models.PlayerID    `json:"owner"`
	Source models.TerritoryID `json:"source,omitempty"`
	Target models.TerritoryID `json:"target,omitempty"`
	// Recipient is the house the stock was addressed to, empty for a neutral
	// army or an uncontrolled node.
	Recipient models.PlayerID `json:"recipient,omitempty"`
	Requested int             `json:"requested,omitempty"`
	Amount    int             `json:"amount"`
	Partial   bool            `json:"partial,omitempty"`
	Outcome   Outcome         `json:"outcome"`
	Reason    string          `json:"reason,omitempty"`

	InterceptedAt    models.TerritoryID `json:"interceptedAt,omitempty"`
	InterceptorArmy  models.ArmyID      `json:"interceptorArmy,omitempty"`
	InterceptorOwner models.PlayerID    `json:"interceptorOwner,omitempty"`
}

// MoveReport is a discriminated event projection. Kind is one of movement,
// fusion, pillage, retreat, army_destroyed, or control_changed.
type MoveReport struct {
	Kind               EventType          `json:"kind"`
	Army               models.ArmyID      `json:"army,omitempty"`
	OtherArmy          models.ArmyID      `json:"otherArmy,omitempty"`
	Armies             []models.ArmyID    `json:"armies,omitempty"`
	Territory          models.TerritoryID `json:"territory,omitempty"`
	Source             models.TerritoryID `json:"source,omitempty"`
	Target             models.TerritoryID `json:"target,omitempty"`
	Destination        models.TerritoryID `json:"destination,omitempty"`
	AttackerOrigin     models.TerritoryID `json:"attackerOrigin,omitempty"`
	OrderType          models.OrderType   `json:"orderType,omitempty"`
	Outcome            Outcome            `json:"outcome,omitempty"`
	Reason             string             `json:"reason,omitempty"`
	Infrastructure     models.InfraID     `json:"infrastructure,omitempty"`
	InfrastructureType models.InfraType   `json:"infrastructureType,omitempty"`
	ResourceCredit     int                `json:"resourceCredit,omitempty"`
	ResourceAmount     int                `json:"resourceAmount,omitempty"`
	Partial            bool               `json:"partial,omitempty"`
	CreditTerritory    models.TerritoryID `json:"creditTerritory,omitempty"`
	PreviousOwner      models.PlayerID    `json:"previousOwner,omitempty"`
	Owner              models.PlayerID    `json:"owner,omitempty"`
	DestinationKind    string             `json:"destinationKind,omitempty"`
	TroopsMerged       int                `json:"troopsMerged,omitempty"`
}

type NobleReport struct {
	Kind           EventType          `json:"kind,omitempty"`
	Noble          models.NobleID     `json:"noble"`
	Code           models.NobleCode   `json:"code,omitempty"`
	Name           string             `json:"name,omitempty"`
	Owner          models.PlayerID    `json:"owner,omitempty"`
	Army           models.ArmyID      `json:"army,omitempty"`
	Territory      models.TerritoryID `json:"territory,omitempty"`
	Source         models.TerritoryID `json:"source,omitempty"`
	Destination    models.TerritoryID `json:"destination,omitempty"`
	PreviousStatus models.NobleStatus `json:"previousStatus,omitempty"`
	Status         models.NobleStatus `json:"status,omitempty"`
	Captor         models.PlayerID    `json:"captor,omitempty"`
}

type WinterReport struct {
	Investments []WinterInvestmentReport `json:"investments"`
	Stocks      []WinterStockReport      `json:"stocks"`
	// Handouts are the resources a capital gave to empty nodes of its grid.
	Handouts []WinterHandoutReport `json:"handouts,omitempty"`
	Cards    []CardReport          `json:"cards"`
	Rumors   []RumorReport         `json:"rumors"`
}

// GiftReport tells one house what happened to a card of its hand outside the
// plays: EventType is card_given, card_received, card_gift_rejected or
// hand_overflow_discard. Player is the house told, Other the house on the other
// side of a gift (the receiver of a card_given, the giver of a card_received).
// The card is Kind for a bonus card, else CardCode, CardType and CardName of a
// card of the noble deck. Reason tells why a gift was rejected. Only Player
// (and the observer) reads the entry.
type GiftReport struct {
	EventType EventType            `json:"eventType"`
	Player    models.PlayerID      `json:"player"`
	Other     models.PlayerID      `json:"other,omitempty"`
	Kind      models.CardKind      `json:"kind,omitempty"`
	CardCode  string               `json:"cardCode,omitempty"`
	CardType  models.NobleCardKind `json:"cardType,omitempty"`
	CardName  string               `json:"cardName,omitempty"`
	Reason    string               `json:"reason,omitempty"`
}

type CardReport struct {
	EventType EventType          `json:"eventType"`
	Kind      models.CardKind    `json:"kind"`
	Player    models.PlayerID    `json:"player,omitempty"`
	Region    models.TerritoryID `json:"region,omitempty"`
	Season    models.Season      `json:"season,omitempty"`
	Outcome   Outcome            `json:"outcome"`
	Reason    string             `json:"reason,omitempty"`
	Ritual    bool               `json:"ritual,omitempty"`
	// Noble, NobleName, Commissioner and CommissionerName name the victim and
	// the commissioner of a played assassination card; the projection keeps
	// them (and the entry itself) for the card's player only.
	Noble            models.NobleCode `json:"noble,omitempty"`
	NobleName        string           `json:"nobleName,omitempty"`
	Commissioner     models.NobleCode `json:"commissioner,omitempty"`
	CommissionerName string           `json:"commissionerName,omitempty"`
}

type SeasonEffectReport struct {
	Kind           EventType          `json:"kind"`
	CardKind       models.CardKind    `json:"cardKind,omitempty"`
	Region         models.TerritoryID `json:"region,omitempty"`
	Season         models.Season      `json:"season,omitempty"`
	Owner          models.PlayerID    `json:"owner,omitempty"`
	Army           models.ArmyID      `json:"army,omitempty"`
	Noble          models.NobleCode   `json:"noble,omitempty"`
	NobleName      string             `json:"nobleName,omitempty"`
	Territory      models.TerritoryID `json:"territory,omitempty"`
	Target         models.TerritoryID `json:"target,omitempty"`
	Troops         int                `json:"troops,omitempty"`
	SizeBefore     int                `json:"sizeBefore,omitempty"`
	SizeAfter      int                `json:"sizeAfter,omitempty"`
	ProductionLost int                `json:"productionLost,omitempty"`
	RationsLost    int                `json:"rationsLost,omitempty"`
	Reason         string             `json:"reason,omitempty"`
	Cost           int                `json:"cost,omitempty"`
	// Cards is the number of slaughter cards a slaughter effect settles (Army is
	// the adversary, VictimOwner its owner, Owner the player of the card).
	Cards int `json:"cards,omitempty"`
	// Holder is the player whose army held the noble that a tunnel card freed
	// (Target is where it was held, Territory where it reappeared): only that
	// player and the card's owner see the escape (api.projectReport).
	Holder models.PlayerID `json:"holder,omitempty"`
	// VictimOwner, Commissioner and CommissionerName describe an assassination:
	// the owner of the victim (Noble), and the noble who commissioned the
	// killing, whom only the card's owner may see
	// (api.visibleSeasonEffects). Owner is the player who played the card.
	VictimOwner      models.PlayerID  `json:"victimOwner,omitempty"`
	Commissioner     models.NobleCode `json:"commissioner,omitempty"`
	CommissionerName string           `json:"commissionerName,omitempty"`
	// Dignity is the dignity a trial revealed on the executed lady.
	Dignity models.Dignity `json:"dignity,omitempty"`
	// Fief is the title (e.g. "Baronnie") of the fief the effect applies to,
	// set only for the seigneurial tax card: Territory already carries the
	// fief's capital for that card.
	Fief models.FiefTitle `json:"fief,omitempty"`
}

// RumorHearing is the number of hand rumors a player hears in a report: Count,
// plus or minus Spread (special_orders.rumors_spread of balance.yaml).
type RumorHearing struct {
	Count  int `json:"count"`
	Spread int `json:"spread"`
}

// AlwaysHeardRumorPrefix starts the key of the rumors every player hears (the
// calamity rumor, a killing): the other rumors are drawn per player.
const AlwaysHeardRumorPrefix = "rumor.always."

func (r RumorReport) AlwaysHeard() bool { return strings.HasPrefix(r.Key, AlwaysHeardRumorPrefix) }

type RumorReport struct {
	Key   string `json:"key"`
	Level int    `json:"level,omitempty"`
}

type WinterInvestmentReport struct {
	// Troops and Army tell the troops a recruitment, a D T order or the end of
	// winter added to or took out of an army.
	Troops         int                  `json:"troops,omitempty"`
	Army           models.ArmyID        `json:"army,omitempty"`
	Kind           EventType            `json:"kind"`
	Player         models.PlayerID      `json:"player"`
	Outcome        Outcome              `json:"outcome"`
	Cost           int                  `json:"cost"`
	Source         models.TerritoryID   `json:"source,omitempty"`
	Target         models.TerritoryID   `json:"target,omitempty"`
	Amount         int                  `json:"amount,omitempty"`
	Territory      models.TerritoryID   `json:"territory,omitempty"`
	Infrastructure models.InfraID       `json:"infrastructure,omitempty"`
	Type           models.InfraType     `json:"type,omitempty"`
	Level          int                  `json:"level,omitempty"`
	Noble          models.NobleID       `json:"noble,omitempty"`
	NobleCode      models.NobleCode     `json:"nobleCode,omitempty"`
	NobleName      string               `json:"nobleName,omitempty"`
	Title          models.FiefTitle     `json:"title,omitempty"`
	Territories    []models.TerritoryID `json:"territories,omitempty"`
	Reason         string               `json:"reason,omitempty"`
	Dignity        models.Dignity       `json:"dignity,omitempty"`
	// ClaimTarget and ClaimTargetName identify the noble an EventTypeClaim
	// heir claims the titles of.
	ClaimTarget     models.NobleCode `json:"claimTarget,omitempty"`
	ClaimTargetName string           `json:"claimTargetName,omitempty"`
	// SecretCode and SecretName are the lady an EventTypeEonIdentity entry
	// reveals behind the male noble: private to the owner.
	SecretCode models.NobleCode    `json:"secretCode,omitempty"`
	SecretName string              `json:"secretName,omitempty"`
	Order      *models.WinterOrder `json:"order,omitempty"`
	// CardKind and DeckType name the card or appeasement order of a rejection
	// that has no winter order.
	CardKind models.CardKind      `json:"cardKind,omitempty"`
	DeckType models.DeckOrderType `json:"deckType,omitempty"`
}

// MarriageReport announces one marriage concluded this winter, or a failed
// negotiation (Outcome failure: the Noble's owner proposed, the Spouse's owner
// did not answer in kind), see specs/succession.md § Conclusion d'un mariage.
// It is public: every viewer receives it, as an announcement or a rumor.
type MarriageReport struct {
	Outcome     Outcome          `json:"outcome"`
	Noble       models.NobleID   `json:"noble"`
	NobleCode   models.NobleCode `json:"nobleCode"`
	NobleName   string           `json:"nobleName"`
	Owner       models.PlayerID  `json:"owner"`
	Spouse      models.NobleID   `json:"spouse"`
	SpouseCode  models.NobleCode `json:"spouseCode"`
	SpouseName  string           `json:"spouseName"`
	SpouseOwner models.PlayerID  `json:"spouseOwner"`
}

// FiefReport is one fief lifecycle change outside its constitution or
// attribution (those, plus the default attribution of a still-vacant fief at
// the end of winter, are recorded in Winter.Investments alongside the other
// investment orders): a conquered fief transferred to a new owner, a fief
// left vacant by the death of its titleholder, a fief dissolved for losing
// its capital's castle, or a non-capital member newly occupied by an army
// (including a NEUTRAL revolt) whose owner differs from the fief's. For that
// last kind, Territory is the occupied member (distinct from Capital, which
// still identifies the fief) and Occupant is the occupying army's owner; the
// reason "capital" marks the capital itself occupied by an army that cannot
// conquer it. Usurpations and their settlement (titres.md "Conquête d'un fief
// par un noble") are reported with their reason, and a renounced claim or
// title as a title_renounced entry.
type FiefReport struct {
	Kind          EventType            `json:"kind"`
	Owner         models.PlayerID      `json:"owner"`
	PreviousOwner models.PlayerID      `json:"previousOwner,omitempty"`
	Capital       models.TerritoryID   `json:"capital"`
	Title         models.FiefTitle     `json:"title"`
	Territories   []models.TerritoryID `json:"territories"`
	Territory     models.TerritoryID   `json:"territory,omitempty"`
	Occupant      models.PlayerID      `json:"occupant,omitempty"`
	Noble         models.NobleID       `json:"noble,omitempty"`
	NobleName     string               `json:"nobleName,omitempty"`
	// ExiledName is the display name of the noble a usurpation ousted (or of
	// the fallen usurper of a restoration). TargetName is the noble a renounced
	// claim bore on.
	ExiledName string `json:"exiledName,omitempty"`
	TargetName string `json:"targetName,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// WinterHandoutReport is one resource a capital handed to an empty node of its
// grid at the end of the winter.
type WinterHandoutReport struct {
	Owner       models.PlayerID    `json:"owner,omitempty"`
	Source      models.TerritoryID `json:"source"`
	Destination models.TerritoryID `json:"destination"`
	Amount      int                `json:"amount"`
}

type WinterStockReport struct {
	Territory   models.TerritoryID `json:"territory"`
	Owner       models.PlayerID    `json:"owner,omitempty"`
	StockBefore int                `json:"stockBefore"`
	StockAfter  int                `json:"stockAfter"`
}

// BuildTurnReport converts value-only engine events into the typed report
// consumed by the API and frontend. It does not inspect resolution internals.
func BuildTurnReport(before, after *models.GameState, events []Event, receptions []ReceptionReport) TurnReport {
	return BuildTurnReportWithHandLimit(before, after, events, receptions, 4)
}

func BuildTurnReportWithHandLimit(before, after *models.GameState, events []Event, receptions []ReceptionReport, handLimit int) TurnReport {
	return BuildTurnReportWithBalance(before, after, events, receptions, handLimit, assetgen.Balance{})
}

// BuildTurnReportWithBalance is BuildTurnReportWithHandLimit with the balance
// needed to score marriage bonuses in the player reports.
func BuildTurnReportWithBalance(before, after *models.GameState, events []Event, receptions []ReceptionReport, handLimit int, balance assetgen.Balance) TurnReport {
	report := TurnReport{
		Players:       []PlayerReport{},
		Receptions:    []ReceptionReport{},
		Income:        []IncomeReport{},
		Mills:         []MillReport{},
		Tithes:        []TitheIncomeReport{},
		Production:    []ProductionReport{},
		Consumption:   []ConsumptionReport{},
		Combats:       []CombatReport{},
		Orders:        []OrderReport{},
		Transfers:     []TransferReport{},
		Movements:     []ArmyMovement{},
		Moves:         []MoveReport{},
		Nobles:        []NobleReport{},
		SeasonEffects: []SeasonEffectReport{},
		Rumors:        []RumorReport{},
		Cards:         []CardReport{},
		Fiefs:         []FiefReport{},
		Marriages:     []MarriageReport{},
		Elections:     []ElectionResult{},
		Candidacies:   []CandidacyReport{},
		Discards:      []OrderDiscard{},
		NoOrders:      []models.PlayerID{},
		SpiedHands:    buildSpiedHands(after),
		Gifts:         []GiftReport{},
	}
	report.Receptions = append(report.Receptions, receptions...)
	if before != nil {
		report.Header = before.Calendar()
		if before.Phase() == models.TurnPhaseWinter {
			report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
		}
	}
	report.Players = buildPlayerReports(before, after, balance)
	report.HeadAlliances = HeadAlliances(after, balance)
	// The call to candidacies has no rumors: nothing is played nor drawn.
	if after != nil && (before == nil || before.Phase() != models.TurnPhaseCandidacy) {
		report.RumorHearing = RumorHearing{Count: len(after.Players), Spread: balance.SpecialOrders.RumorsSpread}
		for _, event := range currentHandRumorEvents(after, handLimit) {
			report.Rumors = append(report.Rumors, RumorReport{Key: event.RumorKey, Level: event.RumorLevel})
		}
	}

	if before != nil && after != nil && after.SpecialDeck != nil && before.Phase() == models.TurnPhaseRegular {
		if rumor, ok := calamityRumor(after, balance); ok {
			report.Rumors = append(report.Rumors, rumor)
		}
	}

	armiesByID := make(map[models.ArmyID]models.Army)
	chainsByID := make(map[models.ChainID]models.Chain)
	noblesByID := make(map[models.NobleID]models.Noble)
	if before != nil {
		for _, army := range before.Armies {
			armiesByID[army.ID] = army
		}
		for _, chain := range before.Chains {
			chainsByID[chain.ID] = chain
		}
		for _, noble := range before.Nobles {
			noblesByID[noble.ID] = noble
		}
	}

	afterNobles := make(map[models.NobleID]models.Noble)
	if after != nil {
		for _, noble := range after.Nobles {
			afterNobles[noble.ID] = noble
		}
	}

	progressions := make(map[string]Event)
	orderIndexes := make(map[string]int)
	interceptions := make(map[string]models.TerritoryID)
	transferEvents := make(map[string]Event)
	for _, event := range events {
		if event.Type == EventTypeChainProgression {
			progressions[eventKey(event.ChainID, event.OrderID)] = event
		}
	}
	consumptionByArmy := make(map[models.ArmyID]*ConsumptionReport)
	for _, event := range events {
		switch event.Type {
		case EventTypeIncome:
			income := IncomeReport{
				Owner: event.OwnerID, Destination: event.DestinationID, Region: event.RegionSeed, FiefTerritories: event.FiefTerritories,
				Territories: event.TerritoryCount, Villages: event.VillageCount, VillageIncome: event.IncomeVillages, TerritoryAmount: event.TerritoryAmount,
				Base: event.BaseProduction, Bonus: event.BonusProduction,
				Suppressed: event.SuppressedProduction, Credited: event.Production,
				StockAfter: event.StockAfter, Lost: event.Lost, Source: event.Reason, Taxed: event.TerritoryID,
				Kind: event.IncomeKind, LostRents: event.LostRents,
			}
			if event.FiefID != "" {
				income.Fief = event.DestinationID
				income.Title = event.FiefTitle
			}
			report.Income = append(report.Income, income)
		case EventTypeMillProduction:
			report.Mills = append(report.Mills, MillReport{
				Territory: event.TerritoryID, Owner: event.OwnerID, Level: event.Level,
				Fief: event.FiefCapitalID, Region: event.RegionSeed,
				Destination: event.DestinationID, Production: event.Production,
				Bonus: event.BonusProduction, Suppressed: event.SuppressedProduction,
				Tithed: event.TithedProduction,
			})
		case EventTypeTitheIncome:
			report.Tithes = append(report.Tithes, TitheIncomeReport{
				Region: event.RegionSeed, Owner: event.OwnerID,
				Capital: event.DestinationID, Amount: event.Production,
			})
		case EventTypeProduction:
			report.Production = append(report.Production, ProductionReport{
				Territory: event.TerritoryID, Region: event.RegionSeed, Owner: event.OwnerID,
				TerrainRations: event.TerrainRations,
				BonusRations:   event.BonusRations, SuppressedRations: event.SuppressedRations,
				BaseProduction: event.BaseProduction, MillProduction: event.MillProduction,
				BonusProduction: event.BonusProduction, SuppressedProduction: event.SuppressedProduction,
				Produced: event.Production, SentToRations: event.SentRations,
				StockBefore:   event.StockBefore,
				StockConsumed: event.StockConsumed, StockAfter: event.StockAfter,
			})
		case EventTypeConsumption:
			missing := max(0, event.Demand-event.ReceivedLocal-event.ReceivedTransfer)
			consumptionByArmy[event.ArmyID] = &ConsumptionReport{
				Army: event.ArmyID, Owner: event.OwnerID, Territory: event.TerritoryID,
				Source: event.SourceID,
				Size:   event.Troops, Demand: event.Demand,
				ReceivedLocal: event.ReceivedLocal, ReceivedTransfer: event.ReceivedTransfer,
				TotalReceived:         event.ReceivedLocal + event.ReceivedTransfer,
				Missing:               missing,
				Famine:                missing > 0,
				Warned:                event.Warned,
				SavedByPillage:        event.SavedByPillage,
				TroopsLost:            event.TroopsLost,
				SuppliedStrength:      event.SuppliedStrength,
				Destroyed:             event.Destroyed,
				PillageInfrastructure: event.InfrastructureType,
				ResourceCredit:        event.ResourceCredit,
				CreditTerritory:       event.CreditTerritoryID,
			}
		case EventTypeFamine:
			// Player famines are merged into their consumption line; neutral
			// armies are not part of the consumption ledger and surface here.
			if event.OwnerID == models.NeutralPlayerID {
				report.SeasonEffects = append(report.SeasonEffects, SeasonEffectReport{
					Kind: event.Type, Region: event.RegionSeed, Territory: event.TerritoryID,
					SizeBefore: event.Troops, SizeAfter: event.Troops - event.TroopsLost,
				})
			}
		case EventTypeCardCanceled:
			report.SeasonEffects = append(report.SeasonEffects, SeasonEffectReport{
				Kind: event.Type, CardKind: event.CardKind, Region: event.RegionSeed,
				Territory: event.TerritoryID, Season: event.Season,
			})
		case EventTypeCombat:
			contenders := append([]CombatContender{}, event.Contenders...)
			supporters := append([]models.ArmyID(nil), event.SupporterIDs...)
			cutSupporters := append([]models.ArmyID{}, event.CutSupporterIDs...)
			report.Combats = append(report.Combats, CombatReport{
				Territory: event.TerritoryID, BaseDefense: event.BaseDefense, Defense: event.Defense,
				CastleBonus: event.CastleBonus, Contenders: contenders, Supporters: supporters,
				Winner: event.WinnerArmyID, Dislodged: event.DislodgedArmyID,
				CutSupporters: cutSupporters, Reason: event.Reason,
				Standoff: event.Reason == "standoff",
			})
		case EventTypeOrderOutcome:
			entry := OrderReport{
				Army: event.ArmyID, Chain: event.ChainID, Order: event.OrderID, Type: event.OrderType,
				Source: event.SourceID, Target: event.TargetID, Outcome: event.Outcome,
				Reason: event.Reason, Progression: event.Progression,
			}
			if army, exists := armiesByID[event.ArmyID]; exists {
				entry.Owner = army.OwnerID
			}
			if chain, exists := chainsByID[event.ChainID]; exists {
				if noble, nobleExists := noblesByID[chain.NobleID]; nobleExists {
					entry.Noble = models.NobleCode(noble.Code)
					entry.NobleName = before.NobleDisplayName(noble)
				}
				for _, order := range chain.Orders {
					if order.ID != event.OrderID {
						continue
					}
					entry.Type = order.Type
					entry.Amount = order.Amount
					entry.Source = order.PositionID
					entry.Targets = append([]models.TerritoryID(nil), order.TargetIDs...)
					if len(entry.Targets) > 0 {
						entry.Target = entry.Targets[0]
					}
					entry.Counts = append([]int(nil), order.Counts...)
					entry.NobleAssignments = cloneNobleAssignments(order.NobleAssignments)
					entry.Liaison = order.Liaison
					break
				}
			}
			if progression, exists := progressions[eventKey(event.ChainID, event.OrderID)]; exists {
				entry.IndexBefore = progression.IndexBefore
				entry.IndexAfter = progression.IndexAfter
				entry.Progression = progression.Progression
			}
			orderIndexes[eventKey(event.ChainID, event.OrderID)] = len(report.Orders)
			report.Orders = append(report.Orders, entry)
		case EventTypeTransfer:
			if event.Phase == winterPhase && report.Winter != nil {
				orderCopy := (*models.WinterOrder)(nil)
				if event.WinterOrder != nil {
					copy := *event.WinterOrder
					orderCopy = &copy
				}
				report.Winter.Investments = append(report.Winter.Investments, WinterInvestmentReport{
					Kind: EventTypeTransfer, Player: event.OwnerID, Outcome: event.Outcome,
					Cost: event.ResourceSpent, Source: event.SourceID, Target: event.TargetID,
					Amount: event.ResourceAmount, Reason: event.Reason, Order: orderCopy,
				})
				continue
			}
			if event.InterceptedAt != "" {
				interceptions[eventKey(event.ChainID, event.OrderID)] = event.InterceptedAt
			}
			transferEvents[eventKey(event.ChainID, event.OrderID)] = event
		case EventTypeMovement, EventTypeFusion, EventTypePillage,
			EventTypeRetreat, EventTypeArmyDestroyed, EventTypeControlChanged:
			report.Moves = append(report.Moves, MoveReport{
				Kind: event.Type, Army: event.ArmyID, OtherArmy: event.OtherArmyID,
				Armies: append([]models.ArmyID(nil), event.ArmyIDs...), Territory: event.TerritoryID,
				Source: event.SourceID, Target: event.TargetID, Destination: event.DestinationID,
				AttackerOrigin: event.AttackerOriginID, OrderType: event.OrderType, Outcome: event.Outcome,
				Reason: event.Reason, Infrastructure: event.InfrastructureID,
				InfrastructureType: event.InfrastructureType, ResourceCredit: event.ResourceCredit,
				ResourceAmount: event.ResourceAmount, Partial: event.Partial, CreditTerritory: event.CreditTerritoryID,
				PreviousOwner: event.PreviousOwnerID, Owner: event.OwnerID,
				DestinationKind: event.DestinationKind, TroopsMerged: event.TroopsMerged,
			})
		case EventTypeNobleMovement, EventTypeCapture, EventTypeNobleTransfer:
			noble := afterNobles[event.NobleID]
			report.Nobles = append(report.Nobles, NobleReport{
				Kind: event.Type, Noble: event.NobleID, Code: models.NobleCode(noble.Code), Name: after.NobleDisplayName(noble),
				Owner: noble.OwnerID, Army: event.ArmyID, Territory: event.TerritoryID,
				Source: event.SourceID, Destination: event.DestinationID, PreviousStatus: event.PreviousStatus,
				Status: event.Status, Captor: event.CaptorPlayerID,
			})
			if event.Type == EventTypeCapture && event.Phase == winterPhase && report.Winter != nil && event.WinterOrder != nil {
				orderCopy := *event.WinterOrder
				report.Winter.Investments = append(report.Winter.Investments, WinterInvestmentReport{
					Kind: event.Type, Player: event.OwnerID, Outcome: OutcomeSuccess,
					Cost: event.ResourceSpent, Territory: event.TerritoryID,
					Noble: event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName,
					Order: &orderCopy,
				})
			}
			if event.Type == EventTypeNobleTransfer && report.Winter != nil && event.WinterOrder != nil {
				orderCopy := *event.WinterOrder
				report.Winter.Investments = append(report.Winter.Investments, WinterInvestmentReport{
					Kind: event.Type, Player: event.OwnerID, Outcome: OutcomeSuccess, Territory: event.TerritoryID,
					Noble: event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName,
					Cost: event.ResourceSpent, Order: &orderCopy,
				})
			}

		case EventTypeRumor:
			if report.Winter == nil {
				report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
			}
			report.Winter.Rumors = append(report.Winter.Rumors, RumorReport{Key: event.RumorKey, Level: event.RumorLevel})
		case EventTypeCalamityScheduled, EventTypeDeckDiscard, EventTypeDeckOrderPlayed, EventTypeDeckRestore:
			// The calamities set for the coming seasons stay secret: only the
			// one that strikes in a turn is reported (it may have been canceled).
			// A ritual's omens are the deliberate exception.
			if event.Type == EventTypeCalamityScheduled && !event.Ritual {
				continue
			}
			card := CardReport{EventType: event.Type, Kind: event.CardKind, Player: event.OwnerID, Region: event.RegionSeed, Season: event.Season, Outcome: OutcomeSuccess, Ritual: event.Ritual,
				Noble: event.NobleCode, NobleName: event.NobleName, Commissioner: event.CommissionerCode, CommissionerName: event.CommissionerName}
			report.Cards = append(report.Cards, card)
			if event.Phase == winterPhase {
				if report.Winter == nil {
					report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
				}
				report.Winter.Cards = append(report.Winter.Cards, card)
			}
		case EventTypeCardGiven, EventTypeCardReceived, EventTypeCardGiftRejected, EventTypeHandOverflowDiscard:
			report.Gifts = append(report.Gifts, GiftReport{
				EventType: event.Type, Player: event.OwnerID, Other: event.OtherPlayerID, Kind: event.CardKind,
				CardCode: event.CardCode, CardType: event.CardType, CardName: event.CardName, Reason: event.Reason,
			})
		case EventTypeCalamityApplied, EventTypeCalamityCanceled, EventTypeBonusEffect, EventTypeNeutralArmy, EventTypeArmyRevolt, EventTypeRevoltNobleDeath, EventTypeRevoltAppeased, EventTypePlagueDeath, EventTypePlagueSurvived, EventTypeBadWeatherBlocked, EventTypeFamineLoss, EventTypeBadWeatherLoss, EventTypeSacrifice, EventTypeTrial, EventTypeTunnel, EventTypeAmbush, EventTypeSlaughter, EventTypeReinforcement, EventTypeAssassination, EventTypeJustice, EventTypeAssassinationRevealed, EventTypeEonUnmasked, EventTypeDignityRevealed, EventTypeExcommunication, EventTypeExcommunicationLifted:
			report.SeasonEffects = append(report.SeasonEffects, SeasonEffectReport{
				Kind: event.Type, CardKind: event.CardKind, Region: event.RegionSeed, Season: event.Season,
				Owner: event.OwnerID, Army: event.ArmyID, Noble: event.NobleCode, NobleName: event.NobleName,
				Territory: event.TerritoryID, Target: event.TargetID, Troops: event.Troops, SizeBefore: event.SizeBefore,
				SizeAfter: event.SizeAfter, Cards: event.Cards, ProductionLost: event.Production, RationsLost: event.RationsLost,
				Reason: event.Reason, Dignity: event.Dignity, Fief: event.FiefTitle, Cost: event.Cost,
				Holder: event.CaptorPlayerID, VictimOwner: event.PreviousOwnerID,
				Commissioner: event.CommissionerCode, CommissionerName: event.CommissionerName,
			})
			if event.Type == EventTypeAssassination {
				// The public rumor tells that a killing took place, never who ordered it.
				report.Rumors = append(report.Rumors, RumorReport{Key: "rumor.always.assassination.killing"})
			}
		case EventTypeWinterHandout, EventTypeWinterStock, EventTypeRecruit, EventTypeTroopsDemobilized, EventTypeTroopsDisbanded, EventTypeBuild, EventTypeUpgrade, EventTypeFortify,
			EventTypeRejected, EventTypeRitual, EventTypeEonIdentity, EventTypeCapitalElected, EventTypeNobleDraw, EventTypeNobleDiscard, EventTypeDignity, EventTypeClaim, EventTypeCardinalPurchase, EventTypeInquiry, EventTypeTrialFiled, EventTypeFiefFounded, EventTypeFiefAssigned, EventTypeFiefAnnexed, EventTypeFiefSplit, EventTypeFiefRankChanged, EventTypeFiefAutoAssigned, EventTypeRoyalAccord, EventTypeFiefGranted:
			if report.Winter == nil {
				report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
			}
			if event.Type == EventTypeWinterHandout {
				report.Winter.Handouts = append(report.Winter.Handouts, WinterHandoutReport{
					Owner: event.OwnerID, Source: event.SourceID,
					Destination: event.DestinationID, Amount: event.ResourceAmount,
				})
				continue
			}
			if event.Type == EventTypeWinterStock {
				report.Winter.Stocks = append(report.Winter.Stocks, WinterStockReport{
					Territory: event.TerritoryID, Owner: event.OwnerID,
					StockBefore: event.StockBefore, StockAfter: event.StockAfter,
				})
				continue
			}
			if event.Type == EventTypeCapitalElected && event.Automatic {
				continue
			}
			investment := WinterInvestmentReport{
				Kind: event.Type, Player: event.OwnerID, Territory: event.TerritoryID,
				Outcome:        OutcomeSuccess,
				Cost:           event.ResourceSpent,
				Infrastructure: event.InfrastructureID, Type: event.InfrastructureType,
				Level: event.Level, Noble: event.NobleID, NobleCode: event.NobleCode,
				NobleName:   event.NobleName,
				Title:       event.FiefTitle,
				Territories: append([]models.TerritoryID(nil), event.FiefTerritories...),
				Reason:      event.Reason,
				Dignity:     event.Dignity,
				Troops:      event.Troops,
				Army:        event.ArmyID,
			}
			if event.Type == EventTypeEonIdentity {
				investment.SecretCode = event.SecretCode
				investment.SecretName = event.SecretName
			}
			if event.Type == EventTypeClaim {
				investment.ClaimTarget = event.SpouseNobleCode
				investment.ClaimTargetName = event.SpouseNobleName
			}
			if event.Type == EventTypeRejected {
				investment.Outcome = OutcomeFailure
				investment.Cost = 0
				investment.CardKind, investment.DeckType = event.CardKind, event.DeckType
			}
			if event.WinterOrder != nil {
				order := *event.WinterOrder
				investment.Order = &order
			}
			report.Winter.Investments = append(report.Winter.Investments, investment)
		case EventTypeProsperityFounded:
			if report.Winter == nil {
				report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
			}
			report.Winter.Investments = append(report.Winter.Investments, WinterInvestmentReport{
				Kind: EventTypeProsperityFounded, Player: event.OwnerID, Outcome: OutcomeSuccess,
				Source: event.SourceID, Target: event.DestinationID,
				Infrastructure: event.InfrastructureID, Type: event.InfrastructureType,
				Reason: event.Reason,
			})
		case EventTypeFiefConquered, EventTypeFiefVacated, EventTypeFiefDissolved, EventTypeFiefTitleSettled, EventTypeTitleRenounced:
			report.Fiefs = append(report.Fiefs, FiefReport{
				Kind: event.Type, Owner: event.OwnerID, PreviousOwner: event.PreviousOwnerID,
				Capital: event.TerritoryID, Title: event.FiefTitle,
				Territories: append([]models.TerritoryID(nil), event.FiefTerritories...),
				Noble:       event.NobleID, NobleName: event.NobleName, Reason: event.Reason,
				ExiledName: event.ExiledNobleName,
				TargetName: event.SpouseNobleName,
			})
		case EventTypeMarriageRefused:
			// The player who did not order the marriage sees it refused; every
			// other player only gets the failed negotiation as a rumor.
			report.Marriages = append(report.Marriages, MarriageReport{
				Outcome: OutcomeFailure,
				Noble:   event.SpouseNobleID, NobleCode: event.SpouseNobleCode, NobleName: event.SpouseNobleName, Owner: event.SpouseOwnerID,
				Spouse: event.NobleID, SpouseCode: event.NobleCode, SpouseName: event.NobleName, SpouseOwner: event.OwnerID,
			})
			if report.Winter == nil {
				report.Winter = &WinterReport{Investments: []WinterInvestmentReport{}, Stocks: []WinterStockReport{}, Cards: []CardReport{}, Rumors: []RumorReport{}}
			}
			report.Winter.Investments = append(report.Winter.Investments, WinterInvestmentReport{
				Kind: event.Type, Player: event.OwnerID, Outcome: OutcomeFailure,
				Noble: event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName,
				Reason: "marriage_refused",
			})
		case EventTypeElectionResult:
			if event.Election != nil {
				report.Elections = append(report.Elections, *event.Election)
			}
		case EventTypeCandidacyDeclared:
			if event.Election != nil {
				report.Candidacies = append(report.Candidacies, CandidacyReport{
					Kind: event.Election.Kind, Region: event.Election.Region, Seat: event.Election.Seat,
					Noble: event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName, Owner: event.OwnerID,
				})
			}
		case EventTypeMarriageDissolved:
			report.Marriages = append(report.Marriages, MarriageReport{
				Outcome: OutcomeDissolved,
				Noble:   event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName, Owner: event.OwnerID,
				Spouse: event.SpouseNobleID, SpouseCode: event.SpouseNobleCode, SpouseName: event.SpouseNobleName, SpouseOwner: event.SpouseOwnerID,
			})
		case EventTypeMarriage:
			report.Marriages = append(report.Marriages, MarriageReport{
				Outcome: OutcomeSuccess,
				Noble:   event.NobleID, NobleCode: event.NobleCode, NobleName: event.NobleName, Owner: event.OwnerID,
				Spouse: event.SpouseNobleID, SpouseCode: event.SpouseNobleCode, SpouseName: event.SpouseNobleName, SpouseOwner: event.SpouseOwnerID,
			})
		case EventTypeFiefMemberOccupied:
			report.Fiefs = append(report.Fiefs, FiefReport{
				Kind: event.Type, Owner: event.OwnerID, Occupant: event.CaptorPlayerID,
				Capital: event.DestinationID, Title: event.FiefTitle,
				Territory: event.TerritoryID, Reason: event.Reason,
			})
		case EventTypeChainProgression:
			if index, exists := orderIndexes[eventKey(event.ChainID, event.OrderID)]; exists {
				report.Orders[index].Progression = event.Progression
				report.Orders[index].IndexBefore = event.IndexBefore
				report.Orders[index].IndexAfter = event.IndexAfter
			}
		}
	}
	for index := range report.Orders {
		order := &report.Orders[index]
		order.InterceptedAt = interceptions[eventKey(order.Chain, order.Order)]
		if order.Type == models.OrderTypeTransfer {
			report.Transfers = append(report.Transfers, buildTransferReport(*order, transferEvents))
		}
	}
	armyIDs := make([]models.ArmyID, 0, len(consumptionByArmy))
	for armyID := range consumptionByArmy {
		armyIDs = append(armyIDs, armyID)
	}
	sortArmyIDs(armyIDs)
	for _, armyID := range armyIDs {
		report.Consumption = append(report.Consumption, *consumptionByArmy[armyID])
	}
	report.Movements = buildMovements(report.Combats, report.Orders)
	return report
}

// buildTransferReport reads a transfer order as a ledger entry: the event of
// its delivery when there is one, else the order and its failure.
func buildTransferReport(order OrderReport, events map[string]Event) TransferReport {
	transfer := TransferReport{
		Chain: order.Chain, Order: order.Order, Army: order.Army, Owner: order.Owner,
		Source: order.Source, Target: order.Target, Requested: order.Amount,
		Outcome: order.Outcome, Reason: order.Reason,
	}
	event, delivered := events[eventKey(order.Chain, order.Order)]
	if !delivered {
		return transfer
	}
	transfer.Owner, transfer.Source, transfer.Target = event.OwnerID, event.SourceID, event.TargetID
	transfer.Recipient, transfer.Amount, transfer.Partial = event.RecipientPlayerID, event.ResourceAmount, event.Partial
	transfer.Outcome, transfer.Reason = event.Outcome, event.Reason
	transfer.InterceptedAt, transfer.InterceptorArmy, transfer.InterceptorOwner = event.InterceptedAt, event.InterceptorArmyID, event.InterceptorOwnerID
	return transfer
}

// BuildReport is kept as a concise alias for callers that use the report
// package terminology directly.
func BuildReport(before, after *models.GameState, events []Event, receptions []ReceptionReport) TurnReport {
	return BuildTurnReport(before, after, events, receptions)
}

func buildPlayerReports(before, after *models.GameState, balance assetgen.Balance) []PlayerReport {
	players := []models.Player{}
	if after != nil {
		players = append(players, after.Players...)
	} else if before != nil {
		players = append(players, before.Players...)
	}
	reports := make([]PlayerReport, 0, len(players))
	beforeScores := ComputeScores(before, balance)
	afterScores := ComputeScores(after, balance)
	for _, player := range players {
		report := PlayerReport{
			ID:              player.ID,
			Name:            player.Name,
			ScoreBefore:     beforeScores[player.ID],
			ScoreAfter:      afterScores[player.ID],
			Armies:          []ArmyReport{},
			Nobles:          []NobleReport{},
			Infrastructures: []InfrastructureReport{},
		}
		report.ResourcesBefore, report.ControlledBefore = playerTerritoryTotals(before, player.ID)
		report.ResourcesAfter, report.ControlledAfter = playerTerritoryTotals(after, player.ID)
		if after != nil {
			afterControllers := after.TerritoryControllers()
			for _, army := range after.Armies {
				if army.OwnerID == player.ID {
					report.Armies = append(report.Armies, ArmyReport{ID: army.ID, Owner: army.OwnerID, Territory: army.TerritoryID, Size: army.Size})
				}
			}
			for _, noble := range after.Nobles {
				if noble.OwnerID == player.ID {
					report.Nobles = append(report.Nobles, NobleReport{Noble: noble.ID, Code: models.NobleCode(noble.Code), Name: after.NobleDisplayName(noble), Owner: noble.OwnerID, Territory: noble.LocationID, Status: noble.Status})
				}
			}
			for _, infrastructure := range after.Infrastructures {
				if afterControllers[infrastructure.TerritoryID] == player.ID {
					report.Infrastructures = append(report.Infrastructures, InfrastructureReport{ID: infrastructure.ID, Type: infrastructure.Type, Level: infrastructure.Level, Territory: infrastructure.TerritoryID})
				}
			}
		}
		sort.Slice(report.Armies, func(i, j int) bool { return report.Armies[i].ID < report.Armies[j].ID })
		sort.Slice(report.Nobles, func(i, j int) bool { return report.Nobles[i].Noble < report.Nobles[j].Noble })
		sort.Slice(report.Infrastructures, func(i, j int) bool { return report.Infrastructures[i].ID < report.Infrastructures[j].ID })
		reports = append(reports, report)
	}
	return reports
}

func playerTerritoryTotals(state *models.GameState, playerID models.PlayerID) (int, int) {
	if state == nil {
		return 0, 0
	}
	resources := 0
	controlled := 0
	controllers := state.TerritoryControllers()
	for _, territory := range state.Territories {
		territoryState := state.TerritoryStates[territory.ID]
		if controller, isControlled := controllers[territory.ID]; !isControlled || controller != playerID {
			continue
		}
		controlled++
		resources += territoryState.Resources
	}
	return resources, controlled
}

func eventKey(chainID models.ChainID, orderID models.OrderID) string {
	return fmt.Sprintf("%s/%s", chainID, orderID)
}
