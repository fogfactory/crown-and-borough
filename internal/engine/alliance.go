package engine

import (
	"slices"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// nobleAllianceWeight is the succession rank plus the title rank of a living
// noble (specs/succession.md § Poids d'alliance). It reports false when the
// noble is not alive.
func nobleAllianceWeight(state *models.GameState, balance assetgen.AllianceBalance, nobleID models.NobleID) (int, bool) {
	var owner models.PlayerID
	found := false
	for _, noble := range state.Nobles {
		if noble.ID == nobleID {
			owner, found = noble.OwnerID, true
			break
		}
	}
	if !found {
		return 0, false
	}
	weight := 0
	ranks := balance.SuccessionRanks
	for position, noble := range state.SuccessionLine(owner) {
		if noble.ID == nobleID && len(ranks) > 0 {
			weight = ranks[min(position, len(ranks)-1)]
			break
		}
	}
	titleRank := 0
	if fief := state.HighestHeldFief(nobleID); fief != nil {
		titleRank = balance.TitleRanks[fief.Title]
	}
	if state.IsKing(nobleID) {
		titleRank = max(titleRank, balance.CrownRank)
	}
	weight += titleRank
	return weight, true
}

// isAlliance reports whether the marriage is an alliance, one that can be the
// head of its houses and links them toward a minor victory: it is active and
// neither spouse carries a dignity that makes it no alliance (the bastard).
// Such a marriage is still an influence marriage for the score.
func isAlliance(state *models.GameState, marriage models.Marriage) bool {
	if !marriage.Active(state) {
		return false
	}
	for _, noble := range state.Nobles {
		if (noble.ID == marriage.NobleA || noble.ID == marriage.NobleB) && !noble.MarriageIsAlliance() {
			return false
		}
	}
	return true
}

// marriageHouses returns the owners of the two spouses.
func marriageHouses(state *models.GameState, marriage models.Marriage) (models.PlayerID, models.PlayerID) {
	var a, b models.PlayerID
	for _, noble := range state.Nobles {
		switch noble.ID {
		case marriage.NobleA:
			a = noble.OwnerID
		case marriage.NobleB:
			b = noble.OwnerID
		}
	}
	return a, b
}

// AllianceWeight is the alliance weight of a marriage: the weaker spouse's
// weight plus DensityBonus per other alliance between the same two players,
// uncapped; a marriage with a bastard does not count toward the bonus of the
// others. It reports false when the marriage is not active (ended by a death).
func AllianceWeight(state *models.GameState, balance assetgen.Balance, marriage models.Marriage) (int, bool) {
	if state == nil || !marriage.Active(state) {
		return 0, false
	}
	weightA, _ := nobleAllianceWeight(state, balance.Alliance, marriage.NobleA)
	weightB, _ := nobleAllianceWeight(state, balance.Alliance, marriage.NobleB)
	weight := min(weightA, weightB)

	houseA, houseB := marriageHouses(state, marriage)
	for _, other := range state.Marriages {
		if (other.NobleA == marriage.NobleA && other.NobleB == marriage.NobleB) || !isAlliance(state, other) {
			continue
		}
		otherA, otherB := marriageHouses(state, other)
		if (otherA == houseA && otherB == houseB) || (otherA == houseB && otherB == houseA) {
			weight += balance.Alliance.DensityBonus
		}
	}
	return weight, true
}

// AllianceCategory is the category of an active alliance: head or secondary.
type AllianceCategory string

const (
	AllianceHead      AllianceCategory = "head"
	AllianceSecondary AllianceCategory = "secondary"
)

// MarriageCategory classifies an active marriage: head when it is the active
// head of both its houses, secondary otherwise, and always secondary when a
// spouse is a bastard (specs/succession.md § Tête active). It is derived from the state on every call, so deaths, executions,
// assassinations, claims and title changes reclassify the marriage without
// any stored value. It reports false when the marriage is not active.
func MarriageCategory(state *models.GameState, balance assetgen.Balance, marriage models.Marriage) (AllianceCategory, bool) {
	if _, ok := AllianceWeight(state, balance, marriage); !ok {
		return "", false
	}
	houseA, houseB := marriageHouses(state, marriage)
	if houseA != houseB && isAlliance(state, marriage) {
		heads := activeHeads(state, balance)
		if sameMarriage(heads[houseA], marriage) && sameMarriage(heads[houseB], marriage) {
			return AllianceHead, true
		}
	}
	return AllianceSecondary, true
}

func sameMarriage(a, b models.Marriage) bool {
	return a.NobleA == b.NobleA && a.NobleB == b.NobleB
}

// activeHeads assigns each house its active head (specs/succession.md § Tête
// active). Alliances are taken by descending alliance weight, ties going to
// the oldest marriage, then to the first recorded; one is kept only if
// neither of its houses already has a head, so a marriage is a head for both
// houses or for neither. It is derived from the state on every call, so
// deaths, executions and title changes reassign heads with no stored value.
func activeHeads(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]models.Marriage {
	type candidate struct {
		marriage models.Marriage
		weight   int
	}
	var candidates []candidate
	for _, marriage := range state.Marriages {
		houseA, houseB := marriageHouses(state, marriage)
		if houseA == houseB {
			continue
		}
		if !isAlliance(state, marriage) {
			continue
		}
		weight, _ := AllianceWeight(state, balance, marriage)
		candidates = append(candidates, candidate{marriage, weight})
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		if a.weight != b.weight {
			return b.weight - a.weight
		}
		return a.marriage.Turn - b.marriage.Turn
	})
	heads := map[models.PlayerID]models.Marriage{}
	for _, c := range candidates {
		houseA, houseB := marriageHouses(state, c.marriage)
		if _, taken := heads[houseA]; taken {
			continue
		}
		if _, taken := heads[houseB]; taken {
			continue
		}
		heads[houseA], heads[houseB] = c.marriage, c.marriage
	}
	return heads
}

// ActiveHeadMarriage returns the player's active head marriage, if any.
func ActiveHeadMarriage(state *models.GameState, balance assetgen.Balance, player models.PlayerID) (models.Marriage, bool) {
	if state == nil {
		return models.Marriage{}, false
	}
	marriage, found := activeHeads(state, balance)[player]
	return marriage, found
}

// HeadAlliance is a pair of houses joined by the active head marriage of both:
// the alliance that scores and wins as one player. Marriages counts the active
// alliances between the two houses, the head one included.
type HeadAlliance struct {
	Players   [2]models.PlayerID `json:"players"`
	Marriages int                `json:"marriages"`
}

// HeadAlliances lists the head alliances of the state, one per pair of houses
// (each house has at most one), the pair ordered by player ID.
func HeadAlliances(state *models.GameState, balance assetgen.Balance) []HeadAlliance {
	alliances := []HeadAlliance{}
	if state == nil {
		return alliances
	}
	for _, player := range state.Players {
		partner, locked := activeHeadPartner(state, balance, player.ID)
		if !locked || partner < player.ID {
			continue
		}
		count := 0
		for _, marriage := range state.Marriages {
			if !isAlliance(state, marriage) {
				continue
			}
			houseA, houseB := marriageHouses(state, marriage)
			if (houseA == player.ID && houseB == partner) || (houseA == partner && houseB == player.ID) {
				count++
			}
		}
		alliances = append(alliances, HeadAlliance{Players: [2]models.PlayerID{player.ID, partner}, Marriages: count})
	}
	slices.SortFunc(alliances, func(a, b HeadAlliance) int {
		if a.Players[0] != b.Players[0] {
			return strings.Compare(string(a.Players[0]), string(b.Players[0]))
		}
		return strings.Compare(string(a.Players[1]), string(b.Players[1]))
	})
	return alliances
}
