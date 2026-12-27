package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// Resolution is the deterministic result of resolving one game state. State is
// a deep clone of the input after all resolution phases have completed.
type Resolution struct {
	State  *models.GameState `json:"state"`
	Events []Event           `json:"events"`
	// WinterTrace follows each stock through the end of a winter; empty
	// otherwise.
	WinterTrace []WinterStockTrace `json:"-"`
}

// WinterStockTrace is what one stock held at each step of the end of a
// winter: after the orders (AfterSheet), after the repatriation, after the
// handout (BeforeConservation) and after the conservation (After).
type WinterStockTrace struct {
	Territory          models.TerritoryID
	AfterSheet         int
	AfterRepatriation  int
	BeforeConservation int
	After              int
}

// PillageEffect is what a pillage did to an infrastructure: it degrades it
// instead of always destroying it.
type PillageEffect string

const (
	PillageEffectDestroyed   PillageEffect = "destroyed"
	PillageEffectDowngraded  PillageEffect = "downgraded"
	PillageEffectUnfortified PillageEffect = "unfortified"
	PillageEffectRuined      PillageEffect = "ruined"
)

// EventType identifies the kind of a resolution event.
type EventType string

const (
	EventTypeOrderOutcome     EventType = "order_outcome"
	EventTypeCombat           EventType = "combat"
	EventTypeMovement         EventType = "movement"
	EventTypeFusion           EventType = "fusion"
	EventTypePillage          EventType = "pillage"
	EventTypeRetreat          EventType = "retreat"
	EventTypeArmyDestroyed    EventType = "army_destroyed"
	EventTypeNobleMovement    EventType = "noble_movement"
	EventTypeCapture          EventType = "capture"
	EventTypeControlChanged   EventType = "control_changed"
	EventTypeChainProgression EventType = "chain_progression"
	EventTypeSupply           EventType = "supply"
	EventTypeFamine           EventType = "famine"
	EventTypeTransfer         EventType = "transfer"
	EventTypeWinterStock      EventType = "winter_stock"
	EventTypeWinterHandout    EventType = "winter_handout"
	EventTypeRecruit          EventType = "recruit"
	// EventTypeTroopsDemobilized is a D T order (Troops dismissed from the army
	// ArmyID); EventTypeTroopsDisbanded is the end of winter dropping the troops
	// still in excess of the troop cap.
	EventTypeTroopsDemobilized  EventType = "troops_demobilized"
	EventTypeTroopsDisbanded    EventType = "troops_disbanded"
	EventTypeBuild              EventType = "build"
	EventTypeUpgrade            EventType = "upgrade"
	EventTypeFortify            EventType = "fortify"
	EventTypeRejected           EventType = "rejected"
	EventTypeCapitalElected     EventType = "capital_elected"
	EventTypeNobleTransfer      EventType = "noble_transfer"
	EventTypeDeckDraw           EventType = "deck_draw"
	EventTypeDeckDiscard        EventType = "deck_discard"
	EventTypeDeckRestore        EventType = "deck_restore"
	EventTypeCalamityScheduled  EventType = "calamity_scheduled"
	EventTypeDeckOrderPlayed    EventType = "deck_order_played"
	EventTypeCalamityApplied    EventType = "calamity_applied"
	EventTypeCalamityCanceled   EventType = "calamity_canceled"
	EventTypeBonusEffect        EventType = "bonus_effect"
	EventTypeNeutralArmy        EventType = "neutral_army_created"
	EventTypeRevoltAppeased     EventType = "revolt_appeased"
	EventTypePlagueDeath        EventType = "plague_noble_death"
	EventTypePlagueSurvived     EventType = "plague_noble_survived"
	EventTypeBadWeatherBlocked  EventType = "bad_weather_blocked"
	EventTypeFamineLoss         EventType = "famine_loss"
	EventTypeBadWeatherLoss     EventType = "bad_weather_loss"
	EventTypeProduction         EventType = "production"
	EventTypeMillProduction     EventType = "mill_production"
	EventTypeTitheIncome        EventType = "tithe_income"
	EventTypeIncome             EventType = "income"
	EventTypeConsumption        EventType = "consumption"
	EventTypeCardCanceled       EventType = "card_canceled"
	EventTypeRumor              EventType = "rumor"
	EventTypeFiefFounded        EventType = "fief_founded"
	EventTypeFiefAssigned       EventType = "fief_assigned"
	EventTypeFiefAnnexed        EventType = "fief_annexed"
	EventTypeFiefSplit          EventType = "fief_split"
	EventTypeFiefRankChanged    EventType = "fief_rank_changed"
	EventTypeRoyalAccord        EventType = "royal_accord"
	EventTypeFiefGranted        EventType = "fief_granted"
	EventTypeFiefConquered      EventType = "fief_conquered"
	EventTypeFiefVacated        EventType = "fief_vacated"
	EventTypeFiefDissolved      EventType = "fief_dissolved"
	EventTypeFiefMemberOccupied EventType = "fief_member_occupied"
	// EventTypeFiefTitleSettled reports a usurped fief whose exile died while
	// the usurper lives: Reason "usurper_legitimised" (the usurper is now the
	// official titulaire) or "exile_replaced" (NobleID, a claim heir, is the new
	// exile).
	EventTypeFiefTitleSettled EventType = "fief_title_settled"
	// EventTypeTitleRenounced reports a free winter order giving up a claim
	// (Reason "claim") or an exiled or usurped title (Reason "exiled" or
	// "usurped").
	EventTypeTitleRenounced    EventType = "title_renounced"
	EventTypeFiefAutoAssigned  EventType = "fief_auto_assigned"
	EventTypeProsperityFounded EventType = "prosperity_founded"
	EventTypeMarriage          EventType = "marriage"
	EventTypeMarriageRefused   EventType = "marriage_refused"
	EventTypeMarriageDissolved EventType = "marriage_dissolved"
	EventTypeNobleDraw         EventType = "noble_draw"
	EventTypeDignity           EventType = "dignity"
	EventTypeTrial             EventType = "trial"
	EventTypeTunnel            EventType = "tunnel"
	EventTypeAmbush            EventType = "ambush"
	// EventTypeSlaughter is the troops one adversary of an attack loses to the
	// slaughter cards played on it (specs/boucherie.md): ArmyID and
	// PreviousOwnerID are the adversary and its owner, Troops the loss,
	// SizeBefore and SizeAfter its size, Cards the number of cards; a card that
	// hit nobody carries the reason SlaughterVoidReason.
	EventTypeSlaughter EventType = "slaughter"
	// EventTypeReinforcement reports the troops a Reinforcement card added to
	// ArmyID on TerritoryID (SizeBefore, SizeAfter).
	EventTypeReinforcement EventType = "reinforcement"
	EventTypeAssassination EventType = "assassination"
	EventTypeJustice       EventType = "justice"
	// EventTypeAssassinationRevealed is private to its owner, the inquirer: an
	// inquiry taught them who commissioned an assassination (NobleCode: the
	// victim, CommissionerCode: the commissioner).
	EventTypeAssassinationRevealed EventType = "assassination_revealed"
	EventTypeNobleDiscard          EventType = "noble_discard"
	EventTypeClaim                 EventType = "claim"
	EventTypeEonUnmasked           EventType = "eon_unmasked"
	// EventTypeEonIdentity is private to the owner of a D'Éon, at
	// the recruitment: NobleCode and NobleName are the public male noble,
	// SecretCode and SecretName the lady behind it.
	EventTypeEonIdentity EventType = "eon_identity"
	// EventTypeInquiry is the paid Q order (ResourceSpent), emitted whether or
	// not the target hid a dignity.
	EventTypeInquiry EventType = "inquiry"
	// EventTypeTrialFiled is the private acknowledgement of an accepted J order
	// (NobleID is the target); the verdict, if a second cardinal backs it, is a
	// public EventTypeTrial at the end of the winter.
	EventTypeTrialFiled EventType = "trial_filed"
	// EventTypeDignityRevealed is the public reveal of a hidden dignity by an
	// inquiry (Dignity names it); a D'Éon emits EventTypeEonUnmasked.
	EventTypeDignityRevealed EventType = "dignity_revealed"
	// EventTypeElectionOpened, EventTypeElectionResult and
	// EventTypeInvestiture carry only public totals, never a ballot.
	EventTypeElectionOpened EventType = "election_opened"
	EventTypeElectionResult EventType = "election_result"
	EventTypeInvestiture    EventType = "investiture"
	// EventTypeCandidacyDeclared is a candidacy declared during the candidacy
	// turn: public, with the candidate (NobleID, NobleCode, NobleName, OwnerID)
	// and the election (Election, without candidates).
	EventTypeCandidacyDeclared EventType = "candidacy_declared"
	// EventTypeRitual is private to the owner of the Witch, Enchantress or
	// Astrologue: the declaration of a ritual, then its outcome (Reason
	// "succeeded" or "failed"); a conflict between a Witch and an Enchantress
	// adds Reason "benevolent_forces" (to the Witch) and "malevolent_forces"
	// (to the Enchantress).
	EventTypeRitual EventType = "ritual"
	// EventTypeExcommunication and EventTypeExcommunicationLifted are public
	// papal sanctions (winter stage 1).
	EventTypeExcommunication       EventType = "excommunication"
	EventTypeExcommunicationLifted EventType = "excommunication_lifted"
	// EventTypeCardinalPurchase is the paid N C order; the title itself is
	// conferred at the investiture.
	EventTypeCardinalPurchase EventType = "cardinal_purchase"
	// EventTypeArmyRevolt is the outcome of the revolt cards played on one
	// starving army: Troops is their summed roll, SizeBefore the army's size.
	EventTypeArmyRevolt EventType = "army_revolt"
	// EventTypeRevoltNobleDeath is a free noble killed with the army that turned
	// neutral in a revolt (NobleCode, NobleName, OwnerID, TerritoryID).
	EventTypeRevoltNobleDeath EventType = "revolt_noble_death"
	// EventTypeSacrifice is the troops an army loses to the stake of its attack
	// (specs/sacrifice.md): Troops is the loss, SizeBefore and SizeAfter the
	// army, Reason "capped" when the stake was cut to the army size.
	EventTypeSacrifice EventType = "sacrifice"
	// The card gifts and the hand overflow purge are private (specs/ordres-
	// speciaux.md § Dons de cartes): OwnerID is the house the event tells.
	// EventTypeCardGiven: the giver gave the card (OtherPlayerID is the
	// receiver). EventTypeCardReceived: the receiver got it (OtherPlayerID is
	// the giver). EventTypeCardGiftRejected: the giver's gift did not happen
	// (Reason). EventTypeHandOverflowDiscard: a card above the hand limit was
	// discarded at random. The card is CardKind for a bonus card, else
	// CardCode, CardType and CardName of a card of the noble deck.
	EventTypeCardGiven           EventType = "card_given"
	EventTypeCardReceived        EventType = "card_received"
	EventTypeCardGiftRejected    EventType = "card_gift_rejected"
	EventTypeHandOverflowDiscard EventType = "hand_overflow_discard"
)

// Outcome is the execution result of one current order.
type Outcome string

const (
	OutcomeSuccess Outcome = "success"
	OutcomeFailure Outcome = "failure"
	OutcomeInvalid Outcome = "invalid"
	// OutcomeDissolved is a marriage dissolved by the pope (MarriageReport).
	OutcomeDissolved Outcome = "dissolved"
)

// Progression records how the order outcome changed its chain.
type Progression string

const (
	ProgressionAdvanced Progression = "advanced"
	ProgressionRetried  Progression = "retried"
	ProgressionBroken   Progression = "broken"
	ProgressionConsumed Progression = "consumed"
)

// CombatContender is one independent attacking or defending force in a combat
// event. An empty ArmyID denotes castle-only defense.
type CombatContender struct {
	ArmyID  models.ArmyID   `json:"army,omitempty"`
	OwnerID models.PlayerID `json:"owner,omitempty"`
	Force   int             `json:"force"`
	// Supported is the part of Force that comes from the supports the side
	// received; the rest is the army's own strength, fortification and noble.
	Supported  int `json:"supported,omitempty"`
	NobleBonus int `json:"nobleBonus,omitempty"`
	// Stake is the part of Force wagered by the attacker (specs/sacrifice.md).
	Stake    int  `json:"stake,omitempty"`
	Defender bool `json:"defender"`
	// Tunnel marks an attack carried by a tunnel card: it ignored the
	// fortifications of its target.
	Tunnel bool `json:"tunnel,omitempty"`
	// TunnelForce is, on the defender, the force a tunneled attack faced:
	// Force without the fortification bonus. Set (possibly to 0) only when a
	// tunneled attack contested a fortified territory.
	TunnelForce *int `json:"tunnelForce,omitempty"`
}

// Event is a value-only report of one resolution decision. Fields irrelevant
// to Type are left at their zero value. IDs and forces are copied so events do
// not retain mutable engine state.
type Event struct {
	Type  EventType `json:"type"`
	Phase int       `json:"phase"`

	ArmyID      models.ArmyID        `json:"army,omitempty"`
	OtherArmyID models.ArmyID        `json:"otherArmy,omitempty"`
	ArmyIDs     []models.ArmyID      `json:"armies,omitempty"`
	ChainID     models.ChainID       `json:"chain,omitempty"`
	OrderID     models.OrderID       `json:"order,omitempty"`
	OrderType   models.OrderType     `json:"orderType,omitempty"`
	CardID      models.SpecialCardID `json:"cardId,omitempty"`
	CardKind    models.CardKind      `json:"cardKind,omitempty"`
	RegionSeed  models.TerritoryID   `json:"regionSeed,omitempty"`
	Year        int                  `json:"year,omitempty"`
	Season      models.Season        `json:"season,omitempty"`
	RumorKey    string               `json:"rumorKey,omitempty"`
	RumorLevel  int                  `json:"rumorLevel,omitempty"`
	Outcome     Outcome              `json:"outcome,omitempty"`
	Automatic   bool                 `json:"automatic,omitempty"`
	Reason      string               `json:"reason,omitempty"`
	// Ritual marks a calamity scheduled by a Witch's ritual.
	Ritual      bool        `json:"ritual,omitempty"`
	Progression Progression `json:"progression,omitempty"`

	// ExiledNobleID names the noble a usurpation exiled (fief_conquered,
	// reason "usurpation"), or the fallen usurper of a restoration.
	ExiledNobleID   models.NobleID `json:"exiledNoble,omitempty"`
	ExiledNobleName string         `json:"exiledNobleName,omitempty"`

	TerritoryID   models.TerritoryID `json:"territory,omitempty"`
	SourceID      models.TerritoryID `json:"source,omitempty"`
	TargetID      models.TerritoryID `json:"target,omitempty"`
	DestinationID models.TerritoryID `json:"destination,omitempty"`
	// InterceptedAt is the cell where an intercepted transfer laid its stock.
	InterceptedAt models.TerritoryID `json:"interceptedAt,omitempty"`
	// InterceptorArmyID and InterceptorOwnerID are the army standing on
	// InterceptedAt and its owner; RecipientPlayerID is the player the
	// transfer was addressed to (empty for a neutral army or an uncontrolled
	// node).
	InterceptorArmyID  models.ArmyID      `json:"interceptorArmy,omitempty"`
	InterceptorOwnerID models.PlayerID    `json:"interceptorOwner,omitempty"`
	RecipientPlayerID  models.PlayerID    `json:"recipientPlayer,omitempty"`
	AttackerOriginID   models.TerritoryID `json:"attackerOrigin,omitempty"`
	BaseDefense        int                `json:"baseDefense,omitempty"`
	Defense            int                `json:"defense,omitempty"`
	CastleBonus        int                `json:"castleBonus,omitempty"`
	Contenders         []CombatContender  `json:"contenders,omitempty"`
	SupporterIDs       []models.ArmyID    `json:"supporters,omitempty"`
	WinnerArmyID       models.ArmyID      `json:"winnerArmy,omitempty"`
	DislodgedArmyID    models.ArmyID      `json:"dislodgedArmy,omitempty"`
	CutSupporterIDs    []models.ArmyID    `json:"cutSupporters,omitempty"`
	DestinationKind    string             `json:"destinationKind,omitempty"`
	HostArmyID         models.ArmyID      `json:"hostArmy,omitempty"`
	TroopsMerged       int                `json:"troopsMerged,omitempty"`
	SizeBefore         int                `json:"sizeBefore,omitempty"`
	SizeAfter          int                `json:"sizeAfter,omitempty"`
	// Cards is the number of slaughter cards a slaughter event settles.
	Cards int `json:"cards,omitempty"`
	// CardCode, CardType and CardName describe the card of the noble deck of a
	// gift or overflow event; OtherPlayerID is the other house of a gift.
	CardCode      string               `json:"cardCode,omitempty"`
	CardType      models.NobleCardKind `json:"cardType,omitempty"`
	CardName      string               `json:"cardName,omitempty"`
	OtherPlayerID models.PlayerID      `json:"otherPlayer,omitempty"`

	InfrastructureID   models.InfraID   `json:"infrastructure,omitempty"`
	InfrastructureType models.InfraType `json:"infrastructureType,omitempty"`
	Level              int              `json:"level,omitempty"`
	// PillageEffect is what a pillage did to the infrastructure it reached.
	PillageEffect     PillageEffect              `json:"pillageEffect,omitempty"`
	ResourceCredit    int                        `json:"resourceCredit,omitempty"`
	ResourceAmount    int                        `json:"resourceAmount,omitempty"`
	Partial           bool                       `json:"partial,omitempty"`
	CreditTerritoryID models.TerritoryID         `json:"creditTerritory,omitempty"`
	Production        int                        `json:"production,omitempty"`
	Demand            int                        `json:"demand,omitempty"`
	Rations           map[models.TerritoryID]int `json:"rations,omitempty"`
	StockConsumed     int                        `json:"stockConsumed,omitempty"`
	StockBefore       int                        `json:"stockBefore,omitempty"`
	StockAfter        int                        `json:"stockAfter,omitempty"`
	ResourceSpent     int                        `json:"resourceSpent,omitempty"`
	// Debits is where ResourceSpent came from, in payment order.
	Debits         []StockDebit `json:"debits,omitempty"`
	Cost           int          `json:"cost,omitempty"`
	Troops         int          `json:"troops,omitempty"`
	TroopsLost     int          `json:"troopsLost,omitempty"`
	RationsLost    int          `json:"rationsLost,omitempty"`
	SavedByPillage bool         `json:"savedByPillage,omitempty"`
	Warned         bool         `json:"warned,omitempty"`
	// SuppliedStrength is the size the rations an army reaches can feed.
	SuppliedStrength int `json:"suppliedStrength,omitempty"`
	// Destroyed marks an army that reached no ration and disappeared.
	Destroyed bool `json:"destroyed,omitempty"`

	TerrainRations       int                        `json:"terrainRations,omitempty"`
	BonusRations         int                        `json:"bonusRations,omitempty"`
	SuppressedRations    int                        `json:"suppressedRations,omitempty"`
	BaseProduction       int                        `json:"baseProduction,omitempty"`
	MillProduction       int                        `json:"millProduction,omitempty"`
	TithedProduction     int                        `json:"tithed,omitempty"` // mill production diverted to tithing players
	BonusProduction      int                        `json:"bonusProduction,omitempty"`
	SuppressedProduction int                        `json:"suppressedProduction,omitempty"`
	ReceivedLocal        int                        `json:"receivedLocal,omitempty"`
	ReceivedTransfer     int                        `json:"receivedTransfer,omitempty"`
	SentRations          map[models.TerritoryID]int `json:"sentRations,omitempty"`
	TerritoryCount       int                        `json:"territoryCount,omitempty"`
	VillageCount         int                        `json:"villageCount,omitempty"`
	// IncomeKind tells a rent line from an occupation income line.
	IncomeKind IncomeKind `json:"incomeKind,omitempty"`
	// LostRents are the territories of a fief whose rent was lost to an
	// occupation, with what each would have paid.
	LostRents []IncomeLoss `json:"lostRents,omitempty"`
	// IncomeVillages details the villages of an income line: what each one brings.
	IncomeVillages []IncomeVillage `json:"incomeVillages,omitempty"`
	// TerritoryAmount is what the territories of an income line bring, villages apart.
	TerritoryAmount int  `json:"territoryAmount,omitempty"`
	Lost            bool `json:"lost,omitempty"`

	NobleID         models.NobleID      `json:"noble,omitempty"`
	NobleCode       models.NobleCode    `json:"nobleCode,omitempty"`
	NobleName       string              `json:"nobleName,omitempty"`
	PreviousStatus  models.NobleStatus  `json:"previousStatus,omitempty"`
	Status          models.NobleStatus  `json:"status,omitempty"`
	CaptorPlayerID  models.PlayerID     `json:"captorPlayer,omitempty"`
	PreviousOwnerID models.PlayerID     `json:"previousOwner,omitempty"`
	OwnerID         models.PlayerID     `json:"owner,omitempty"`
	IndexBefore     int                 `json:"indexBefore,omitempty"`
	IndexAfter      int                 `json:"indexAfter,omitempty"`
	WinterOrder     *models.WinterOrder `json:"winterOrder,omitempty"`
	// DeckType tells which deck order a rejection is about (a card played, an appeasement).
	DeckType models.DeckOrderType `json:"deckType,omitempty"`

	// CommissionerCode and CommissionerName identify the noble who commissioned
	// an assassination (PreviousOwnerID is then the victim's owner).
	CommissionerCode models.NobleCode `json:"commissionerCode,omitempty"`
	CommissionerName string           `json:"commissionerName,omitempty"`

	// SecretCode and SecretName are the lady an EventTypeEonIdentity event
	// reveals behind the male noble.
	SecretCode models.NobleCode `json:"secretCode,omitempty"`
	SecretName string           `json:"secretName,omitempty"`

	// Dignity is the dignity a EventTypeDignity event confers.
	Dignity models.Dignity `json:"dignity,omitempty"`

	SpouseNobleID   models.NobleID   `json:"spouseNoble,omitempty"`
	SpouseNobleCode models.NobleCode `json:"spouseNobleCode,omitempty"`
	SpouseNobleName string           `json:"spouseNobleName,omitempty"`
	SpouseOwnerID   models.PlayerID  `json:"spouseOwner,omitempty"`

	// Election is the public description of an election, its result or the
	// title an investiture confers.
	Election *ElectionResult `json:"election,omitempty"`

	FiefID models.FiefID `json:"fiefId,omitempty"`
	// FiefCapitalID is the capital of the fief a mill production event sits in.
	FiefCapitalID   models.TerritoryID   `json:"fiefCapital,omitempty"`
	FiefTitle       models.FiefTitle     `json:"fiefTitle,omitempty"`
	FiefTerritories []models.TerritoryID `json:"fiefTerritories,omitempty"`
}

// IncomeLoss is the rent one occupied fief territory did not pay.
type IncomeLoss struct {
	Territory models.TerritoryID `json:"territory"`
	Amount    int                `json:"amount"`
}

// StockDebit is the part of a payment taken from the stock of one territory.
type StockDebit struct {
	Territory models.TerritoryID `json:"territory"`
	Amount    int                `json:"amount"`
	// Grid names the grid that held the stock when it was paid, by its best-
	// ranked node (see gridRoot); empty outside every grid. It is not part of
	// the report.
	Grid models.TerritoryID `json:"-"`
}
