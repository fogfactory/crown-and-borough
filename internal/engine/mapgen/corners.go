package mapgen

import (
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// CornerContact is a vertex shared by two territories that have no frontier in
// common: they touch only at that point. Between holds their codes, sorted.
// Kind says what the contact allows: a lake contact lets an army manoeuvre
// from one territory to the other (a shortcut), a mountains contact nothing. It
// is mountains if any pair of territories touching at the vertex is.
type CornerContact struct {
	Point   [2]int            `json:"point"`
	Between [2]string         `json:"between"`
	Kind    models.BorderKind `json:"kind"`
}

// cornerContacts returns one contact per vertex where some pair of territories
// shares the vertex but no polygon edge, ordered by point. A vertex where every
// pair shares a frontier, such as an ordinary three-way junction, has none.
func cornerContacts(territories []Territory) []CornerContact {
	edges := make(map[string]map[[2][2]int]bool, len(territories))
	owners := make(map[[2]int][]string)
	for _, territory := range territories {
		set := make(map[[2][2]int]bool, len(territory.Points))
		for index, point := range territory.Points {
			next := territory.Points[(index+1)%len(territory.Points)]
			set[orderedEdge(point, next)] = true
			owners[point] = append(owners[point], territory.ID)
		}
		edges[territory.ID] = set
	}
	shareEdge := func(first, second string) bool {
		for edge := range edges[first] {
			if edges[second][edge] {
				return true
			}
		}
		return false
	}

	contacts := make([]CornerContact, 0)
	for point, ids := range owners {
		sort.Strings(ids)
		if contact, found := firstCornerPair(ids, shareEdge); found {
			contacts = append(contacts, CornerContact{Point: point, Between: contact})
		}
	}
	sort.Slice(contacts, func(i, j int) bool {
		first, second := contacts[i].Point, contacts[j].Point
		return first[0] < second[0] || (first[0] == second[0] && first[1] < second[1])
	})
	return contacts
}

func firstCornerPair(ids []string, shareEdge func(first, second string) bool) ([2]string, bool) {
	for i, first := range ids {
		for _, second := range ids[i+1:] {
			if !shareEdge(first, second) {
				return [2]string{first, second}, true
			}
		}
	}
	return [2]string{}, false
}

func orderedEdge(first, second [2]int) [2][2]int {
	if first[0] > second[0] || (first[0] == second[0] && first[1] > second[1]) {
		return [2][2]int{second, first}
	}
	return [2][2]int{first, second}
}

// cornerLink is a pair of sites that touch at a vertex without sharing a
// frontier. Owners holds every site that has the vertex.
type cornerLink struct {
	point         [2]int
	first, second int
	owners        []int
}

// cornerLinks lists every pair of sites that touch at a vertex without sharing
// a polygon edge, ordered by vertex, then by site index.
func cornerLinks(polygons [][][2]int) []cornerLink {
	edges := make([]map[[2][2]int]bool, len(polygons))
	owners := make(map[[2]int][]int)
	for site, polygon := range polygons {
		edges[site] = make(map[[2][2]int]bool, len(polygon))
		for index, point := range polygon {
			next := polygon[(index+1)%len(polygon)]
			edges[site][orderedEdge(point, next)] = true
			owners[point] = append(owners[point], site)
		}
	}
	shareEdge := func(first, second int) bool {
		for edge := range edges[first] {
			if edges[second][edge] {
				return true
			}
		}
		return false
	}

	points := make([][2]int, 0, len(owners))
	for point := range owners {
		points = append(points, point)
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i][0] < points[j][0] || (points[i][0] == points[j][0] && points[i][1] < points[j][1])
	})
	links := make([]cornerLink, 0)
	for _, point := range points {
		sites := owners[point]
		sort.Ints(sites)
		for i, first := range sites {
			for _, second := range sites[i+1:] {
				if !shareEdge(first, second) {
					links = append(links, cornerLink{point: point, first: first, second: second, owners: sites})
				}
			}
		}
	}
	return links
}
