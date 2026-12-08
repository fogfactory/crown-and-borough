package mapgen

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// borderGraph holds the kind of every geometric arc between two sites. The
// generator works on kinds from start to finish: it starts with plain borders
// everywhere, then demotes some arcs to marshes, lakes or mountains while the
// map keeps its connectivity and its degree caps (see frontieres.md).
type borderGraph struct {
	n     int
	kinds []models.BorderKind // symmetric n×n matrix, "" where the sites share no arc
}

func newBorderGraph(n int, arcs [][2]int) *borderGraph {
	graph := &borderGraph{n: n, kinds: make([]models.BorderKind, n*n)}
	for _, arc := range arcs {
		graph.set(arc[0], arc[1], models.BorderNone)
	}
	return graph
}

func (g *borderGraph) kind(first, second int) models.BorderKind {
	return g.kinds[first*g.n+second]
}

func (g *borderGraph) set(first, second int, kind models.BorderKind) {
	g.kinds[first*g.n+second] = kind
	g.kinds[second*g.n+first] = kind
}

func (g *borderGraph) clone() *borderGraph {
	return &borderGraph{n: g.n, kinds: append([]models.BorderKind(nil), g.kinds...)}
}

// level is the adjacency matrix of the borders that allow a reach: the attack
// graph, the support graph or the manoeuvre graph.
func (g *borderGraph) level(reach models.BorderReach) []bool {
	matrix := make([]bool, g.n*g.n)
	for index, kind := range g.kinds {
		matrix[index] = kind.Allows(reach)
	}
	return matrix
}

// edges lists the arcs (first < second) whose border allows a reach.
func (g *borderGraph) edges(reach models.BorderReach) [][2]int {
	return edgesFromMatrix(g.level(reach), g.n)
}

// arcs lists every arc, whatever its kind.
func (g *borderGraph) arcs() [][2]int {
	var arcs [][2]int
	for first := 0; first < g.n; first++ {
		for second := first + 1; second < g.n; second++ {
			if g.kind(first, second) != "" {
				arcs = append(arcs, [2]int{first, second})
			}
		}
	}
	return arcs
}

// cornerManeuverSlack is how far above its manoeuvre cap a territory may go
// through its corner links: the cap shapes the borders, and a lake shortcut at
// a vertex may take one more neighbor.
const cornerManeuverSlack = 1

// degreeCaps is the most neighbors a territory may have at each reach.
type degreeCaps struct{ maneuver, support, attack int }

// capsOf gives the degree caps of a terrain: hills and forests are more open
// than swamps and mountains. Zero values mean an unknown terrain.
func capsOf(terrain models.Terrain) degreeCaps {
	switch terrain {
	case models.TerrainMountain, models.TerrainSwamp:
		return degreeCaps{4, 3, 3}
	case models.TerrainHill:
		return degreeCaps{4, 4, 3}
	case models.TerrainForest:
		return degreeCaps{5, 4, 4}
	case models.TerrainPlain:
		return degreeCaps{5, 5, 4}
	default:
		return degreeCaps{}
	}
}

// maxLockPoints is the number of articulation territories the support graph
// may keep: a few chokepoints are wanted, but never a graph that falls apart.
const maxLockPoints = 2

// restrictions are the kinds an arc can be demoted to, from the least to the
// most restrictive.
var restrictions = []models.BorderKind{models.BorderMarsh, models.BorderLake, models.BorderMountains}

// suggestedWeights is how likely the kind a terrain pair suggests is drawn: a
// lake, the default for plain terrains, is suggested less firmly than the kinds
// a swamp or a mountain call for. The other kinds share the rest by their own
// weights below: marshes are the most common unsuggested choice, then lakes, and
// mountains (a wall) the rarest.
var suggestedWeights = map[models.BorderKind]float64{
	models.BorderMarsh:     0.6,
	models.BorderLake:      0.5,
	models.BorderMountains: 0.6,
}

var otherWeights = map[models.BorderKind]float64{
	models.BorderMarsh:     0.35,
	models.BorderLake:      0.15,
	models.BorderMountains: 0.05,
}

func kindWeight(kind models.BorderKind, first, second models.Terrain) float64 {
	if kind == models.BorderKindBetween(first, second) {
		return suggestedWeights[kind]
	}
	return otherWeights[kind]
}

// drawKind draws the preferred kind of a restrictive border between two
// terrains, then lists the other kinds from the least restrictive, as
// fallbacks when the preferred one would break the map.
func drawKind(roll float64, first, second models.Terrain) []models.BorderKind {
	total := 0.0
	for _, kind := range restrictions {
		total += kindWeight(kind, first, second)
	}
	roll *= total
	preferred := restrictions[len(restrictions)-1]
	for _, kind := range restrictions {
		weight := kindWeight(kind, first, second)
		if roll < weight {
			preferred = kind
			break
		}
		roll -= weight
	}
	return preferredFirst(restrictions, preferred)
}

// preferredFirst lists the kinds with the preferred one first, if it is among
// them, and the others in their original order.
func preferredFirst(kinds []models.BorderKind, preferred models.BorderKind) []models.BorderKind {
	order := slices.Clone(kinds)
	if index := slices.Index(order, preferred); index > 0 {
		order = slices.Insert(slices.Delete(order, index, index+1), 0, preferred)
	}
	return order
}

// keepsMapValid reports whether the graph still holds its structural rules
// after the arc between first and second changed from the kind previous: the
// attack graph is connected, and the support graph (the one every rule but the
// manoeuvre order walks) is connected, keeps at most maxLockPoints articulation
// territories and gives both ends of the arc at least two neighbors. Only the
// graphs the change touches are rechecked; the manoeuvre graph, which adds
// lakes to the support graph, needs no check of its own.
func keepsMapValid(g *borderGraph, first, second int, previous models.BorderKind) bool {
	current := g.kind(first, second)
	if previous.Allows(models.ReachAttack) != current.Allows(models.ReachAttack) &&
		len(componentsFromMatrix(g.level(models.ReachAttack), g.n)) != 1 {
		return false
	}
	if previous.Allows(models.ReachSupport) == current.Allows(models.ReachSupport) {
		return true
	}
	support := g.level(models.ReachSupport)
	if len(componentsFromMatrix(support, g.n)) != 1 {
		return false
	}
	degree := degreesFromMatrix(support, g.n)
	if degree[first] < 2 || degree[second] < 2 {
		return false
	}
	return len(articulationPoints(support, g.n)) <= maxLockPoints
}

// tryDemote sets an arc to the first kind of the list that keeps the map
// valid, and reports whether any did.
func tryDemote(g *borderGraph, first, second int, kinds []models.BorderKind) bool {
	previous := g.kind(first, second)
	for _, kind := range kinds {
		g.set(first, second, kind)
		if keepsMapValid(g, first, second, previous) {
			return true
		}
	}
	g.set(first, second, previous)
	return false
}

// pruneFrontiers starts with every geometric arc plain. It consumes two seeded
// draws per sorted arc (whether the frontier turns restrictive, then which
// kind), and only demotes an arc when the map stays valid.
func pruneFrontiers(rng *rand.Rand, g *borderGraph, terrain []models.Terrain) {
	for _, arc := range g.arcs() {
		removal := rng.Float64()
		kindRoll := rng.Float64()
		if removal >= frontierRemovalChance(terrain[arc[0]], terrain[arc[1]]) {
			continue
		}
		tryDemote(g, arc[0], arc[1], drawKind(kindRoll, terrain[arc[0]], terrain[arc[1]]))
	}
}

// capReach is one degree cap: the reach it limits, its cap for a terrain, and
// the kinds that take an arc out of that reach.
type capReach struct {
	counts models.BorderReach
	cap    func(degreeCaps) int
	// relief lists the kinds that take an arc out of the reach, from the least
	// to the most restrictive.
	relief []models.BorderKind
	// leastRestrictive keeps the order of relief even when the terrains of the
	// arc suggest another kind: the support cap prefers a lake to a wall, the
	// attack cap a marsh to a lake.
	leastRestrictive bool
	// slack is how far above the cap the final graph may go, through the corner
	// links added after the caps phase.
	slack int
}

// capReaches lists the caps in the order they are enforced.
var capReaches = []capReach{
	{models.ReachManeuver, func(c degreeCaps) int { return c.maneuver }, []models.BorderKind{models.BorderMountains}, false, cornerManeuverSlack},
	{models.ReachSupport, func(c degreeCaps) int { return c.support }, []models.BorderKind{models.BorderLake, models.BorderMountains}, true, 0},
	{models.ReachAttack, func(c degreeCaps) int { return c.attack }, restrictions, true, 0},
}

// findOverfull finds the first territory above a degree cap, and the cap it breaks.
func findOverfull(g *borderGraph, terrain []models.Terrain) (int, capReach, bool) {
	for _, reach := range capReaches {
		degree := degreesFromMatrix(g.level(reach.counts), g.n)
		for territory, value := range degree {
			if value > reach.cap(capsOf(terrain[territory])) {
				return territory, reach, true
			}
		}
	}
	return -1, capReach{}, false
}

// capDegrees demotes arcs until every territory is within its caps. Candidates
// are tried by difficult terrain pairs first, then the longest centroid
// distance, then lower indexes; each is demoted to the kind its terrains
// suggest when that relieves the broken cap and keeps the map valid, else to
// the least restrictive kind that does.
func capDegrees(g *borderGraph, terrain []models.Terrain, centroids [][2]float64) error {
	if len(centroids) != g.n {
		return fmt.Errorf("mapgen: centroid count does not match terrain count")
	}
	for {
		territory, reach, broken := findOverfull(g, terrain)
		if !broken {
			return nil
		}
		first, second, kind, found := bestDegreeCapCandidate(g, terrain, centroids, territory, reach)
		if !found {
			return fmt.Errorf(
				"mapgen: cannot enforce max degree for territory %s (cap %d)",
				siteLabel(territory), reach.cap(capsOf(terrain[territory])),
			)
		}
		g.set(first, second, kind)
	}
}

func bestDegreeCapCandidate(
	g *borderGraph,
	terrain []models.Terrain,
	centroids [][2]float64,
	overfullSite int,
	reach capReach,
) (int, int, models.BorderKind, bool) {
	bestFirst, bestSecond := -1, -1
	var bestKind models.BorderKind
	bestDifficult := false
	bestDistance := 0.0
	for other := 0; other < g.n; other++ {
		current := g.kind(overfullSite, other)
		if other == overfullSite || current == "" || !current.Allows(reach.counts) {
			continue
		}
		kind, ok := reliefKind(g, overfullSite, other, reach, terrain)
		if !ok {
			continue
		}
		first, second := orderedPair(overfullSite, other)
		difficult := difficultFrontier(terrain[first], terrain[second])
		distance := centroidDistanceSquared(centroids, first, second)
		if bestFirst < 0 ||
			(difficult && !bestDifficult) ||
			(difficult == bestDifficult && (distance > bestDistance ||
				(distance == bestDistance && (first < bestFirst || (first == bestFirst && second < bestSecond))))) {
			bestFirst, bestSecond, bestKind = first, second, kind
			bestDifficult = difficult
			bestDistance = distance
		}
	}
	return bestFirst, bestSecond, bestKind, bestFirst >= 0
}

// reliefKind finds the kind that takes the arc out of the reach and keeps the
// map valid, leaving the graph unchanged: the kind its terrains suggest when it
// relieves the cap (unless the cap keeps the least restrictive first), then
// the least restrictive of the others.
func reliefKind(g *borderGraph, first, second int, reach capReach, terrain []models.Terrain) (models.BorderKind, bool) {
	previous := g.kind(first, second)
	defer g.set(first, second, previous)
	order := reach.relief
	if !reach.leastRestrictive {
		order = preferredFirst(reach.relief, models.BorderKindBetween(terrain[first], terrain[second]))
	}
	for _, kind := range order {
		g.set(first, second, kind)
		if keepsMapValid(g, first, second, previous) {
			return kind, true
		}
	}
	return "", false
}

// enforceDegreeCaps keeps stochastic pruning from turning an otherwise valid
// geometric graph into an irreducible degree-cap configuration: it caps the
// pruned graph g in place and, when the caps cannot be met, falls back to a
// copy of the all-plain graph, the most flexible start, and lets the caps
// alone decide which arcs to demote.
func enforceDegreeCaps(g *borderGraph, plain *borderGraph, terrain []models.Terrain, centroids [][2]float64) (*borderGraph, error) {
	err := capDegrees(g, terrain, centroids)
	if err == nil {
		return g, nil
	}
	fallback := plain.clone()
	if capDegrees(fallback, terrain, centroids) == nil {
		return fallback, nil
	}
	return nil, err
}

// lakeSoftening is the chance a lake left by the caps phase becomes a marsh
// instead, when both its ends have room under their support cap.
const lakeSoftening = 0.5

// softenLakes turns some lakes into marshes where the support caps allow it: the
// caps phase can only relieve the support cap with a lake, which would leave
// marshes rarer than lakes. It draws once per lake, in sorted arc order.
func softenLakes(rng *rand.Rand, g *borderGraph, terrain []models.Terrain) {
	supportDegree := degreesFromMatrix(g.level(models.ReachSupport), g.n)
	for _, arc := range g.arcs() {
		if g.kind(arc[0], arc[1]) != models.BorderLake {
			continue
		}
		roll := rng.Float64()
		first, second := arc[0], arc[1]
		if roll >= lakeSoftening ||
			supportDegree[first]+1 > capsOf(terrain[first]).support ||
			supportDegree[second]+1 > capsOf(terrain[second]).support {
			continue
		}
		g.set(first, second, models.BorderMarsh)
		supportDegree[first]++
		supportDegree[second]++
	}
}

// linkCorners adds the corner links to the graph and returns the kind of each
// corner vertex. A corner link is mountains, with no passage, where a mountain
// terrain is involved, where a mountains border ends at its vertex, or where a
// lake would push a territory over its manoeuvre cap plus cornerManeuverSlack.
// Otherwise it is a lake: only the manoeuvre order crosses it, a shortcut. A
// vertex is mountains if any of its links is.
func linkCorners(g *borderGraph, links []cornerLink, terrain []models.Terrain) map[[2]int]models.BorderKind {
	degree := degreesFromMatrix(g.level(models.ReachManeuver), g.n)
	for _, link := range links {
		if g.kind(link.first, link.second) != "" {
			continue
		}
		kind := models.BorderLake
		if terrain[link.first] == models.TerrainMountain || terrain[link.second] == models.TerrainMountain ||
			wallAt(g, link.owners) ||
			degree[link.first]+1 > capsOf(terrain[link.first]).maneuver+cornerManeuverSlack ||
			degree[link.second]+1 > capsOf(terrain[link.second]).maneuver+cornerManeuverSlack {
			kind = models.BorderMountains
		} else {
			degree[link.first]++
			degree[link.second]++
		}
		g.set(link.first, link.second, kind)
	}
	vertexKinds := make(map[[2]int]models.BorderKind)
	for _, link := range links {
		if g.kind(link.first, link.second) == models.BorderMountains || vertexKinds[link.point] == "" {
			vertexKinds[link.point] = g.kind(link.first, link.second)
		}
	}
	return vertexKinds
}

// wallAt reports whether a mountains border joins two of the sites.
func wallAt(g *borderGraph, sites []int) bool {
	for index, first := range sites {
		for _, second := range sites[index+1:] {
			if g.kind(first, second) == models.BorderMountains {
				return true
			}
		}
	}
	return false
}

// validateBorderGraph checks the final graph: the attack graph is connected,
// the support graph is connected with at most maxLockPoints articulation
// territories and every territory has at least two support neighbors, and no
// reach exceeds its cap.
func validateBorderGraph(g *borderGraph, terrain []models.Terrain) error {
	if len(terrain) != g.n {
		return fmt.Errorf("mapgen: terrain count does not match graph size")
	}
	if len(componentsFromMatrix(g.level(models.ReachAttack), g.n)) != 1 {
		return fmt.Errorf("mapgen: final attack graph is disconnected")
	}
	support := g.level(models.ReachSupport)
	if len(componentsFromMatrix(support, g.n)) != 1 {
		return fmt.Errorf("mapgen: final graph is disconnected")
	}
	if articulation := articulationPoints(support, g.n); len(articulation) > maxLockPoints {
		return fmt.Errorf(
			"mapgen: final graph has %d articulation territories (first %s), at most %d are allowed",
			len(articulation), siteLabel(articulation[0]), maxLockPoints,
		)
	}
	for index := range terrain {
		if capsOf(terrain[index]) == (degreeCaps{}) {
			return fmt.Errorf("mapgen: territory %s has invalid terrain %q", siteLabel(index), terrain[index])
		}
	}
	for _, reach := range capReaches {
		for index, degree := range degreesFromMatrix(g.level(reach.counts), g.n) {
			if maximum := reach.cap(capsOf(terrain[index])) + reach.slack; degree > maximum {
				return fmt.Errorf("mapgen: territory %s has degree %d, want at most %d", siteLabel(index), degree, maximum)
			}
		}
	}
	for index, degree := range degreesFromMatrix(support, g.n) {
		if degree < 2 {
			return fmt.Errorf("mapgen: territory %s has degree %d, want at least 2", siteLabel(index), degree)
		}
	}
	return nil
}
