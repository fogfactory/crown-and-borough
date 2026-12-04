package models

// ChainID identifies a stored order chain. IDs are allocated by reception and
// remain stable while the chain exists.
type ChainID string

// OrderID identifies an order within one chain. The parser assigns local IDs
// in source order.
type OrderID string

// NobleCode preserves a noble trigram in syntax-derived dispersion assignments.
// The value "*" represents every remaining noble.
type NobleCode string

// OrderType identifies the operation parsed from an order symbol and consumed
// by static validation and P1.4 resolution.
type OrderType string

const (
	OrderTypeAttack   OrderType = "attack"
	OrderTypeSupport  OrderType = "support"
	OrderTypeHold     OrderType = "hold"
	OrderTypeJoin     OrderType = "join"
	OrderTypePillage  OrderType = "pillage"
	OrderTypeDisperse OrderType = "disperse"
	OrderTypeTransfer OrderType = "transfer"
	// OrderTypeManeuver is the M order: it splits an army into groups sent to
	// adjacent (or the same) territories. It replaces J, D and H.
	OrderTypeManeuver OrderType = "maneuver"
)

// ManeuverRest is the Counts sentinel of a "+" destination: every troop not
// assigned to another destination.
const ManeuverRest = -1

// IsValid reports whether the order type is known to the command model.
func (t OrderType) IsValid() bool {
	switch t {
	case OrderTypeAttack, OrderTypeSupport, OrderTypeHold, OrderTypeJoin,
		OrderTypePillage, OrderTypeDisperse, OrderTypeTransfer, OrderTypeManeuver:
		return true
	}
	return false
}

// WinterOrderType identifies an immediate winter management instruction.
type WinterOrderType string

const (
	WinterOrderTypeRecruitNoble        WinterOrderType = "recruit_noble"
	WinterOrderTypeRecruitTroop        WinterOrderType = "recruit_troop"
	WinterOrderTypeBuild               WinterOrderType = "build"
	WinterOrderTypeElectCapital        WinterOrderType = "elect_capital"
	WinterOrderTypeTransferNoble       WinterOrderType = "transfer_noble"
	WinterOrderTypeHostage             WinterOrderType = "hostage"
	WinterOrderTypeDungeon             WinterOrderType = "dungeon"
	WinterOrderTypeTransfer            WinterOrderType = "transfer"
	WinterOrderTypeFoundFief           WinterOrderType = "found_fief"
	WinterOrderTypeAssignFief          WinterOrderType = "assign_fief"
	WinterOrderTypeAnnexTerritory      WinterOrderType = "annex_territory"
	WinterOrderTypeChangeRank          WinterOrderType = "change_rank"
	WinterOrderTypeMarriage            WinterOrderType = "marriage"
	WinterOrderTypeDrawNoble           WinterOrderType = "draw_noble"
	WinterOrderTypeDignity             WinterOrderType = "play_dignity"
	WinterOrderTypeDiscardNoble        WinterOrderType = "discard_noble_card"
	WinterOrderTypeClaim               WinterOrderType = "claim"
	WinterOrderTypeCandidacy           WinterOrderType = "candidacy"
	WinterOrderTypeVote                WinterOrderType = "vote"
	WinterOrderTypeRitual              WinterOrderType = "ritual"
	WinterOrderTypeExcommunicate       WinterOrderType = "excommunicate"
	WinterOrderTypeLiftExcommunication WinterOrderType = "lift_excommunication"
	WinterOrderTypeBuyCardinal         WinterOrderType = "buy_cardinal"
	WinterOrderTypeInquiry             WinterOrderType = "inquiry"
	WinterOrderTypeDissolveMarriage    WinterOrderType = "dissolve_marriage"
	WinterOrderTypeTrial               WinterOrderType = "trial"
	WinterOrderTypeRenounceClaim       WinterOrderType = "renounce_claim"
	WinterOrderTypeRenounceTitle       WinterOrderType = "renounce_title"
	// Royal orders (W X, W R, W F, W G), issued by the king or the regent and
	// resolved at stage 2a (specs/politique.md § Pouvoirs royaux).
	WinterOrderTypeRoyalAnnex WinterOrderType = "royal_annex"
	WinterOrderTypeRoyalRank  WinterOrderType = "royal_rank"
	WinterOrderTypeRoyalFound WinterOrderType = "royal_found"
	WinterOrderTypeRoyalGrant WinterOrderType = "royal_grant"
)

// IsRoyal reports whether the winter order is a royal order (W X, W R, W F or
// W G), resolved before the management orders.
func (t WinterOrderType) IsRoyal() bool {
	switch t {
	case WinterOrderTypeRoyalAnnex, WinterOrderTypeRoyalRank, WinterOrderTypeRoyalFound, WinterOrderTypeRoyalGrant:
		return true
	}
	return false
}

// IsValid reports whether a winter order type is known to the winter resolver.
func (t WinterOrderType) IsValid() bool {
	switch t {
	case WinterOrderTypeRecruitNoble, WinterOrderTypeRecruitTroop, WinterOrderTypeBuild,
		WinterOrderTypeElectCapital, WinterOrderTypeTransferNoble,
		WinterOrderTypeHostage, WinterOrderTypeDungeon, WinterOrderTypeTransfer,
		WinterOrderTypeFoundFief, WinterOrderTypeAssignFief, WinterOrderTypeAnnexTerritory, WinterOrderTypeChangeRank, WinterOrderTypeMarriage,
		WinterOrderTypeDrawNoble, WinterOrderTypeDignity, WinterOrderTypeDiscardNoble,
		WinterOrderTypeClaim,
		WinterOrderTypeCandidacy, WinterOrderTypeVote, WinterOrderTypeBuyCardinal,
		WinterOrderTypeExcommunicate, WinterOrderTypeLiftExcommunication, WinterOrderTypeRitual, WinterOrderTypeInquiry, WinterOrderTypeTrial,
		WinterOrderTypeRenounceClaim, WinterOrderTypeRenounceTitle,
		WinterOrderTypeRoyalAnnex, WinterOrderTypeRoyalRank, WinterOrderTypeRoyalFound, WinterOrderTypeRoyalGrant:
		return true
	}
	return false
}

// LiaisonMode controls P1.4 progression after an order succeeds or fails.
type LiaisonMode string

const (
	LiaisonModeSingle LiaisonMode = "single"
	LiaisonModeLoop   LiaisonMode = "loop"
)

// IsValid reports whether the liaison mode is known to the command model.
func (m LiaisonMode) IsValid() bool {
	return m == LiaisonModeSingle || m == LiaisonModeLoop
}

// Order is one syntax-derived instruction in an order chain.
type Order struct {
	// ID is assigned by the parser in source order and is consumed by validation,
	// state projection, and P1.4 resolution.
	ID OrderID `json:"id"`
	// Type is parsed from the order symbol and is consumed by validation and P1.4
	// resolution.
	Type OrderType `json:"type"`
	// ArmyID is empty after parsing and set by reception for the receiving army.
	// It lets GameState validation and P1.4 resolution address the applied army.
	ArmyID ArmyID `json:"army,omitempty"`
	// PositionID comes from the explicit territory code in the order line and is
	// required by validation and P1.4 resolution.
	PositionID TerritoryID `json:"position"`
	// TargetIDs come from territory codes in A, S, J, and D orders. Validation
	// checks them and P1.4 resolution consumes them.
	TargetIDs []TerritoryID `json:"targets"`
	// Counts is parallel to TargetIDs for maneuver orders: the number of
	// troops of each destination, or ManeuverRest for "+".
	Counts []int `json:"counts,omitempty"`
	// NobleAssignments comes from D-order asterisks and is consumed by reception
	// coverage checks and P1.4 dispersion resolution.
	NobleAssignments map[TerritoryID][]NobleCode `json:"nobleAssignments"`
	// Liaison comes from parentheses around an order line and is consumed by P1.4
	// progression after the order outcome is known.
	Liaison LiaisonMode `json:"liaison"`
	// Amount is used only by transfer orders and is expressed in resources.
	Amount int `json:"amount,omitempty"`
	// Line is the source line of a freshly parsed order, used to locate
	// submission errors. It is not persisted.
	Line int `json:"-"`
}

// WinterOrder is one direct winter management instruction. Fields irrelevant
// to Type are left at their zero value. For WinterOrderTypeFoundFief,
// TerritoryID holds the capital (also TerritoryIDs[0]) and TerritoryIDs holds
// the whole group in source order; NobleCode is the titleholder. For
// WinterOrderTypeAssignFief, TerritoryID is the fief's capital and NobleCode
// is the noble it is attributed to. For WinterOrderTypeAnnexTerritory,
// TerritoryID is the capital of the annexing fief, TargetID the annexed
// territory and NobleCode the fief's titleholder; for WinterOrderTypeChangeRank,
// TerritoryID is the fief's capital and NobleCode its titleholder
// (specs/politique.md § Seigneurie et annexion). For WinterOrderTypeMarriage, NobleCode is
// the player's own noble and SpouseCode the other player's noble it asks to
// marry (specs/succession.md § Conclusion d'un mariage). For
// WinterOrderTypeRecruitNoble, CardCode is the noble card played from the
// hand and TerritoryID the castle or village where the noble appears. For
// WinterOrderTypeDignity, NobleCode is the player's own noble and CardCode
// the dignity card played on it. For WinterOrderTypeDiscardNoble, CardCode is
// the code (noble trigram or dignity code) of the noble-hand card discarded
// unplayed. WinterOrderTypeDrawNoble carries no field. For
// WinterOrderTypeClaim, NobleCode is the player's own noble, the heir, and
// SpouseCode the noble of another player whose titles it claims. For
// WinterOrderTypeCandidacy and WinterOrderTypeVote, Election names the
// election, NobleCode the candidate and TerritoryID the seed village of the
// bishopric (bishop elections only). For WinterOrderTypeBuyCardinal, NobleCode
// is the player's own bishop promoted to cardinal at the investiture. For
// WinterOrderTypeExcommunicate and WinterOrderTypeLiftExcommunication, NobleCode
// is the targeted noble (papal orders, resolved first: specs/religieux.md
// § Excommunication). For WinterOrderTypeInquiry, NobleCode is the investigating
// cardinal or pope of the player and TargetCode the investigated noble (stage
// 3: specs/religieux.md § Enquête). For WinterOrderTypeTrial, NobleCode is the
// cardinal backing the trial and TargetCode the noble put on trial (filed at
// stage 3, judged at stage 9: specs/religieux.md § Procès à deux cardinaux).
// For WinterOrderTypeRenounceClaim, NobleCode is the player's own heir whose
// claim is given up; for WinterOrderTypeRenounceTitle, NobleCode is the
// player's own noble carrying an exiled or usurped title and TerritoryID the
// capital of that fief (specs/titres.md § Conquête d'un fief par un noble).
type WinterOrder struct {
	ID           OrderID         `json:"id"`
	Type         WinterOrderType `json:"type"`
	TerritoryID  TerritoryID     `json:"territory,omitempty"`
	SourceID     TerritoryID     `json:"source,omitempty"`
	TargetID     TerritoryID     `json:"target,omitempty"`
	TerritoryIDs []TerritoryID   `json:"territories,omitempty"`
	Amount       int             `json:"amount,omitempty"`
	InfraType    InfraType       `json:"infrastructureType,omitempty"`
	NobleCode    NobleCode       `json:"nobleCode,omitempty"`
	SpouseCode   NobleCode       `json:"spouseCode,omitempty"`
	CardCode     string          `json:"cardCode,omitempty"`
	// Eon marks an R N order that plays the chevalier d'Éon card together
	// with the noble card CardCode: the lady appears under a male identity.
	Eon bool `json:"eon,omitempty"`
	// TargetCode is the noble an inquiry investigates or a trial judges
	// (NobleCode is then the investigating or backing cardinal or pope).
	TargetCode NobleCode `json:"targetCode,omitempty"`
	// Election is the election a candidacy or a vote belongs to.
	Election ElectionKind `json:"election,omitempty"`
	// Status is the optional status a noble transfer gives a noble handed to
	// another owner's army (hostage or dungeon); empty keeps its status.
	Status NobleStatus `json:"status,omitempty"`
	// Dignity and Calamity are the two fields of a ritual (D S, D E, D A):
	// the dignity of the noble that performs it (Witch, Enchantress or
	// Astrologue) and the kind of calamity it targets (specs/dames.md §
	// Rituels et calamités).
	Dignity  Dignity  `json:"dignity,omitempty"`
	Calamity CardKind `json:"calamity,omitempty"`
}

type DeckOrderType string

const (
	DeckOrderTypeDiscard DeckOrderType = "discard_card"
	DeckOrderTypePlay    DeckOrderType = "play_card"
	// DeckOrderTypeAppeaseRite is the free revolt appeasement of a cleric
	// (specs/religieux.md § Apaisement de révolte): TargetNobleID is the
	// cleric, TargetTerritoryID the territory. It plays no card and may kill
	// the cleric.
	DeckOrderTypeAppeaseRite DeckOrderType = "appease_rite"
	// DeckOrderTypeAppeasePaid is the safe, paid revolt appeasement of a
	// bishop (in their bishopric), a cardinal or the pope.
	DeckOrderTypeAppeasePaid DeckOrderType = "appease_paid"
)

type DeckOrder struct {
	ID                OrderID       `json:"id"`
	Type              DeckOrderType `json:"type"`
	Kind              CardKind      `json:"kind,omitempty"`
	RegionSeed        TerritoryID   `json:"regionSeed,omitempty"`
	TargetTerritoryID TerritoryID   `json:"targetTerritory,omitempty"`
	// TargetNobleID is the cleric
	// issuing a revolt appeasement, or the detained noble a tunnel card helps
	// escape.
	TargetNobleID NobleID `json:"targetNoble,omitempty"`
	// SourceTerritoryID is, with TargetTerritoryID, the attack a tunnel or
	// ambush card designates: from this origin to the target
	// (specs/ordres-speciaux.md § Cartes jouées sur une attaque).
	SourceTerritoryID TerritoryID `json:"sourceTerritory,omitempty"`
	// CommissionerNobleID is the free noble who commissions the assassination
	// an assassination card plays on TargetNobleID (specs/ordres-speciaux.md
	// § Assassinat).
	CommissionerNobleID NobleID `json:"commissionerNoble,omitempty"`
	// Tithe marks a Tax card played as a tithe on a bishopric rather than a
	// seigneurial tax on a fief, which only the order can tell when the target
	// is both a fief capital and a bishopric seed (religieux.md "Dîme").
	Tithe bool `json:"tithe,omitempty"`
}

func (t DeckOrderType) IsValid() bool {
	return t == DeckOrderTypeDiscard || t == DeckOrderTypePlay || t.IsAppeasement()
}

// IsAppeasement reports whether the order is a revolt appeasement, which
// plays no card.
func (t DeckOrderType) IsAppeasement() bool {
	return t == DeckOrderTypeAppeaseRite || t == DeckOrderTypeAppeasePaid
}

// PendingDisperse records unresolved branches of a looped dispersion after
// completed branches have already left the source army. The command chain stays
// with its original carrier while the residual army retries these branches.
type PendingDisperse struct {
	ArmyID           ArmyID                      `json:"army"`
	SourceID         TerritoryID                 `json:"source"`
	TargetIDs        []TerritoryID               `json:"targets"`
	NobleAssignments map[TerritoryID][]NobleCode `json:"nobleAssignments"`
}

// Chain is a received sequence of orders carried by one army.
type Chain struct {
	// ID is allocated by reception and remains stable while the chain exists.
	ID ChainID `json:"id,omitempty"`
	// NobleID comes from the parsed header and identifies the noble that emitted
	// this chain.
	NobleID NobleID `json:"noble"`
	// ArmyID is empty after parsing and set by reception for the army carrying
	// this chain.
	ArmyID ArmyID `json:"army,omitempty"`
	// Orders are parsed in source order and progressed by CurrentIndex in P1.4.
	Orders []Order `json:"orders"`
	// CurrentIndex is set to zero by reception and advanced by P1.4 resolution.
	CurrentIndex int `json:"currentIndex"`
	// EmittedTurn is the game turn at which the chain was received. Chains
	// stored before the field existed leave it zero; use EffectiveEmittedTurn.
	EmittedTurn int `json:"emittedTurn,omitempty"`
	// PendingDisperse is set only while a looped D retries its unresolved
	// residual branches. It is internal resolution state, not source syntax.
	PendingDisperse *PendingDisperse `json:"pendingDisperse,omitempty"`
}

// EffectiveEmittedTurn returns the turn at which the chain was emitted: the
// recorded EmittedTurn, or, for a chain stored without it, the current turn
// minus the number of orders already executed.
func (c Chain) EffectiveEmittedTurn(currentTurn int) int {
	if c.EmittedTurn > 0 {
		return c.EmittedTurn
	}
	return currentTurn - c.CurrentIndex
}
