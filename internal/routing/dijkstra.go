package routing

import (
	"container/heap"
	"math"

	"ch-go/internal/graph"
)

// item represents a node and its tentative distance in the priority queue.
type item struct {
	node  int32
	dist  float32
	index int
}

type priorityQueue []*item

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].dist < pq[j].dist }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x interface{}) {
	n := len(*pq)
	it := x.(*item)
	it.index = n
	*pq = append(*pq, it)
}
func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	it := old[n-1]
	old[n-1] = nil
	it.index = -1
	*pq = old[0 : n-1]
	return it
}

// DijkstraRouter implements the Router interface using standard Dijkstra.
type DijkstraRouter struct {
	g *graph.Graph
}

// NewDijkstraRouter creates a new DijkstraRouter.
func NewDijkstraRouter(g *graph.Graph) *DijkstraRouter {
	return &DijkstraRouter{g: g}
}

// FindShortestPath computes the shortest path between startNode and endNode indices using Dijkstra's algorithm.
func (r *DijkstraRouter) FindShortestPath(startNode, endNode int32) PathResult {
	g := r.g
	if startNode < 0 || startNode >= int32(len(g.Nodes)) ||
		endNode < 0 || endNode >= int32(len(g.Nodes)) {
		return PathResult{Found: false}
	}

	if startNode == endNode {
		return PathResult{
			NodeIndices:    []int32{startNode},
			DistanceMeters: 0,
			Found:          true,
		}
	}

	n := len(g.Nodes)
	dist := make([]float32, n)
	for i := range dist {
		dist[i] = math.MaxFloat32
	}
	parent := make([]int32, n)
	for i := range parent {
		parent[i] = -1
	}

	dist[startNode] = 0

	pq := make(priorityQueue, 0)
	heap.Init(&pq)
	heap.Push(&pq, &item{node: startNode, dist: 0})

	for pq.Len() > 0 {
		curr := heap.Pop(&pq).(*item)
		u := curr.node
		d := curr.dist

		if u == endNode {
			break
		}

		if d > dist[u] {
			continue
		}

		for _, edge := range g.Adj[u] {
			v := edge.To
			alt := dist[u] + edge.DistMeters
			if alt < dist[v] {
				dist[v] = alt
				parent[v] = u
				heap.Push(&pq, &item{node: v, dist: alt})
			}
		}
	}

	if dist[endNode] == math.MaxFloat32 {
		return PathResult{Found: false}
	}

	// Reconstruct path
	var path []int32
	for curr := endNode; curr != -1; curr = parent[curr] {
		path = append(path, curr)
	}

	// Reverse path
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return PathResult{
		NodeIndices:    path,
		DistanceMeters: float64(dist[endNode]),
		Found:          true,
	}
}
