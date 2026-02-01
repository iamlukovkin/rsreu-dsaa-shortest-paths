package graph

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Graph struct {
	AdjacencyVector [][]int
	Weights         [][]int
	RowSizes        []int
	NodesCount      int
	Distances       []int
	Previous        []int
}

func NewGraph(matrix [][]int) *Graph {
	nodesCount := len(matrix)
	g := &Graph{
		NodesCount:      nodesCount,
		RowSizes:        make([]int, nodesCount),
		AdjacencyVector: make([][]int, nodesCount),
		Weights:         make([][]int, nodesCount),
	}
	for i := 0; i < nodesCount; i++ {
		for j := 0; j < nodesCount; j++ {
			if matrix[i][j] != 0 {
				g.RowSizes[i]++
			}
		}
	}
	for i := 0; i < nodesCount; i++ {
		g.AdjacencyVector[i] = make([]int, g.RowSizes[i])
		g.Weights[i] = make([]int, g.RowSizes[i])
		k := 0
		for j := 0; j < nodesCount; j++ {
			if matrix[i][j] != 0 {
				g.AdjacencyVector[i][k] = j
				g.Weights[i][k] = matrix[i][j]
				k++
			}
		}
	}
	return g
}

func (g *Graph) String() string {
	var b strings.Builder
	b.WriteString("Graph {\n\tstructure: {\n")
	for i := 0; i < g.NodesCount; i++ {
		b.WriteString(fmt.Sprintf("\t\t%d: [", i))
		for j := 0; j < g.RowSizes[i]; j++ {
			to := g.AdjacencyVector[i][j]
			w := g.Weights[i][j]

			b.WriteString(fmt.Sprintf("%d(%d)", to, w))
			if j < g.RowSizes[i]-1 {
				b.WriteString(", ")
			}
		}
		b.WriteString("]\n")
	}

	b.WriteString("\t},\n\tadjacencyVector: ")
	b.WriteString(addMatrix(g.AdjacencyVector))
	b.WriteString("\tweights: ")
	b.WriteString(addMatrix(g.Weights))
	b.WriteString("}")
	return b.String()
}

func addMatrix(matrix [][]int) string {
	var b strings.Builder

	b.WriteString("{\n")
	for i, row := range matrix {
		b.WriteString(fmt.Sprintf("\t\t%d: [", i))
		for j, v := range row {
			b.WriteString(strconv.Itoa(v))
			if j < len(row)-1 {
				b.WriteString(", ")
			}
		}
		b.WriteString("]\n")
	}
	b.WriteString("\t},\n")

	return b.String()
}

type topologicalSortParams struct {
	visited []bool
	label   []int
	num     int
}

func (g *Graph) depthFirstSearch(index int, params *topologicalSortParams) bool {
	params.visited[index] = true
	for _, j := range g.AdjacencyVector[index] {
		if !params.visited[j] {
			if g.depthFirstSearch(j, params) {
				return true
			}
		} else if params.label[j] == -1 {
			fmt.Printf("Контур через вершины %v и %v\n", index, j)
			return true
		}
	}
	params.num--
	params.label[index] = params.num
	return false
}

func (g *Graph) TopologicalSort() ([]int, bool) {
	nodesCount := g.NodesCount
	params := &topologicalSortParams{
		visited: make([]bool, nodesCount),
		label:   make([]int, nodesCount),
		num:     nodesCount,
	}
	for i := 0; i < nodesCount; i++ {
		params.label[i] = -1
	}
	for i := 0; i < nodesCount; i++ {
		if !params.visited[i] {
			if g.depthFirstSearch(i, params) {
				return nil, true
			}
		}
	}
	return params.label, false
}

func (g *Graph) GetShortestPaths(from int) ([]int, string) {
	distances := make([]int, g.NodesCount)
	previous := make([]int, g.NodesCount)
	for i := 0; i < g.NodesCount; i++ {
		distances[i] = int(math.Abs(math.MaxInt32))
		previous[i] = -1
	}
	distances[from] = 0
	order, hasCycle := g.TopologicalSort()
	fmt.Printf("Порядок вершин после топологической сортировки: %v\n", order)
	if hasCycle {
		return nil, "Graph contains a cycle"
	}
	for _, xJ := range order {
		for i, xI := range g.AdjacencyVector[xJ] {
			w := g.Weights[xJ][i]
			if distances[xI] > distances[xJ]+w {
				distances[xI] = distances[xJ] + w
				previous[xI] = xJ
			}
		}
	}
	return distances, ""
}

func (g *Graph) GetShortestPath(from int, to int) ([]int, int, string) {
	distances := make([]int, g.NodesCount)
	previous := make([]int, g.NodesCount)
	for i := 0; i < g.NodesCount; i++ {
		distances[i] = int(math.Abs(math.MaxInt32))
		previous[i] = -1
	}
	distances[from] = 0
	order, hasCycle := g.TopologicalSort()
	if hasCycle {
		return nil, -1, "Graph contains a cycle"
	}
	for _, xJ := range order {
		for i, xI := range g.AdjacencyVector[xJ] {
			w := g.Weights[xJ][i]
			if distances[xI] > distances[xJ]+w {
				distances[xI] = distances[xJ] + w
				previous[xI] = xJ
			}
		}
	}
	var path []int
	for u := to; u != -1; u = previous[u] {
		path = append([]int{u}, path...)
	}
	if len(path) == 0 || path[0] != from {
		return nil, -1, "No path found"
	}
	return path, distances[to], ""
}
