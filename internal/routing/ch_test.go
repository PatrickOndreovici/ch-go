package routing

import (
	"testing"

	"ch-go/internal/graph"
)

func TestContractionHierarchies(t *testing.T) {
	// A small synthetic graph:
	// 0 -> 1 (weight 10)
	// 1 -> 2 (weight 5)
	// 0 -> 2 (weight 20)
	// 2 -> 3 (weight 3)
	// 0 -> 3 (weight 25)
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: 1, Lat: 0, Lon: 0},
			{ID: 2, Lat: 1, Lon: 1},
			{ID: 3, Lat: 2, Lon: 2},
			{ID: 4, Lat: 3, Lon: 3},
		},
		Adj: [][]graph.Edge{
			{
				{To: 1, DistMeters: 10},
				{To: 2, DistMeters: 20},
				{To: 3, DistMeters: 25},
			},
			{
				{To: 2, DistMeters: 5},
			},
			{
				{To: 3, DistMeters: 3},
			},
			{},
		},
	}

	// 1. Run Preprocessing
	chG := Preprocess(g)

	// Verify ranks are valid and unique (0 to 3)
	ranksSeen := make(map[int32]bool)
	for _, rank := range chG.Ranks {
		if rank < 0 || rank >= 4 {
			t.Errorf("invalid rank: %d", rank)
		}
		ranksSeen[rank] = true
	}
	if len(ranksSeen) != 4 {
		t.Errorf("expected 4 unique ranks, got %d", len(ranksSeen))
	}

	// 2. Query path from 0 to 3 using CH
	chRouter := NewCHRouter(chG)
	chRes := chRouter.FindShortestPath(0, 3)

	if !chRes.Found {
		t.Fatalf("CH expected to find path")
	}

	// Expected path: 0 -> 1 -> 2 -> 3 (distance: 10 + 5 + 3 = 18)
	expectedDist := 18.0
	if chRes.DistanceMeters != expectedDist {
		t.Errorf("CH expected distance %f, got %f", expectedDist, chRes.DistanceMeters)
	}

	expectedPath := []int32{0, 1, 2, 3}
	if len(chRes.NodeIndices) != len(expectedPath) {
		t.Fatalf("CH expected path length %d, got %d", len(expectedPath), len(chRes.NodeIndices))
	}
	for i, v := range chRes.NodeIndices {
		if v != expectedPath[i] {
			t.Errorf("CH path at index %d: expected %d, got %d", i, expectedPath[i], v)
		}
	}

	// 3. Compare with DijkstraRouter
	dijRouter := NewDijkstraRouter(g)
	dijRes := dijRouter.FindShortestPath(0, 3)

	if !dijRes.Found {
		t.Fatalf("Dijkstra expected to find path")
	}

	if dijRes.DistanceMeters != chRes.DistanceMeters {
		t.Errorf("Distance mismatch: Dijkstra %f, CH %f", dijRes.DistanceMeters, chRes.DistanceMeters)
	}

	if len(dijRes.NodeIndices) != len(chRes.NodeIndices) {
		t.Fatalf("Path length mismatch: Dijkstra %d, CH %d", len(dijRes.NodeIndices), len(chRes.NodeIndices))
	}
	for i := range dijRes.NodeIndices {
		if dijRes.NodeIndices[i] != chRes.NodeIndices[i] {
			t.Errorf("Path mismatch at index %d: Dijkstra %d, CH %d", i, dijRes.NodeIndices[i], chRes.NodeIndices[i])
		}
	}
}
