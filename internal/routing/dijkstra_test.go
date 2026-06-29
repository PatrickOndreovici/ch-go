package routing

import (
	"testing"

	"ch-go/internal/graph"
)

func TestDijkstra(t *testing.T) {
	// A small synthetic graph:
	// 0 -> 1 (weight 10)
	// 1 -> 2 (weight 5)
	// 0 -> 2 (weight 20)
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: 101, Lat: 0, Lon: 0},
			{ID: 102, Lat: 1, Lon: 1},
			{ID: 103, Lat: 2, Lon: 2},
		},
		Adj: [][]graph.Edge{
			{
				{To: 1, DistMeters: 10},
				{To: 2, DistMeters: 20},
			},
			{
				{To: 2, DistMeters: 5},
			},
			{},
		},
	}

	router := NewDijkstraRouter(g)
	res := router.FindShortestPath(0, 2)
	if !res.Found {
		t.Fatalf("expected a path to be found")
	}

	if res.DistanceMeters != 15.0 {
		t.Errorf("expected path distance 15.0, got %f", res.DistanceMeters)
	}

	expectedIndices := []int32{0, 1, 2}
	if len(res.NodeIndices) != len(expectedIndices) {
		t.Fatalf("expected path nodes count %d, got %d", len(expectedIndices), len(res.NodeIndices))
	}
	for i, v := range res.NodeIndices {
		if v != expectedIndices[i] {
			t.Errorf("at index %d: expected %d, got %d", i, expectedIndices[i], v)
		}
	}
}
