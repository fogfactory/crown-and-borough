package models

import "slices"

// ID types. UUIDs are not needed yet: short, readable identifiers such as
// "ROS", "A1", "N1" identify the entities (architecture §4). Distinct named
// string types keep the domain explicit and prevent cross-type mixups.
type PlayerID string

// SpectatorViewer is used only by server-side projections. It is never a
// player in GameState and must not be persisted as an owner or privacy key.
const SpectatorViewer PlayerID = "*spectator"
const NeutralPlayerID PlayerID = "NEUTRAL"

type TerritoryID string
type ArmyID string
type NobleID string
type InfraID string

// Player is a human participant. CapitalCastleID identifies the castle it
// designates as its stronghold, or is nil when it has no designated capital.
// Arms are the player's generated coat of arms (graphic charter); games
// created before arms existed have none.
type Player struct {
	ID              PlayerID `json:"id"`
	Name            string   `json:"name"`
	Color           string   `json:"color"`
	Arms            *Arms    `json:"arms,omitempty"`
	CapitalCastleID *InfraID `json:"capitalCastle,omitempty"`
}

// Tincture is the heraldic color of a player's field.
type Tincture string

const (
	TinctureGules   Tincture = "gules"
	TinctureAzure   Tincture = "azure"
	TinctureVert    Tincture = "vert"
	TincturePurpure Tincture = "purpure"
	TinctureSable   Tincture = "sable"
	TinctureTenne   Tincture = "tenne"
	TinctureCeleste Tincture = "celeste"
	TinctureMurrey  Tincture = "murrey"
	TincturePers    Tincture = "pers"
	TinctureRose    Tincture = "rose"
	// TinctureSanguine is the dark blood red.
	TinctureSanguine  Tincture = "sanguine"
	TinctureTurquoise Tincture = "turquoise"
)

// tinctures is the tincture catalog, in catalog order: the first eight are
// the hotseat seat tinctures, in seat order.
var tinctures = [...]Tincture{
	TinctureGules, TinctureAzure, TinctureVert, TincturePurpure, TinctureSable,
	TinctureTenne, TinctureCeleste, TinctureMurrey, TincturePers, TinctureRose,
	TinctureSanguine, TinctureTurquoise,
}

// Tinctures lists the tincture catalog in catalog order.
func Tinctures() []Tincture { return slices.Clone(tinctures[:]) }

// IsValid reports whether the tincture is one of the catalog.
func (t Tincture) IsValid() bool { return slices.Contains(tinctures[:], t) }

// Metal is the heraldic metal of a player's charge.
type Metal string

const (
	MetalOr     Metal = "or"
	MetalArgent Metal = "argent"
)

// Charge is the geometric piece laid over a player's field. The empty charge
// means a field without piece; ChargeNone is its id in a lobby preference
// list and is never stored in Arms.
type Charge string

const (
	ChargeBend    Charge = "bend"
	ChargeFess    Charge = "fess"
	ChargeChevron Charge = "chevron"
	ChargeCross   Charge = "cross"
	ChargeSaltire Charge = "saltire"
	ChargePale    Charge = "pale"
	ChargeChief   Charge = "chief"
	ChargeBordure Charge = "bordure"
	ChargeCanton  Charge = "canton"
	ChargePile    Charge = "pile"
	ChargeLozenge Charge = "lozenge"
	ChargePall    Charge = "pall"

	// ChargeNone is the preference "no charge".
	ChargeNone Charge = "none"
)

var charges = [...]Charge{
	ChargeBend, ChargeFess, ChargeChevron, ChargeCross, ChargeSaltire,
	ChargePale, ChargeChief, ChargeBordure, ChargeCanton, ChargePile,
	ChargeLozenge, ChargePall,
}

// Charges lists the charge catalog in catalog order, without ChargeNone: the
// first eight are the hotseat seat charges, in seat order.
func Charges() []Charge { return slices.Clone(charges[:]) }

// IsValid reports whether the charge is one of the catalog (ChargeNone and the
// empty charge are not).
func (c Charge) IsValid() bool { return slices.Contains(charges[:], c) }

// IsPreference reports whether the charge may appear in a lobby preference
// list: a catalog charge or ChargeNone.
func (c Charge) IsPreference() bool { return c == ChargeNone || c.IsValid() }

// Meuble is the figure drawn on a player's shield (never on tunics or flags).
// The empty meuble means a shield without figure; MeubleNone is its id in a
// lobby preference list and is never stored in Arms.
type Meuble string

const (
	MeubleEagle       Meuble = "eagle"
	MeubleHawk        Meuble = "hawk"
	MeubleSteelwing   Meuble = "steelwing"
	MeubleDove        Meuble = "dove"
	MeubleErmine      Meuble = "ermine"
	MeubleBat         Meuble = "bat"
	MeubleFleurDeLis  Meuble = "fleur_de_lis"
	MeubleBowenKnot   Meuble = "bowen_knot"
	MeubleTriquetra   Meuble = "triquetra"
	MeubleGothicCross Meuble = "gothic_cross"
	MeubleScales      Meuble = "scales"
	MeubleHorseshoe   Meuble = "horseshoe"
	MeubleCornucopia  Meuble = "cornucopia"
	MeubleBarbedSun   Meuble = "barbed_sun"
	MeubleLion        Meuble = "lion"
	MeubleDragon      Meuble = "dragon"
	MeubleStag        Meuble = "stag"
	MeubleWolf        Meuble = "wolf"
	MeubleBear        Meuble = "bear"
	MeubleBoar        Meuble = "boar"
	MeubleUnicorn     Meuble = "unicorn"
	MeubleTower       Meuble = "tower"

	// MeubleNone is the preference "no meuble".
	MeubleNone Meuble = "none"
)

var meubles = [...]Meuble{
	MeubleEagle, MeubleHawk, MeubleSteelwing, MeubleDove, MeubleErmine,
	MeubleBat, MeubleFleurDeLis, MeubleBowenKnot, MeubleTriquetra,
	MeubleGothicCross, MeubleScales, MeubleHorseshoe, MeubleCornucopia,
	MeubleBarbedSun, MeubleLion, MeubleDragon, MeubleStag, MeubleWolf,
	MeubleBear, MeubleBoar, MeubleUnicorn, MeubleTower,
}

// Meubles lists the meuble catalog in catalog order, without MeubleNone.
func Meubles() []Meuble { return slices.Clone(meubles[:]) }

// IsValid reports whether the meuble is one of the catalog (MeubleNone and the
// empty meuble are not).
func (m Meuble) IsValid() bool { return slices.Contains(meubles[:], m) }

// IsPreference reports whether the meuble may appear in a lobby preference
// list: a catalog meuble or MeubleNone.
func (m Meuble) IsPreference() bool { return m == MeubleNone || m.IsValid() }

// ChargeColor is the color a charge or a meuble is drawn in when it is not the arms' Metal:
// "or", "argent" or a tincture id.
type ChargeColor string

// IsValid reports whether the color is a metal or a catalog tincture.
func (c ChargeColor) IsValid() bool {
	return c == ChargeColor(MetalOr) || c == ChargeColor(MetalArgent) || Tincture(c).IsValid()
}

// Arms is a simple coat of arms: a field of a tincture, a charge and
// optionally a meuble, so a player stays recognizable in grayscale and to
// color-blind eyes. An empty Charge is a field without piece; an empty Meuble a
// shield without figure. Metal is always set: it is the color of the charge
// (unless ChargeColor says otherwise) and the default color of the meuble.
// ChargeColor is present only when the charge is drawn in another color than
// Metal; MeubleColor only for a house with a meuble drawn in another color
// than Metal.
type Arms struct {
	Field       Tincture    `json:"field"`
	Metal       Metal       `json:"metal"`
	Charge      Charge      `json:"charge,omitempty"`
	ChargeColor ChargeColor `json:"chargeColor,omitempty"`
	Meuble      Meuble      `json:"meuble,omitempty"`
	MeubleColor ChargeColor `json:"meubleColor,omitempty"`
}

// Territory is the static geography of the map: the graph of borders between
// territories, each tagged with what it allows (GDD §3). Geometry (points) is
// a P1.2 mapgen concern and does not belong to the model.
type Territory struct {
	ID      TerritoryID `json:"id"`
	Name    string      `json:"name"`
	Terrain Terrain     `json:"terrain"`
	Borders []Border    `json:"borders"`
}

// BorderKind says what a border between two territories allows.
type BorderKind string

const (
	// BorderNone is a plain border: attack, support and manoeuvre.
	BorderNone BorderKind = "none"
	// BorderMarsh allows support and manoeuvre, not attack.
	BorderMarsh BorderKind = "marsh"
	// BorderLake allows manoeuvre only.
	BorderLake BorderKind = "lake"
	// BorderMountains allows nothing.
	BorderMountains BorderKind = "mountains"
)

// IsValid reports whether the kind is one of the known border kinds.
func (k BorderKind) IsValid() bool {
	switch k {
	case BorderNone, BorderMarsh, BorderLake, BorderMountains:
		return true
	}
	return false
}

// Border is the border between a territory and the territory ID.
type Border struct {
	ID   TerritoryID `json:"id"`
	Kind BorderKind  `json:"kind"`
}

// BorderKindBetween gives the kind a restrictive border (one that is not
// plain) between two terrains is most likely to have: a marsh if either side is
// a swamp, mountains if either is a mountain, otherwise a lake.
func BorderKindBetween(first, second Terrain) BorderKind {
	if first == TerrainSwamp || second == TerrainSwamp {
		return BorderMarsh
	}
	if first == TerrainMountain || second == TerrainMountain {
		return BorderMountains
	}
	return BorderLake
}

// BorderReach is what a border lets through, from the most to the least
// demanding: an attack, a support, a manoeuvre.
type BorderReach string

const (
	// ReachAttack is the reach of the attack order: plain borders only.
	ReachAttack BorderReach = "attack"
	// ReachSupport is the reach of supports, and of every rule other than the
	// manoeuvre order (retreat, supply, control, recruitment, fiefs, distances).
	ReachSupport BorderReach = "support"
	// ReachManeuver is the reach of the manoeuvre order alone: the only one
	// that crosses a lake.
	ReachManeuver BorderReach = "maneuver"
)

// Allows reports whether a border of this kind lets the reach through. It is
// the single table of what each reach crosses, mirrored by the front
// (web/src/lib/borders.ts, checked by a test): mountains cross nothing. It is a
// switch, not a lookup, because the map generator calls it for every arc of
// the graph on each tentative change.
func (k BorderKind) Allows(reach BorderReach) bool {
	switch reach {
	case ReachAttack:
		return k == BorderNone
	case ReachSupport:
		return k == BorderNone || k == BorderMarsh
	case ReachManeuver:
		return k == BorderNone || k == BorderMarsh || k == BorderLake
	}
	return false
}

// CrossableKinds lists the border kinds a reach crosses.
func CrossableKinds(reach BorderReach) []BorderKind {
	var kinds []BorderKind
	for _, kind := range []BorderKind{BorderNone, BorderMarsh, BorderLake, BorderMountains} {
		if kind.Allows(reach) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

// Crosses reports whether the reach goes from t to the territory id.
func (t Territory) Crosses(reach BorderReach, id TerritoryID) bool {
	for _, border := range t.Borders {
		if border.ID == id {
			return border.Kind.Allows(reach)
		}
	}
	return false
}

// Neighbors lists the territories the reach goes to from t, in border order.
func (t Territory) Neighbors(reach BorderReach) []TerritoryID {
	neighbors := make([]TerritoryID, 0, len(t.Borders))
	for _, border := range t.Borders {
		if border.Kind.Allows(reach) {
			neighbors = append(neighbors, border.ID)
		}
	}
	return neighbors
}

// Army is the single force entity stationed on a territory. Size is the number
// of abstract troops in the army. ChainID is nil when the army is Sans Ordre.
// When equal-size armies must be ordered, the territory ID is the lexicographic
// tie-break (GDD §4, §8). Starving is set by the previous turn's famine
// resolution when this army's demand went unmet without an auto-pillage
// rescue (engine.resolveFamine, #208): it defends at most at
// StarvingStrength (its supplied size minus one), grants no noble bonus, and
// cannot attack, support or send a transfer for the turn it carries, then is
// recomputed (including cleared) at that same turn's own ravitaillement. A
// maneuvering army copies it to every resulting group (plain struct-copy
// semantics, like every other field but ChainID and Size);
// a fusion keeps only the surviving host's own value and discards the
// absorbed army's, again with no special-casing needed.
type Army struct {
	ID          ArmyID      `json:"id"`
	OwnerID     PlayerID    `json:"owner"`
	TerritoryID TerritoryID `json:"territory"`
	Size        int         `json:"size"`
	ChainID     *ChainID    `json:"chain"`
	Starving    bool        `json:"starving,omitempty"`
	// StarvingStrength caps the army's force while Starving: zero when the
	// army is starving without any supplied troop to fight with.
	StarvingStrength int `json:"starvingStrength,omitempty"`
}

// Noble is an immortal, non-combatant entity that emits at most one order
// chain per turn (GDD §6). Its Code is the first-name trigram used to address
// it in orders and reports (GDD §6); codes are unique within a game. The army
// it rides is derived from LocationID because only one army may occupy a
// territory; a noble can deliberately remain alone after that army is lost.
type Noble struct {
	ID               NobleID     `json:"id"`
	Code             string      `json:"code"` // first-name trigram (GDD §6), unique within a game
	Name             string      `json:"name"`
	Sex              Sex         `json:"sex"` // fixed at recruitment (specs/succession.md § Sexe des nobles)
	OwnerID          PlayerID    `json:"owner"`
	LocationID       TerritoryID `json:"location"`
	Status           NobleStatus `json:"status"`
	LastEmissionTurn int         `json:"lastEmissionTurn"`
	// PlacedTurn is the absolute turn the noble was recruited (0 for a
	// starting noble): a claim needs it to fall within one of the noble's
	// parents' marriage (specs/succession.md § Prétentions).
	PlacedTurn int `json:"placedTurn,omitempty"`
	// Dignities are the permanent distinctions the noble carries, conferred
	// by a dignity card (specs/succession.md § Bâtard).
	Dignities []Dignity `json:"dignities,omitempty"`
	// SecretCode, SecretName and SecretSex are the private identity a noble
	// replaced by a chevalier d'Éon keeps: only its owner knows it. Code, Name
	// and Sex are the public male identity. SecretCode stays reserved.
	SecretCode string `json:"secretCode,omitempty"`
	SecretName string `json:"secretName,omitempty"`
	SecretSex  Sex    `json:"secretSex,omitempty"`
	// EonUnmasked is set once a chevalier d'Éon's secret identity has been
	// revealed to every player (specs/dames.md § Chevalier d'Éon): capture in
	// combat, imprisonment (dungeon), or a Claim played against her. Once
	// true, her dignity and secret identity stop being hidden to viewers
	// other than her owner.
	EonUnmasked bool `json:"eonUnmasked,omitempty"`
	// DignityRevealed is set once an inquiry has revealed the noble's hidden
	// dignity to every player (specs/religieux.md § Enquête).
	DignityRevealed bool `json:"dignityRevealed,omitempty"`
	// AbbeyRegion is the seed of the region (bishopric) an abbess is attached
	// to, fixed when the dignity is played.
	AbbeyRegion TerritoryID `json:"abbeyRegion,omitempty"`
}

// RemovedNoble is the lineage record of a noble who has permanently left
// play (specs/succession.md § Lignée): it keeps the identity that noble had
// while alive, plus the cause and turn of death, instead of discarding that
// history once the noble leaves GameState.Nobles. Its position in the
// recruitment order stays recoverable from its ID, a global, strictly
// increasing sequence shared with GameState.Nobles. Both its ID and its Code
// stay reserved forever so a later recruit never collides with them (see
// engine.nextNobleID; a noble card is consumed when played, so its code is never drawn again).
type RemovedNoble struct {
	ID      NobleID    `json:"id"`
	Code    string     `json:"code"`
	Name    string     `json:"name"`
	Sex     Sex        `json:"sex"`
	OwnerID PlayerID   `json:"owner"`
	Cause   DeathCause `json:"cause"`
	Turn    int        `json:"turn"`
	// InquiryCost is the R an inquiry on this dead noble costs: the cost of the
	// title it bore at death (engine.InquiryCost), 0 when unrecorded.
	InquiryCost int `json:"inquiryCost,omitempty"`
	// Commissioner is the noble who commissioned an assassination, and Author
	// the player who played the card (specs/ordres-speciaux.md § Assassinat).
	// Both are server-side knowledge: the client sees the link only through
	// GameState.KnowsAssassination (api projection), and the Justice card reads
	// it.
	Commissioner NobleID  `json:"commissioner,omitempty"`
	Author       PlayerID `json:"author,omitempty"`
}

// InquiryRecord remembers that Player conducted an inquiry on Noble, living or
// dead (specs/religieux.md § Enquête). The ledger is server-side only; it
// grants the knowledge of an assassination whenever the inquiry targeted the
// victim or the commissioner, before or after the killing.
type InquiryRecord struct {
	Player PlayerID `json:"player"`
	Noble  NobleID  `json:"noble"`
}

// Infrastructure is a buildable structure. Level is >= 1, except for a
// village, whose level runs from 0 (a ruin that produces nothing) upwards: a
// mill yields +1 R per level, a village yields village_production per level and a
// castle honours its defensive bonus regardless of its level (GDD §7, §8). An infrastructure belongs to its tile, not to a player: there
// is no owner, whoever controls the territory benefits from it. A neutral
// village is simply a village infrastructure on an uncontrolled territory.
// Fortified only ever applies to a village (GDD §8, #193): it keeps its
// InfraType (not a distinct infrastructure) and every village behavior
// (stock, production, income), and additionally gains a castle's defensive
// bonus, with the same auto-capture exception. It is always false for every
// other InfraType.
type Infrastructure struct {
	ID          InfraID     `json:"id"`
	Type        InfraType   `json:"type"`
	Level       int         `json:"level"` // >= 1 (>= 0 for a village); production is per level (GDD §7)
	TerritoryID TerritoryID `json:"territory"`
	Fortified   bool        `json:"fortified,omitempty"`
	// Ruined only ever applies to a castle: a pillaged castle stays on its
	// tile as a ruin that offers no defense and can no longer be pillaged. A
	// village is a ruin at level 0 without a wall and needs no flag.
	Ruined bool `json:"ruined,omitempty"`
}

// IsRuined reports whether the infrastructure is a ruin: a pillaged castle,
// or an unfortified village that fell to level 0. A ruin can no longer be
// pillaged.
func (i Infrastructure) IsRuined() bool {
	switch i.Type {
	case InfraTypeCastle:
		return i.Ruined
	case InfraTypeVillage:
		return i.Level == 0 && !i.Fortified
	}
	return false
}

// IsSettlement reports whether the infrastructure is a castle or a village,
// ruined or not.
func (i Infrastructure) IsSettlement() bool {
	return i.Type == InfraTypeCastle || i.Type == InfraTypeVillage
}

// IsLiveCastle reports whether the infrastructure is a castle that is not in
// ruins: only such a castle offers a defensive bonus or a refuge.
func (i Infrastructure) IsLiveCastle() bool {
	return i.Type == InfraTypeCastle && !i.Ruined
}

// IsPillageable reports whether a pillage can still degrade the
// infrastructure: a ruin has nothing left to take.
func (i Infrastructure) IsPillageable() bool {
	return !i.IsRuined()
}

// IsFiefCapital reports whether territoryID is the capital of one of the
// fiefs.
func (g *GameState) IsFiefCapital(territoryID TerritoryID) bool {
	if g == nil {
		return false
	}
	for _, fief := range g.Fiefs {
		if fief.CapitalTerritoryID == territoryID {
			return true
		}
	}
	return false
}

// IsActiveSettlement reports whether the infrastructure is a castle or a
// village that still serves as a supply source and holds a usable stock: a
// ruined castle or village is inert, except a castle that is the capital of a
// fief.
func (g *GameState) IsActiveSettlement(infrastructure Infrastructure) bool {
	switch infrastructure.Type {
	case InfraTypeCastle:
		return !infrastructure.Ruined || g.IsFiefCapital(infrastructure.TerritoryID)
	case InfraTypeVillage:
		return !infrastructure.IsRuined()
	}
	return false
}

// TerritoryState is the dynamic layer attached to a single territory: its
// stock of R, the army stationed on it and the infrastructure built on it.
// Territorial control is not stored: it is derived from the fiefs, the
// players' capitals and the stationed armies (see GameState.TerritoryController).
// A castle construction does not imply control. Army is nil when the territory
// is empty. Infrastructure follows the "Règle de la Structure Unique": at most
// one per territory (GDD §3), which the pillage order then destroys outright
// (GDD §6, §8) — no ordering or choice is ever needed, so the field is a
// pointer rather than a slice. Action-season transfers may leave a positive
// cache on an ordinary territory; winter decides whether that cache survives.
type TerritoryState struct {
	Resources       int      `json:"resources"`
	Army            *ArmyID  `json:"army"`            // nil = no army
	Infrastructures *InfraID `json:"infrastructures"` // nil = no infrastructure (GDD §3)
}

// RecordInquiry notes that the player conducted an inquiry on the noble; a
// repeated inquiry is not recorded twice.
func (g *GameState) RecordInquiry(player PlayerID, noble NobleID) {
	record := InquiryRecord{Player: player, Noble: noble}
	for _, existing := range g.Inquiries {
		if existing == record {
			return
		}
	}
	g.Inquiries = append(g.Inquiries, record)
}

// Inquired reports whether the player ever conducted an inquiry on the noble.
func (g *GameState) Inquired(player PlayerID, noble NobleID) bool {
	return slices.Contains(g.Inquiries, InquiryRecord{Player: player, Noble: noble})
}

// IsCommissioner reports whether the noble commissioned at least one
// assassination, whoever the victim (specs/ordres-speciaux.md § Justice).
func (g *GameState) IsCommissioner(id NobleID) bool {
	for _, removed := range g.RemovedNobles {
		if removed.Cause == DeathCauseAssassination && removed.Commissioner == id {
			return true
		}
	}
	return false
}

// KnowsAssassination reports whether the player knows who commissioned the
// death of the removed noble (specs/ordres-speciaux.md § Assassinat): the
// player who played the card and every player who conducted an inquiry on the
// victim or on the commissioner, whenever the inquiry took place. The owner of
// the victim learns the death, not the commissioner.
func (g *GameState) KnowsAssassination(player PlayerID, removed RemovedNoble) bool {
	if removed.Cause != DeathCauseAssassination || removed.Commissioner == "" {
		return false
	}
	return player == removed.Author ||
		g.Inquired(player, removed.ID) || g.Inquired(player, removed.Commissioner)
}
