// Package models defines the pure business model of the game engine: the
// static entities (players, territories, nobles, armies, infrastructures), the
// dynamic layer (territory state) and the invariants validated on the whole
// GameState. It is stdlib-only (no web dependency, no ORM): JSON tags drive
// serialization against the map.json and state.json contracts.
package models

import "fmt"

const (
	MinimumGameYears = 1
	MaximumGameYears = 50
	DefaultGameYears = 10
)

// NormalizeGameYears applies the game-creation default. Zero is reserved for
// omitted values and for loading legacy states that predate the duration rule.
func NormalizeGameYears(years int) (int, error) {
	if years == 0 {
		return DefaultGameYears, nil
	}
	if years < MinimumGameYears || years > MaximumGameYears {
		return 0, fmt.Errorf("game years must be between %d and %d, got %d", MinimumGameYears, MaximumGameYears, years)
	}
	return years, nil
}

// Terrain describes the dominant relief of a territory. Values align with the
// terrain column in communes.csv.
type Terrain string

const (
	TerrainPlain    Terrain = "plain"
	TerrainForest   Terrain = "forest"
	TerrainHill     Terrain = "hill"
	TerrainMountain Terrain = "mountain"
	TerrainSwamp    Terrain = "swamp"
)

// IsValid reports whether the terrain is a known value. Note that "any",
// used for commune terrain affinity, is NOT a game Terrain.
func (t Terrain) IsValid() bool {
	switch t {
	case TerrainPlain, TerrainForest, TerrainHill, TerrainMountain, TerrainSwamp:
		return true
	}
	return false
}

// Season is one of the four turns of the yearly loop: three action turns
// (spring, summer, autumn) and one management turn (winter, GDD §2).
type Season string

const (
	SeasonSpring Season = "spring"
	SeasonSummer Season = "summer"
	SeasonAutumn Season = "autumn"
	SeasonWinter Season = "winter"
)

// IsValid reports whether the season is a known value.
func (s Season) IsValid() bool {
	switch s {
	case SeasonSpring, SeasonSummer, SeasonAutumn, SeasonWinter:
		return true
	}
	return false
}

// SeasonForTurn maps an absolute turn tick to its season: turn 1 is spring of
// year 1, turn 4 is winter of year 1, turn 5 is spring of year 2. Purely an
// arithmetic date conversion, not engine logic.
func SeasonForTurn(turn int) Season {
	switch (turn - 1) % 4 {
	case 0:
		return SeasonSpring
	case 1:
		return SeasonSummer
	case 2:
		return SeasonAutumn
	default:
		return SeasonWinter
	}
}

// InfraType identifies an infrastructure. Each type has a distinct economic
// or logistical effect (GDD §7): the mill yields +1 R per level, the supply
// depot extends supply-line reach, the castle makes its tile productive and
// anchors supply (a castle built on a village replaces it) and the village
// yields rations and anchors supply: it is a rare neutral seed on the initial
// map, not buildable at MVP.
type InfraType string

const (
	InfraTypeMill        InfraType = "mill"
	InfraTypeSupplyDepot InfraType = "supply_depot"
	InfraTypeCastle      InfraType = "castle"
	InfraTypeVillage     InfraType = "village"
)

// IsValid reports whether the infra type is a known value.
func (i InfraType) IsValid() bool {
	switch i {
	case InfraTypeMill, InfraTypeSupplyDepot, InfraTypeCastle, InfraTypeVillage:
		return true
	}
	return false
}

// MinLevel is the lowest level an infrastructure of this type can have: a
// village at level 0 is a ruin, every other type starts at level 1.
func (i InfraType) MinLevel() int {
	if i == InfraTypeVillage {
		return 0
	}
	return 1
}

// StartingLevel is the level of a freshly built or founded infrastructure of
// this type: level 1 for every type, a generated or prosperity-founded village
// included.
func (i InfraType) StartingLevel() int {
	return 1
}

// NobleStatus describes whether a noble is free, held as a hostage, or locked
// in a dungeon. Free and hostage nobles can emit a new order chain; a dungeon
// noble cannot.
type NobleStatus string

const (
	NobleStatusFree    NobleStatus = "free"
	NobleStatusHostage NobleStatus = "hostage"
	NobleStatusDungeon NobleStatus = "dungeon"
)

// IsValid reports whether the noble status is known to the command model.
func (s NobleStatus) IsValid() bool {
	switch s {
	case NobleStatusFree, NobleStatusHostage, NobleStatusDungeon:
		return true
	}
	return false
}

// Sex is the sex of a noble, fixed when it is recruited (specs/succession.md
// § Sexe des nobles). Its values match the "sexe" column of prenoms.csv.
type Sex string

const (
	SexMale   Sex = "male"
	SexFemale Sex = "female"
)

// IsValid reports whether the sex is a known value.
func (s Sex) IsValid() bool {
	return s == SexMale || s == SexFemale
}

// CanHoldReligiousOrRoyalTitle reports whether a noble of this sex may become
// bishop, cardinal, pope or king. Secular titles and the line of succession
// are open to both sexes.
func (s Sex) CanHoldReligiousOrRoyalTitle() bool {
	return s == SexMale
}

// DeathCause identifies how a noble left play for good. It is recorded on the
// RemovedNoble entry so the lineage can tell a natural death (e.g. plague)
// apart from a deliberate killing, even though no order yet triggers an
// execution or an assassination (specs/succession.md § Lignée).
type DeathCause string

const (
	DeathCauseNatural       DeathCause = "natural"
	DeathCauseExecution     DeathCause = "execution"
	DeathCauseAssassination DeathCause = "assassination"
	// DeathCauseMartyr is the death of a cleric who fails the free revolt
	// appeasement rite (specs/religieux.md § Apaisement de révolte).
	DeathCauseMartyr DeathCause = "martyr"
	// DeathCauseFamine is the death of the nobles of an army that vanished
	// for want of rations, with no enemy to capture them.
	DeathCauseFamine DeathCause = "famine"
	// DeathCauseRevolt is the death of the nobles of a starving army a revolt
	// turned neutral.
	DeathCauseRevolt DeathCause = "revolt"
	// DeathCauseSacrifice is the death of the noble of an army wiped out by
	// its own wager on an attack, with no enemy to capture them.
	DeathCauseSacrifice DeathCause = "sacrifice"
	// DeathCauseSlaughter is the death of the nobles of an army a slaughter
	// destroyed when the attacking army vanished in the same resolution, with
	// nobody to capture them.
	DeathCauseSlaughter DeathCause = "slaughter"
)

// IsValid reports whether the death cause is a known value.
func (c DeathCause) IsValid() bool {
	switch c {
	case DeathCauseNatural, DeathCauseExecution, DeathCauseAssassination, DeathCauseMartyr, DeathCauseFamine, DeathCauseRevolt, DeathCauseSacrifice, DeathCauseSlaughter:
		return true
	}
	return false
}

// FiefTitle is the nobility rank of a fief. It is set from the territory count
// when the fief is constituted and only changes by an explicit rank change
// (titres.md, politique.md § Seigneurie et annexion): annexing never touches it.
type FiefTitle string

const (
	FiefTitleBarony     FiefTitle = "barony"
	FiefTitleCounty     FiefTitle = "county"
	FiefTitleMarquisate FiefTitle = "marquisate"
	FiefTitleDuchy      FiefTitle = "duchy"
)

// IsValid reports whether the fief title is a known value.
func (t FiefTitle) IsValid() bool {
	switch t {
	case FiefTitleBarony, FiefTitleCounty, FiefTitleMarquisate, FiefTitleDuchy:
		return true
	}
	return false
}

// FiefMinTerritories is the smallest group a T F order can constitute
// (titres.md).
const FiefMinTerritories = 3

// FiefTitleForSize returns the title a fief of size territories holds, and
// false below FiefMinTerritories. A barony has exactly 3 territories, a
// county 4, a marquisate 5, and a duchy 6 or more.
func FiefTitleForSize(size int) (FiefTitle, bool) {
	switch {
	case size < FiefMinTerritories:
		return "", false
	case size == 3:
		return FiefTitleBarony, true
	case size == 4:
		return FiefTitleCounty, true
	case size == 5:
		return FiefTitleMarquisate, true
	default:
		return FiefTitleDuchy, true
	}
}
