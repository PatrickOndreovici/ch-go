package graph

import (
	"testing"
)

func TestGridIndex(t *testing.T) {
	nodes := []Node{
		{ID: 1, Lat: 44.4396, Lon: 26.0963}, // Node 0: Bucharest
		{ID: 2, Lat: 46.7712, Lon: 23.6236}, // Node 1: Cluj
		{ID: 3, Lat: 45.6427, Lon: 25.5887}, // Node 2: Brasov
	}

	// Cell size of 0.1 degrees
	index := NewGridIndex(nodes, 0.1)

	// Querying near Cluj (46.77, 23.62) should return Node 1
	n1, d1 := index.FindNearest(46.7700, 23.6200)
	if n1 != 1 {
		t.Errorf("expected node 1 (Cluj), got %d", n1)
	}
	if d1 > 1000 {
		t.Errorf("expected distance < 1000 meters, got %f", d1)
	}

	// Querying near Brasov (45.64, 25.59) should return Node 2
	n2, _ := index.FindNearest(45.6500, 25.6000)
	if n2 != 2 {
		t.Errorf("expected node 2 (Brasov), got %d", n2)
	}
}
