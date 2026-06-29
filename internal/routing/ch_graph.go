package routing

import "ch-go/internal/graph"

// CHEdge represents a directed edge in the Contraction Hierarchy.
type CHEdge struct {
	To           int32
	DistMeters   float32
	BypassedNode int32 // The node index bypassed by this shortcut, or -1 if original edge
}

// CHGraph represents the preprocessed graph optimized for Contraction Hierarchies routing.
type CHGraph struct {
	Nodes       []graph.Node
	Ranks       []int32         // Node Index -> Rank (0 to N-1)
	ForwardAdj  [][]CHEdge      // Forward upward adjacency list: only edges to higher ranks
	BackwardAdj [][]CHEdge      // Backward upward adjacency list: only incoming edges from higher ranks
	Shortcuts   map[int64]int32 // (from << 32) | to -> bypassedNode index
}
