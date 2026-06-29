package routing

import (
	"container/heap"
	"math"
)

// CHRouter implements the Router interface using Contraction Hierarchies.
type CHRouter struct {
	graph *CHGraph
}

// NewCHRouter creates a new CHRouter.
func NewCHRouter(g *CHGraph) *CHRouter {
	return &CHRouter{graph: g}
}

// FindShortestPath computes the shortest path between startNode and endNode indices using CH.
func (r *CHRouter) FindShortestPath(startNode, endNode int32) PathResult {
	if startNode < 0 || startNode >= int32(len(r.graph.Nodes)) ||
		endNode < 0 || endNode >= int32(len(r.graph.Nodes)) {
		return PathResult{Found: false}
	}

	if startNode == endNode {
		return PathResult{
			NodeIndices:    []int32{startNode},
			DistanceMeters: 0,
			Found:          true,
		}
	}

	n := len(r.graph.Nodes)
	forwardDist := make([]float32, n)
	backwardDist := make([]float32, n)
	for i := 0; i < n; i++ {
		forwardDist[i] = math.MaxFloat32
		backwardDist[i] = math.MaxFloat32
	}

	forwardParent := make([]int32, n)
	backwardParent := make([]int32, n)
	for i := 0; i < n; i++ {
		forwardParent[i] = -1
		backwardParent[i] = -1
	}

	forwardDist[startNode] = 0
	backwardDist[endNode] = 0

	forwardPQ := make(priorityQueue, 0)
	backwardPQ := make(priorityQueue, 0)
	heap.Init(&forwardPQ)
	heap.Init(&backwardPQ)

	heap.Push(&forwardPQ, &item{node: startNode, dist: 0})
	heap.Push(&backwardPQ, &item{node: endNode, dist: 0})

	var bestNode int32 = -1
	var bestDist float32 = math.MaxFloat32

	for forwardPQ.Len() > 0 || backwardPQ.Len() > 0 {
		// Forward Search Step (only traversing edges to higher-ranked nodes)
		if forwardPQ.Len() > 0 {
			curr := heap.Pop(&forwardPQ).(*item)
			u := curr.node
			d := curr.dist

			if d <= forwardDist[u] {
				if backwardDist[u] != math.MaxFloat32 {
					if d+backwardDist[u] < bestDist {
						bestDist = d + backwardDist[u]
						bestNode = u
					}
				}

				for _, edge := range r.graph.ForwardAdj[u] {
					v := edge.To
					alt := d + edge.DistMeters
					if alt < forwardDist[v] {
						forwardDist[v] = alt
						forwardParent[v] = u
						heap.Push(&forwardPQ, &item{node: v, dist: alt})
					}
				}
			}
		}

		// Backward Search Step (only traversing incoming edges from higher-ranked nodes)
		if backwardPQ.Len() > 0 {
			curr := heap.Pop(&backwardPQ).(*item)
			u := curr.node
			d := curr.dist

			if d <= backwardDist[u] {
				if forwardDist[u] != math.MaxFloat32 {
					if d+forwardDist[u] < bestDist {
						bestDist = d + forwardDist[u]
						bestNode = u
					}
				}

				for _, edge := range r.graph.BackwardAdj[u] {
					v := edge.To
					alt := d + edge.DistMeters
					if alt < backwardDist[v] {
						backwardDist[v] = alt
						backwardParent[v] = u
						heap.Push(&backwardPQ, &item{node: v, dist: alt})
					}
				}
			}
		}

		// Early stopping: if the sum of minimum distances in the queues is >= bestDist, we can stop
		var minForward float32 = math.MaxFloat32
		if forwardPQ.Len() > 0 {
			minForward = forwardPQ[0].dist
		}
		var minBackward float32 = math.MaxFloat32
		if backwardPQ.Len() > 0 {
			minBackward = backwardPQ[0].dist
		}
		if minForward != math.MaxFloat32 && minBackward != math.MaxFloat32 {
			if minForward+minBackward >= bestDist {
				break
			}
		}
	}

	if bestNode == -1 {
		return PathResult{Found: false}
	}

	// Reconstruct the forward sequence: [startNode, ..., bestNode]
	var forwardSeq []int32
	curr := bestNode
	for curr != -1 {
		forwardSeq = append(forwardSeq, curr)
		curr = forwardParent[curr]
	}
	// Reverse forwardSeq to go from start to bestNode
	for i, j := 0, len(forwardSeq)-1; i < j; i, j = i+1, j-1 {
		forwardSeq[i], forwardSeq[j] = forwardSeq[j], forwardSeq[i]
	}

	// Reconstruct the backward sequence: [bestNode, ..., endNode]
	var backwardSeq []int32
	curr = bestNode
	for curr != -1 {
		backwardSeq = append(backwardSeq, curr)
		curr = backwardParent[curr]
	}

	// Combine to build the macro path (containing shortcuts)
	macroPath := make([]int32, 0, len(forwardSeq)+len(backwardSeq)-1)
	macroPath = append(macroPath, forwardSeq...)
	// Skip the meeting node (first of backwardSeq) to avoid duplication
	macroPath = append(macroPath, backwardSeq[1:]...)

	// Unpack shortcuts to construct the final path
	unpackedPath := []int32{macroPath[0]}
	for i := 0; i < len(macroPath)-1; i++ {
		r.unpackShortcut(macroPath[i], macroPath[i+1], &unpackedPath)
	}

	return PathResult{
		NodeIndices:    unpackedPath,
		DistanceMeters: float64(bestDist),
		Found:          true,
	}
}

// unpackShortcut recursively unpacks a shortcut edge from -> to and appends original nodes to path.
func (r *CHRouter) unpackShortcut(from, to int32, path *[]int32) {
	key := (int64(from) << 32) | int64(to)
	bypassed, exists := r.graph.Shortcuts[key]
	if !exists || bypassed == -1 {
		// Base case: original direct edge. Append the target node.
		*path = append(*path, to)
		return
	}

	// Recursive case: unpack the two halves of the shortcut
	r.unpackShortcut(from, bypassed, path)
	r.unpackShortcut(bypassed, to, path)
}
