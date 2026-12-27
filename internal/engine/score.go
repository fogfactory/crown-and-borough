package engine

import (
	"errors"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/mapgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

var ErrGameFinished = errors.New("engine: game is finished")

// ScoreBreakdown contains the points currently held by one player. The total
// is deliberately stored alongside the categories so API consumers do not
// need to duplicate the scoring formula.
type ScoreBreakdown struct {
	Titles int `json:"titles"`
	// Alliance is the bonus earned from influence marriages, those that are
	// not the active head of both houses (specs/succession.md § Poids
	// d'alliance).
	Alliance int `json:"alliance"`
	// Hostages is the bonus earned from the titles of the nobles the player
	// holds hostage, never counting a noble already counted for the player
	// (or its head-alliance partner) through a marriage or another hostage
	// (specs/titres.md § Score de titres).
	Hostages int `json:"hostages"`
	// Ally is what the active-head spouse's house brings to a player evaluated
	// in alliance mode: the spouse's titles plus the spouse's own marriage and
	// hostage bonuses. The two houses score as one player, so a noble is never
	// counted twice for the pair (see alreadyCounted). Total = Titles + Alliance + Hostages + Ally.
	Ally  int `json:"ally"`
	Total int `json:"total"`
}

// crownHolder returns the player of the living king, whether or not the king
// currently exercises the crown.
func crownHolder(state *models.GameState) (models.PlayerID, bool) {
	if state.King == nil {
		return "", false
	}
	for _, noble := range state.Nobles {
		if noble.ID == *state.King {
			return noble.OwnerID, true
		}
	}
	return "", false
}

// popeHolder returns the player of the living pope.
func popeHolder(state *models.GameState) (models.PlayerID, bool) {
	if state.Pope == nil {
		return "", false
	}
	for _, noble := range state.Nobles {
		if noble.ID == *state.Pope {
			return noble.OwnerID, true
		}
	}
	return "", false
}

// ComputeScores calculates the public score for every player in the state,
// per the title score (titres.md § Score de titres): each title held is
// worth 1 point regardless of rank, replacing the former GDD §9 formula
// (territories, infrastructure, armies, nobles). Title sources are
// state.Fiefs — a fief still counts while vacant, until it is dissolved —,
// the crown and the papacy. Dignities and the other religious titles (bishop,
// cardinal) never score.
// Each source stays a self-contained pass over state.
func ComputeScores(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]ScoreBreakdown {
	scores := make(map[models.PlayerID]ScoreBreakdown)
	if state == nil {
		return scores
	}
	for _, player := range state.Players {
		scores[player.ID] = ScoreBreakdown{}
	}

	// Each fief earns 1 point regardless of size, vacant or not, until it
	// is dissolved (titres.md).
	for _, fief := range state.Fiefs {
		score, exists := scores[fief.OwnerID]
		if !exists {
			continue
		}
		score.Titles++
		scores[fief.OwnerID] = score
	}

	// The crown is one title, held by the king's player whether or not the
	// king currently exercises it (politique.md § Royauté); it stacks with
	// the king's fiefs and dignities.
	if holder, crowned := crownHolder(state); crowned {
		if score, exists := scores[holder]; exists {
			score.Titles++
			scores[holder] = score
		}
	}

	// The papacy is one title, held by the pope's player; it stacks with the
	// pope's fiefs.
	if holder, papal := popeHolder(state); papal {
		if score, exists := scores[holder]; exists {
			score.Titles++
			scores[holder] = score
		}
	}

	// Two houses joined by a head alliance score as a single player: the
	// bonuses below count a noble once for the pair, never one of the
	// partner's own nobles.
	partners := map[models.PlayerID]models.PlayerID{}
	for playerID := range scores {
		if partner, locked := activeHeadPartner(state, balance, playerID); locked {
			partners[playerID] = partner
		}
	}
	ledger := newNobleLedger(partners)
	applyMarriageBonuses(state, balance, scores, ledger)
	applyHostageBonuses(state, scores, ledger)

	// Ally and Total are written after every bonus is known; the loop only
	// reads the partner's Titles, Alliance and Hostages, which it never edits.
	for playerID, score := range scores {
		if partner, locked := partners[playerID]; locked {
			if partnerScore, known := scores[partner]; known {
				score.Ally = partnerScore.Titles + partnerScore.Alliance + partnerScore.Hostages
			}
		}
		score.Total = score.Titles + score.Alliance + score.Hostages + score.Ally
		scores[playerID] = score
	}
	return scores
}

// applyMarriageBonuses adds the marriage bonuses to each house's score
// (specs/succession.md § Poids d'alliance). A marriage that is the active head
// of both houses is a full alliance: no individual bonus, the two scores are
// combined for the joint victory instead. Every other active alliance is an
// influence marriage: each house gains the titles held by the other house's
// spouse, which count toward a solo win or a win through another head. Bonuses
// use the spouse's own titles, never a bonus-inflated score, so marriages
// cannot feed each other.
func applyMarriageBonuses(state *models.GameState, balance assetgen.Balance, scores map[models.PlayerID]ScoreBreakdown, ledger nobleLedger) {
	for _, marriage := range state.Marriages {
		houseA, houseB := marriageHouses(state, marriage)
		if houseA == houseB {
			continue
		}
		if category, ok := MarriageCategory(state, balance, marriage); !ok || category == AllianceHead {
			continue
		}
		spouseOwner := map[models.NobleID]models.PlayerID{marriage.NobleA: houseA, marriage.NobleB: houseB}
		for _, side := range [2]struct {
			player models.PlayerID
			spouse models.NobleID
		}{{houseA, marriage.NobleB}, {houseB, marriage.NobleA}} {
			if score, exists := scores[side.player]; exists {
				if !ledger.claim(side.player, side.spouse, spouseOwner[side.spouse]) {
					continue
				}
				score.Alliance += nobleTitleCount(state, side.spouse)
				scores[side.player] = score
			}
		}
	}
}

// applyHostageBonuses adds to each house the titles of the nobles it holds
// hostage: the owner of the army standing with the noble, when it is not the
// noble's own house. A noble counts once per house: one already counted
// through an influence marriage brings nothing more.
func applyHostageBonuses(state *models.GameState, scores map[models.PlayerID]ScoreBreakdown, ledger nobleLedger) {
	for _, noble := range state.Nobles {
		if noble.Status != models.NobleStatusHostage {
			continue
		}
		for _, army := range state.Armies {
			if army.TerritoryID != noble.LocationID || army.OwnerID == noble.OwnerID {
				continue
			}
			score, exists := scores[army.OwnerID]
			if !exists || !ledger.claim(army.OwnerID, noble.ID, noble.OwnerID) {
				break
			}
			score.Hostages += nobleTitleCount(state, noble.ID)
			scores[army.OwnerID] = score
			break
		}
	}
}

// nobleLedger records which nobles already count for a house, so that a noble
// brings its titles at most once per house, and once per head-alliance pair:
// the two houses of a pair score as one player.
type nobleLedger struct {
	counted  map[models.PlayerID]map[models.NobleID]bool
	partners map[models.PlayerID]models.PlayerID
}

func newNobleLedger(partners map[models.PlayerID]models.PlayerID) nobleLedger {
	return nobleLedger{counted: map[models.PlayerID]map[models.NobleID]bool{}, partners: partners}
}

// claim records that the noble, owned by owner, counts for player. It returns
// false, recording nothing, when the noble already counts for the player or
// its head-alliance partner, or belongs to that partner.
func (l nobleLedger) claim(player models.PlayerID, id models.NobleID, owner models.PlayerID) bool {
	if l.counted[player][id] {
		return false
	}
	if partner, locked := l.partners[player]; locked && (owner == partner || l.counted[partner][id]) {
		return false
	}
	if l.counted[player] == nil {
		l.counted[player] = map[models.NobleID]bool{}
	}
	l.counted[player][id] = true
	return true
}

// nobleTitleCount is the number of titles a noble holds: one per fief they
// hold, plus the crown if king. The pope cannot marry, so the papacy never
// counts here.
func nobleTitleCount(state *models.GameState, id models.NobleID) int {
	count := 0
	for _, fief := range state.Fiefs {
		if fief.HolderNobleID != nil && *fief.HolderNobleID == id {
			count++
		}
	}
	if state.King != nil && *state.King == id {
		count++
	}
	return count
}

// Victory modes a player is currently evaluated under.
const (
	VictoryModeSolo     = "solo"
	VictoryModeAlliance = "alliance"
)

// PlayerVictory describes what one player needs to win: the mode they are
// evaluated under, the title score required in that mode and, for an alliance,
// the partner whose score is added to theirs.
type PlayerVictory struct {
	Mode     string           `json:"mode"`
	Required int              `json:"required"`
	Partner  *models.PlayerID `json:"partner,omitempty"`
}

// VictoryStatus is the public view of the victory thresholds for a state.
type VictoryStatus struct {
	SoloThreshold     int                               `json:"soloThreshold"`
	AllianceThreshold int                               `json:"allianceThreshold"`
	Players           map[models.PlayerID]PlayerVictory `json:"players"`
}

// ComputeVictoryStatus returns the thresholds and each player's victory mode.
// A player with an active head (specs/titres.md § Seuil de victoire) can never
// win alone: they are evaluated in alliance mode against the alliance
// threshold, with the spouse's player as Partner. Every other player is
// evaluated against the solo threshold.
func ComputeVictoryStatus(state *models.GameState, balance assetgen.Balance) VictoryStatus {
	status := VictoryStatus{Players: map[models.PlayerID]PlayerVictory{}}
	if state == nil {
		return status
	}
	status.SoloThreshold, status.AllianceThreshold = VictoryThresholds(balance, len(state.Players))
	for _, player := range state.Players {
		if partner, locked := activeHeadPartner(state, balance, player.ID); locked {
			status.Players[player.ID] = PlayerVictory{Mode: VictoryModeAlliance, Required: status.AllianceThreshold, Partner: &partner}
			continue
		}
		status.Players[player.ID] = PlayerVictory{Mode: VictoryModeSolo, Required: status.SoloThreshold}
	}
	return status
}

// activeHeadPartner returns the player married through player's active head,
// and whether player has one. A head marriage between two nobles of the same
// house locks nobody.
func activeHeadPartner(state *models.GameState, balance assetgen.Balance, player models.PlayerID) (models.PlayerID, bool) {
	marriage, found := ActiveHeadMarriage(state, balance, player)
	if !found {
		return "", false
	}
	houseA, houseB := marriageHouses(state, marriage)
	if houseA == houseB {
		return "", false
	}
	if houseA == player {
		return houseB, true
	}
	return houseA, true
}

// PlayerAlive reports whether a player still controls a territory or owns a
// live army. Nobles alone do not keep a player in the game.
func PlayerAlive(state *models.GameState, playerID models.PlayerID) bool {
	if state == nil {
		return false
	}
	for _, fief := range state.Fiefs {
		if fief.OwnerID == playerID {
			return true
		}
	}
	for _, player := range state.Players {
		if player.ID == playerID && player.CapitalCastleID != nil {
			return true
		}
	}
	for _, army := range state.Armies {
		if army.OwnerID == playerID {
			return true
		}
	}
	return false
}

// RequiredPlayers lists the players the current turn waits for. An eliminated
// player never submits. During an action season, a player is only awaited when
// they can still order something: a free or hostage noble can emit a chain, and
// a card in hand can be played as a special order. During the candidacy turn
// only the houses owning a noble who may stand in a called election are
// awaited. The set is computed once for the whole state.
func RequiredPlayers(state *models.GameState) map[models.PlayerID]bool {
	required := map[models.PlayerID]bool{}
	if state == nil {
		return required
	}
	var candidates map[models.PlayerID]bool
	phase := state.Phase()
	if phase == models.TurnPhaseCandidacy {
		candidates = candidacyContext(state, assetgen.Balance{}).eligibleHouses()
	}
	for _, player := range state.Players {
		id := player.ID
		switch {
		case !PlayerAlive(state, id):
		case phase == models.TurnPhaseCandidacy:
			required[id] = candidates[id]
		case phase == models.TurnPhaseWinter:
			required[id] = true
		default:
			required[id] = canOrderInActionSeason(state, id)
		}
	}
	return required
}

// canOrderInActionSeason reports whether the player holds a card in hand or a
// noble outside the dungeon.
func canOrderInActionSeason(state *models.GameState, playerID models.PlayerID) bool {
	if state.SpecialDeck != nil && len(state.SpecialDeck.Hands[playerID]) > 0 {
		return true
	}
	for _, noble := range state.Nobles {
		if noble.OwnerID == playerID && noble.Status != models.NobleStatusDungeon {
			return true
		}
	}
	return false
}

// VictoryThresholds returns the solo and alliance title-score thresholds for
// playerCount players (titres.md § Seuil de victoire et fin de partie). Each is
// the configured share of the game territories (mapgen.TerritoriesPerPlayer
// per player) divided by the reference fief size, rounded up. The alliance
// threshold is always strictly above the solo one. Both are zero when the
// balance defines no victory block, which disables threshold victories.
func VictoryThresholds(balance assetgen.Balance, playerCount int) (solo, alliance int) {
	victory := balance.Victory
	if victory.ReferenceFiefSize < 1 || victory.SoloTerritoryPercent < 1 {
		return 0, 0
	}
	denominator := 100 * victory.ReferenceFiefSize
	territories := mapgen.TerritoriesPerPlayer * playerCount
	solo = (territories*victory.SoloTerritoryPercent + denominator - 1) / denominator
	alliance = (territories*victory.AllianceTerritoryPercent + denominator - 1) / denominator
	if alliance <= solo {
		alliance = solo + 1
	}
	return solo, alliance
}

// victoryUnit is what is scored against a threshold: one player without an
// active head against the solo threshold, or the two spouses of an active head
// with their combined score against the alliance threshold.
type victoryUnit struct {
	players  []models.PlayerID
	score    int
	required int
	alliance bool
	// crown and territories break a tie on score: whether the unit holds
	// the crown, then the territories its players control.
	crown       bool
	territories int
}

func (u victoryUnit) reached() bool { return u.required >= 1 && u.score >= u.required }

// victoryUnits lists the units of the state, one per solo player and one per
// alliance (deduplicated when both spouses have the marriage as active head).
func victoryUnits(state *models.GameState, balance assetgen.Balance) []victoryUnit {
	solo, alliance := VictoryThresholds(balance, len(state.Players))
	scores := ComputeScores(state, balance)
	held := map[models.PlayerID]int{}
	for _, controller := range state.TerritoryControllers() {
		held[controller]++
	}
	var units []victoryUnit
	holder, _ := crownHolder(state)
	seen := map[[2]models.PlayerID]bool{}
	for _, player := range state.Players {
		partner, locked := activeHeadPartner(state, balance, player.ID)
		if _, known := scores[partner]; !locked || !known {
			units = append(units, victoryUnit{players: []models.PlayerID{player.ID}, score: scores[player.ID].Total, required: solo, crown: holder != "" && holder == player.ID, territories: held[player.ID]})
			continue
		}
		key := [2]models.PlayerID{player.ID, partner}
		if partner < player.ID {
			key = [2]models.PlayerID{partner, player.ID}
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		units = append(units, victoryUnit{
			players:     []models.PlayerID{key[0], key[1]},
			score:       scores[player.ID].Total, // already includes the ally's share
			required:    alliance,
			alliance:    true,
			crown:       holder != "" && (holder == key[0] || holder == key[1]),
			territories: held[player.ID] + held[partner],
		})
	}
	return units
}

// thresholdReached reports whether any unit crossed its threshold. Thresholds
// are read only once the state has entered winter (the candidacy turn that
// precedes it included), before any winter event: during the other seasons the
// houses keep playing, and can react to a score that is high enough (an
// assassination, a marriage, a conquest...) before the check.
func thresholdReached(state *models.GameState, balance assetgen.Balance) bool {
	if state.Season != models.SeasonWinter {
		return false
	}
	for _, unit := range victoryUnits(state, balance) {
		if unit.reached() {
			return true
		}
	}
	return false
}

// GameFinished reports whether a state has reached an elimination, supremacy
// threshold or duration end condition. Turn values after the final winter are
// one greater than the configured number of years times four.
func GameFinished(state *models.GameState, balance assetgen.Balance) bool {
	if state == nil {
		return false
	}
	alive := 0
	for _, player := range state.Players {
		if PlayerAlive(state, player.ID) {
			alive++
		}
	}
	return alive <= 1 || thresholdReached(state, balance) ||
		(state.YearCount > 0 && state.CalendarTurn() > state.YearCount*4)
}

// VictoryOutcome is the result of a finished game (specs/titres.md § Victoire
// majeure, victoire mineure, échec). Major lists the major winners: one
// player, or the two spouses of a winning alliance with no hierarchy between
// them. Minor is the single minor winner, if any; every other player fails.
type VictoryOutcome struct {
	Major []models.PlayerID `json:"major"`
	Minor *models.PlayerID  `json:"minor,omitempty"`
}

// ResolveVictory returns the outcome once GameFinished is true. A sole
// survivor wins immediately; otherwise, among the units that crossed their
// threshold (or, at the duration limit, among all units) the highest score
// wins, ties resolved by compareUnits; units still tied are all major winners. The minor victory goes to
// the player best linked, through a chain of marriages, to a major winner.
func ResolveVictory(state *models.GameState, balance assetgen.Balance) VictoryOutcome {
	outcome := VictoryOutcome{Major: []models.PlayerID{}}
	if state == nil || !GameFinished(state, balance) {
		return outcome
	}
	var alive []models.PlayerID
	for _, player := range state.Players {
		if PlayerAlive(state, player.ID) {
			alive = append(alive, player.ID)
		}
	}
	if len(alive) == 1 {
		outcome.Major = alive
		return outcome
	}

	units := victoryUnits(state, balance)
	var candidates []victoryUnit
	for _, unit := range units {
		if unit.reached() {
			candidates = append(candidates, unit)
		}
	}
	reachedThreshold := len(candidates) > 0
	if !reachedThreshold {
		candidates = units
	}
	// Several units crossing their threshold at once: a solo win beats an
	// alliance win, then the higher score, then the crown, then the most
	// territories. Units still tied share the victory. A game where nobody
	// holds a title has no winner.
	var best []victoryUnit
	for _, unit := range candidates {
		if len(best) == 0 {
			best = []victoryUnit{unit}
			continue
		}
		switch compareUnits(unit, best[0], reachedThreshold) {
		case 1:
			best = []victoryUnit{unit}
		case 0:
			best = append(best, unit)
		}
	}
	if len(best) == 0 || best[0].score == 0 {
		return outcome
	}
	for _, unit := range best {
		for _, id := range unit.players {
			if !slices.Contains(outcome.Major, id) {
				outcome.Major = append(outcome.Major, id)
			}
		}
	}
	outcome.Minor = minorWinner(state, balance, outcome.Major)
	return outcome
}

// compareUnits returns 1 when a beats b, -1 when b beats a and 0 on a tie.
// soloFirst ranks a solo unit above an alliance one.
func compareUnits(a, b victoryUnit, soloFirst bool) int {
	if soloFirst && a.alliance != b.alliance {
		if a.alliance {
			return -1
		}
		return 1
	}
	for _, pair := range [3][2]int{{a.score, b.score}, {boolInt(a.crown), boolInt(b.crown)}, {a.territories, b.territories}} {
		if pair[0] != pair[1] {
			if pair[0] > pair[1] {
				return 1
			}
			return -1
		}
	}
	return 0
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// minorWinner picks, among the players linked to a major winner by a chain of
// active alliances (head or secondary; a marriage with a bastard is no link),
// the one whose strongest link into that chain has the highest alliance
// weight. A tie has no minor winner.
func minorWinner(state *models.GameState, balance assetgen.Balance, major []models.PlayerID) *models.PlayerID {
	type link struct {
		a, b   models.PlayerID
		weight int
	}
	var links []link
	for _, marriage := range state.Marriages {
		weight, ok := AllianceWeight(state, balance, marriage)
		houseA, houseB := marriageHouses(state, marriage)
		if ok && houseA != houseB && isAlliance(state, marriage) {
			links = append(links, link{houseA, houseB, weight})
		}
	}
	reached := map[models.PlayerID]bool{}
	for _, id := range major {
		reached[id] = true
	}
	for grew := true; grew; {
		grew = false
		for _, l := range links {
			if reached[l.a] != reached[l.b] {
				reached[l.a], reached[l.b] = true, true
				grew = true
			}
		}
	}
	isMajor := map[models.PlayerID]bool{}
	for _, id := range major {
		isMajor[id] = true
	}
	best := map[models.PlayerID]int{}
	for _, l := range links {
		for _, side := range [2][2]models.PlayerID{{l.a, l.b}, {l.b, l.a}} {
			if reached[side[0]] && !isMajor[side[0]] && reached[side[1]] {
				best[side[0]] = max(best[side[0]], l.weight)
			}
		}
	}
	var winner models.PlayerID
	top, tied := -1, false
	for _, player := range state.Players {
		weight, linked := best[player.ID]
		switch {
		case !linked:
		case weight > top:
			winner, top, tied = player.ID, weight, false
		case weight == top:
			tied = true
		}
	}
	if tied || top < 0 {
		return nil
	}
	return &winner
}

// WinnerForFinishedGame returns the sole major winner once GameFinished is
// true, or nil when nobody won or two spouses won jointly (see ResolveVictory
// for the full outcome).
func WinnerForFinishedGame(state *models.GameState, balance assetgen.Balance) *models.PlayerID {
	outcome := ResolveVictory(state, balance)
	if len(outcome.Major) != 1 {
		return nil
	}
	return &outcome.Major[0]
}
