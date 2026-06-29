package routing

// PathResult contains the details of a solved routing query.
type PathResult struct {
	NodeIndices    []int32   // List of internal node indices in order of traversal
	DistanceMeters float64   // Total distance of the path in meters
	Found          bool      // True if a path was found
}
