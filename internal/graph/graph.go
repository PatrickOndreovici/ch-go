package graph

// Node represents a routing node in the graph.
type Node struct {
	ID  int64   // OSM Node ID
	Lat float32
	Lon float32
}

// Edge represents a directed, weighted connection between nodes.
type Edge struct {
	To         int32   // Internal index of the target node
	DistMeters float32 // Weight (distance in meters)
}

// Graph is the adjacency list representation of the routing network.
type Graph struct {
	Nodes []Node
	Adj   [][]Edge
}

// RawNode represents an OSM node before index mapping.
type RawNode struct {
	ID  int64
	Lat float32
	Lon float32
}

// RawEdge represents a connection between two OSM node IDs.
type RawEdge struct {
	From       int64
	To         int64
	DistMeters float32
	OneWay     bool
}

