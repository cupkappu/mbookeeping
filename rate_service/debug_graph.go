package main

import (
	"fmt"

	"rate_service/internal/graph"
)

func main() {
	// Create graph and add edges manually
	g := graph.NewRateGraph()

	// Add edges from static provider data
	g.AddBidirectionalEdge("BTC", "USDT", 45000.0, "static")
	g.AddBidirectionalEdge("ETH", "USDT", 2500.0, "static")
	g.AddBidirectionalEdge("SOL", "USDT", 100.0, "static")
	g.AddBidirectionalEdge("BTC", "ETH", 18.0, "static")

	fmt.Println("Graph nodes:", g.Nodes())

	// Check edges from SOL
	fmt.Println("\nEdges from SOL:")
	for _, edge := range g.EdgesFrom("SOL") {
		fmt.Printf("  SOL -> %s (rate=%v, weight=%v)\n", edge.To, edge.Rate, edge.Weight)
	}

	// Check edges from USDT
	fmt.Println("\nEdges from USDT:")
	for _, edge := range g.EdgesFrom("USDT") {
		fmt.Printf("  USDT -> %s (rate=%v, weight=%v)\n", edge.To, edge.Rate, edge.Weight)
	}

	// Check edges from BTC
	fmt.Println("\nEdges from BTC:")
	for _, edge := range g.EdgesFrom("BTC") {
		fmt.Printf("  BTC -> %s (rate=%v, weight=%v)\n", edge.To, edge.Rate, edge.Weight)
	}

	// Check edges from ETH
	fmt.Println("\nEdges from ETH:")
	for _, edge := range g.EdgesFrom("ETH") {
		fmt.Printf("  ETH -> %s (rate=%v, weight=%v)\n", edge.To, edge.Rate, edge.Weight)
	}

	// Try to find path SOL -> BTC
	fmt.Println("\n--- Testing path finding ---")

	testPairs := [][2]string{
		{"SOL", "BTC"},
		{"ETH", "SOL"},
		{"BTC", "SOL"},
		{"SOL", "ETH"},
	}

	for _, pair := range testPairs {
		path, err := g.FindShortestPath(pair[0], pair[1])
		if err != nil {
			fmt.Printf("FindShortestPath %s->%s error: %v\n", pair[0], pair[1], err)
		} else {
			fmt.Printf("Path %s->%s: ", pair[0], pair[1])
			for i, edge := range path.Edges {
				if i > 0 {
					fmt.Printf(" -> ")
				}
				fmt.Printf("%s(%v)", edge.To, edge.Rate)
			}
			fmt.Printf(" (total rate=%v)\n", path.Rate)
		}
	}
}
