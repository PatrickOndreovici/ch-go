package routing

// Router defines a common interface for pathfinding algorithms.
type Router interface {
	FindShortestPath(startNode, endNode int32) PathResult
}
