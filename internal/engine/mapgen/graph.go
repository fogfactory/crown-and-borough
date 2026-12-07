package mapgen

import (
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func frontierRemovalChance(first, second models.Terrain) float64 {
	if first == models.TerrainPlain && second == models.TerrainPlain {
		return 0
	}
	if difficultFrontier(first, second) {
		return 0.40
	}
	return 0.10
}

func difficultFrontier(first, second models.Terrain) bool {
	return (first == models.TerrainMountain && second == models.TerrainMountain) ||
		(first == models.TerrainMountain && second == models.TerrainSwamp) ||
		(first == models.TerrainSwamp && second == models.TerrainMountain)
}

func edgeLess(first, second [2]int) bool {
	return first[0] < second[0] || (first[0] == second[0] && first[1] < second[1])
}

func components(edges [][2]int, n int) [][]int {
	return componentsFromMatrix(edgeMatrix(n, edges), n)
}

func componentsFromMatrix(matrix []bool, n int) [][]int {
	seen := make([]bool, n)
	sets := make([][]int, 0)
	for start := 0; start < n; start++ {
		if seen[start] {
			continue
		}
		seen[start] = true
		queue := []int{start}
		set := make([]int, 0)
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			set = append(set, current)
			for candidate := 0; candidate < n; candidate++ {
				if !seen[candidate] && matrixHasEdge(matrix, n, current, candidate) {
					seen[candidate] = true
					queue = append(queue, candidate)
				}
			}
		}
		sets = append(sets, set)
	}
	return sets
}

func degrees(edges [][2]int, n int) []int {
	return degreesFromMatrix(edgeMatrix(n, edges), n)
}

func degreesFromMatrix(matrix []bool, n int) []int {
	degree := make([]int, n)
	for first := 0; first < n; first++ {
		for second := first + 1; second < n; second++ {
			if matrixHasEdge(matrix, n, first, second) {
				degree[first]++
				degree[second]++
			}
		}
	}
	return degree
}

func orderedPair(first, second int) (int, int) {
	if first > second {
		return second, first
	}
	return first, second
}

func centroidDistanceSquared(centroids [][2]float64, first, second int) float64 {
	return squaredDistance(
		centroids[first][0],
		centroids[first][1],
		centroids[second][0],
		centroids[second][1],
	)
}

// articulationPoints returns the vertices whose removal disconnects at least
// two other vertices in their connected component. Tarjan's low-link traversal
// avoids trying every vertex removal separately; the matrix representation
// makes each graph traversal linear in the matrix size.
func articulationPoints(matrix []bool, n int) []int {
	discovery := make([]int, n)
	low := make([]int, n)
	parent := make([]int, n)
	articulation := make([]bool, n)
	for index := range discovery {
		discovery[index] = -1
		parent[index] = -1
	}

	time := 0
	var visit func(int)
	visit = func(current int) {
		discovery[current] = time
		low[current] = time
		time++
		children := 0
		for neighbor := 0; neighbor < n; neighbor++ {
			if !matrixHasEdge(matrix, n, current, neighbor) {
				continue
			}
			if discovery[neighbor] < 0 {
				parent[neighbor] = current
				children++
				visit(neighbor)
				if low[neighbor] < low[current] {
					low[current] = low[neighbor]
				}
				if parent[current] < 0 && children > 1 {
					articulation[current] = true
				}
				if parent[current] >= 0 && low[neighbor] >= discovery[current] {
					articulation[current] = true
				}
				continue
			}
			if neighbor != parent[current] && discovery[neighbor] < low[current] {
				low[current] = discovery[neighbor]
			}
		}
	}

	for start := 0; start < n; start++ {
		if discovery[start] < 0 {
			visit(start)
		}
	}

	points := make([]int, 0)
	for index, isArticulation := range articulation {
		if isArticulation {
			points = append(points, index)
		}
	}
	return points
}

func edgeMatrix(n int, edges [][2]int) []bool {
	matrix := make([]bool, n*n)
	for _, edge := range edges {
		if edge[0] < 0 || edge[0] >= n || edge[1] < 0 || edge[1] >= n || edge[0] == edge[1] {
			continue
		}
		matrixSetEdge(matrix, n, edge[0], edge[1])
	}
	return matrix
}

func matrixHasEdge(matrix []bool, n, first, second int) bool {
	return matrix[first*n+second]
}

func matrixSetEdge(matrix []bool, n, first, second int) {
	matrix[first*n+second] = true
	matrix[second*n+first] = true
}

func matrixClearEdge(matrix []bool, n, first, second int) {
	matrix[first*n+second] = false
	matrix[second*n+first] = false
}

func edgesFromMatrix(matrix []bool, n int) [][2]int {
	edges := make([][2]int, 0)
	for first := 0; first < n; first++ {
		for second := first + 1; second < n; second++ {
			if matrixHasEdge(matrix, n, first, second) {
				edges = append(edges, [2]int{first, second})
			}
		}
	}
	return edges
}
