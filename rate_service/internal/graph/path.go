package graph

import (
	"container/heap"
	"errors"
	"math"
	"strings"
	"sync"
)

var (
	// ErrNoPath indicates no path exists between the nodes.
	ErrNoPath = errors.New("no path exists between nodes")
	// ErrNodeNotFound indicates a node doesn't exist in the graph.
	ErrNodeNotFound = errors.New("node not found in graph")
)

// RateGraph represents a directed graph of exchange rates.
type RateGraph struct {
	// edges maps node -> map of neighbor -> edge
	edges map[string]map[string]*Edge
	mu    sync.RWMutex
}

// Edge represents a directed edge with rate information.
type Edge struct {
	From   string
	To     string
	Rate   float64
	Source string
	Weight float64 // -log(rate) for shortest path calculation
}

// NewRateGraph creates a new RateGraph.
func NewRateGraph() *RateGraph {
	return &RateGraph{
		edges: make(map[string]map[string]*Edge),
	}
}

// AddEdge adds a directed edge to the graph.
func (g *RateGraph) AddEdge(from, to string, rate float64, source string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.edges[from] == nil {
		g.edges[from] = make(map[string]*Edge)
	}
	if g.edges[to] == nil {
		g.edges[to] = make(map[string]*Edge)
	}

	// Calculate weight as -log(rate) for multiplication in path finding
	weight := -math.Log(rate)
	if math.IsInf(weight, 0) || math.IsNaN(weight) {
		weight = math.MaxFloat64
	}

	g.edges[from][to] = &Edge{
		From:   from,
		To:     to,
		Rate:   rate,
		Source: source,
		Weight: weight,
	}
}

// RemoveEdge removes a directed edge from the graph.
func (g *RateGraph) RemoveEdge(from, to string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.edges[from] != nil {
		delete(g.edges[from], to)
	}
}

// AddBidirectionalEdge adds edges in both directions.
func (g *RateGraph) AddBidirectionalEdge(a, b string, rateAB float64, source string) {
	// rate BA = 1 / rate AB
	rateBA := 1 / rateAB
	g.AddEdge(a, b, rateAB, source)
	g.AddEdge(b, a, rateBA, source)
}

// Nodes returns all nodes in the graph.
func (g *RateGraph) Nodes() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	nodes := make([]string, 0, len(g.edges))
	for node := range g.edges {
		nodes = append(nodes, node)
	}
	return nodes
}

// HasCurrency checks if a currency exists in the graph.
func (g *RateGraph) HasCurrency(currency string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	_, exists := g.edges[currency]
	return exists
}

// EdgesFrom returns all edges from a node.
func (g *RateGraph) EdgesFrom(node string) []*Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if g.edges[node] == nil {
		return nil
	}

	edges := make([]*Edge, 0, len(g.edges[node]))
	for _, edge := range g.edges[node] {
		edges = append(edges, edge)
	}
	return edges
}

// Path represents a path through the graph.
type Path struct {
	Nodes  []string
	Edges  []*Edge
	Rate   float64
	Weight float64
}

// FindShortestPath finds the shortest path between two nodes using Dijkstra's algorithm.
// The path is calculated to maximize the resulting rate (multiplicative).
func (g *RateGraph) FindShortestPath(from, to string) (*Path, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	// Check if nodes exist in the graph
	if _, exists := g.edges[from]; !exists {
		return nil, ErrNodeNotFound
	}
	if _, exists := g.edges[to]; !exists {
		return nil, ErrNodeNotFound
	}

	// Dijkstra's algorithm
	type state struct {
		node   string
		path   []*Edge
		weight float64
	}

	// Priority queue for Dijkstra
	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	// Track best weight for each node
	bestWeight := make(map[string]float64)

	// Initialize with start node
	initial := &item{
		node:   from,
		weight: 0,
	}
	heap.Push(&pq, initial)
	bestWeight[from] = 0

	visited := make(map[string]bool)

	var resultPath *Path

	for pq.Len() > 0 {
		current := heap.Pop(&pq).(*item)

		if visited[current.node] {
			continue
		}
		visited[current.node] = true

		// Check if we reached the destination
		if current.node == to {
			// Calculate total rate from edges
			var totalRate float64 = 1
			var totalWeight float64 = 0
			nodes := []string{from}
			edges := make([]*Edge, 0)

			for _, edge := range current.path {
				totalRate *= edge.Rate
				totalWeight += edge.Weight
				nodes = append(nodes, edge.To)
				edges = append(edges, edge)
			}

			resultPath = &Path{
				Nodes:  nodes,
				Edges:  edges,
				Rate:   totalRate,
				Weight: totalWeight,
			}
			break
		}

		// Explore neighbors
		if g.edges[current.node] != nil {
			for neighbor, edge := range g.edges[current.node] {
				if visited[neighbor] {
					continue
				}

				newWeight := current.weight + edge.Weight

				// Check if we found a better path to this neighbor
				if _, exists := bestWeight[neighbor]; !exists || newWeight < bestWeight[neighbor] {
					bestWeight[neighbor] = newWeight

					newPath := make([]*Edge, len(current.path))
					copy(newPath, current.path)
					newPath = append(newPath, edge)

					heap.Push(&pq, &item{
						node:   neighbor,
						weight: newWeight,
						path:   newPath,
					})
				}
			}
		}
	}

	if resultPath == nil {
		return nil, ErrNoPath
	}

	return resultPath, nil
}

// FindBestPath finds the path with the best (highest) rate between two nodes.
func (g *RateGraph) FindBestPath(from, to string) (*Path, error) {
	return g.FindShortestPath(from, to)
}

// GetRate calculates the rate for a path between two nodes.
func (g *RateGraph) GetRate(from, to string) (float64, error) {
	path, err := g.FindShortestPath(from, to)
	if err != nil {
		return 0, err
	}
	return path.Rate, nil
}

// BuildFromRates builds a graph from a map of rate keys to values.
// Rate keys should be in format "BASE_QUOTE" (e.g., "BTC_USDT").
func (g *RateGraph) BuildFromRates(rates map[string]float64, source string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	for key, rate := range rates {
		base, quote, ok := splitRateKey(key)
		if ok {
			g.addEdgeUnsafe(base, quote, rate, source)
		}
	}
}

// addEdgeUnsafe adds an edge without locking (caller must hold lock).
func (g *RateGraph) addEdgeUnsafe(from, to string, rate float64, source string) {
	if g.edges[from] == nil {
		g.edges[from] = make(map[string]*Edge)
	}
	if g.edges[to] == nil {
		g.edges[to] = make(map[string]*Edge)
	}

	weight := -math.Log(rate)
	if math.IsInf(weight, 0) || math.IsNaN(weight) {
		weight = math.MaxFloat64
	}

	g.edges[from][to] = &Edge{
		From:   from,
		To:     to,
		Rate:   rate,
		Source: source,
		Weight: weight,
	}
}

// splitRateKey splits a rate key into base and quote parts.
func splitRateKey(key string) (string, string, bool) {
	parts := strings.SplitN(key, "_", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// priorityQueue implements heap.Interface for Dijkstra's algorithm.
type priorityQueue []*item

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	return pq[i].weight < pq[j].weight
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*item))
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// item represents a node in the priority queue.
type item struct {
	node   string
	weight float64
	path   []*Edge
}
