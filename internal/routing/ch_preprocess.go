package routing

import (
	"container/heap"
	"fmt"
	"math"
	"time"

	"ch-go/internal/graph"
)

// heapNode represents a node and its priority score in the importance heap.
type heapNode struct {
	node       int32
	importance int32
}

type importanceHeap []heapNode

func (h importanceHeap) Len() int            { return len(h) }
func (h importanceHeap) Less(i, j int) bool  { return h[i].importance < h[j].importance }
func (h importanceHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *importanceHeap) Push(x interface{}) { *h = append(*h, x.(heapNode)) }
func (h *importanceHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type contractor struct {
	numNodes   int
	nodeRanks  []int32 // nodeIndex -> rank
	contracted []bool  // nodeIndex -> isContracted

	// Dynamic adjacency lists containing shortcuts added during contraction
	adj       [][]CHEdge      // outgoing edges
	inAdj     [][]CHEdge      // incoming edges
	shortcuts map[int64]int32 // (from << 32) | to -> bypassedNode index
}

// Preprocess runs the contraction hierarchies algorithm on the graph and returns a CHGraph.
func Preprocess(g *graph.Graph) *CHGraph {
	fmt.Println("Initializing Contraction Hierarchies Preprocessing...")
	startTime := time.Now()

	numNodes := len(g.Nodes)
	c := &contractor{
		numNodes:   numNodes,
		nodeRanks:  make([]int32, numNodes),
		contracted: make([]bool, numNodes),
		adj:        make([][]CHEdge, numNodes),
		inAdj:      make([][]CHEdge, numNodes),
		shortcuts:  make(map[int64]int32),
	}

	// Copy original graph edges into contractor structure
	for u := 0; u < numNodes; u++ {
		c.nodeRanks[u] = -1
		for _, edge := range g.Adj[u] {
			v := edge.To
			c.adj[u] = append(c.adj[u], CHEdge{To: v, DistMeters: edge.DistMeters, BypassedNode: -1})
			c.inAdj[v] = append(c.inAdj[v], CHEdge{To: int32(u), DistMeters: edge.DistMeters, BypassedNode: -1})
		}
	}

	// Build the initial importance priority queue
	h := make(importanceHeap, 0, numNodes)
	heap.Init(&h)
	for i := 0; i < numNodes; i++ {
		imp := c.calculateImportance(int32(i))
		heap.Push(&h, heapNode{node: int32(i), importance: imp})
	}

	fmt.Printf("Initial importance heap built in %v. Starting node contraction...\n", time.Since(startTime))

	// Contraction loop
	rank := int32(0)
	lastLog := time.Now()

	for h.Len() > 0 {
		hn := heap.Pop(&h).(heapNode)
		u := hn.node

		// Lazy update: check if the popped node's current importance is still the lowest
		currentImportance := c.calculateImportance(u)
		if h.Len() > 0 && currentImportance > h[0].importance {
			// Re-insert with the new importance and try again
			heap.Push(&h, heapNode{node: u, importance: currentImportance})
			continue
		}

		// Contract node u
		c.contractNode(u, rank)
		rank++

		if rank%20000 == 0 || rank == int32(numNodes) {
			now := time.Now()
			fmt.Printf("  Contracted %d/%d nodes (%.1f%%) | Rate: %.0f nodes/sec\n",
				rank, numNodes, float64(rank)/float64(numNodes)*100.0,
				20000.0/now.Sub(lastLog).Seconds())
			lastLog = now
		}
	}

	fmt.Printf("Contraction finished in %v. Building final CH search graph...\n", time.Since(startTime))

	// Build the final forward-upward and backward-upward graphs
	forwardAdj := make([][]CHEdge, numNodes)
	backwardAdj := make([][]CHEdge, numNodes)

	for u := 0; u < numNodes; u++ {
		uRank := c.nodeRanks[u]
		for _, edge := range c.adj[u] {
			v := edge.To
			vRank := c.nodeRanks[v]
			if uRank < vRank {
				forwardAdj[u] = append(forwardAdj[u], edge)
			}
			if uRank > vRank {
				backwardAdj[v] = append(backwardAdj[v], CHEdge{
					To:           int32(u),
					DistMeters:   edge.DistMeters,
					BypassedNode: edge.BypassedNode,
				})
			}
		}
	}

	return &CHGraph{
		Nodes:       g.Nodes,
		Ranks:       c.nodeRanks,
		ForwardAdj:  forwardAdj,
		BackwardAdj: backwardAdj,
		Shortcuts:   c.shortcuts,
	}
}

func (c *contractor) contractNode(v int32, rank int32) {
	c.contracted[v] = true
	c.nodeRanks[v] = rank

	// Find uncontracted incoming and outgoing neighbors of v
	var inNeighbors []CHEdge
	for _, edge := range c.inAdj[v] {
		if !c.contracted[edge.To] {
			inNeighbors = append(inNeighbors, edge)
		}
	}

	var outNeighbors []CHEdge
	for _, edge := range c.adj[v] {
		if !c.contracted[edge.To] {
			outNeighbors = append(outNeighbors, edge)
		}
	}

	// For each incoming neighbor u and outgoing neighbor w, see if u -> v -> w is the unique shortest path
	for _, inEdge := range inNeighbors {
		u := inEdge.To
		for _, outEdge := range outNeighbors {
			w := outEdge.To
			if u == w {
				continue
			}

			limit := inEdge.DistMeters + outEdge.DistMeters
			witnessDist := c.witnessSearch(u, w, v, limit)

			// If no witness is found (meaning path through v is the only/shortest path), add a shortcut
			if witnessDist > limit {
				c.addEdge(u, w, limit, v)
			}
		}
	}
}

// witnessSearch runs a localized Dijkstra from u to w bypassing v to see if a shorter/equal path exists.
func (c *contractor) witnessSearch(u, w, v int32, limit float32) float32 {
	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	dist := make(map[int32]float32)
	dist[u] = 0
	heap.Push(&pq, &item{node: u, dist: 0})

	settledCount := 0

	for pq.Len() > 0 {
		curr := heap.Pop(&pq).(*item)
		currNode := curr.node
		currDist := curr.dist

		if currNode == w {
			return currDist
		}

		if currDist > dist[currNode] {
			continue
		}

		// Cap the witness search space for performance
		if settledCount > 100 {
			break
		}
		settledCount++

		for _, edge := range c.adj[currNode] {
			target := edge.To
			// Skip the node being contracted, and any already contracted node (except target w itself)
			if target == v || (c.contracted[target] && target != w) {
				continue
			}

			alt := currDist + edge.DistMeters
			if alt > limit {
				continue
			}

			if existingDist, ok := dist[target]; !ok || alt < existingDist {
				dist[target] = alt
				heap.Push(&pq, &item{node: target, dist: alt})
			}
		}
	}

	if d, ok := dist[w]; ok {
		return d
	}
	return math.MaxFloat32
}

func (c *contractor) calculateImportance(v int32) int32 {
	var inNeighbors []CHEdge
	for _, edge := range c.inAdj[v] {
		if !c.contracted[edge.To] {
			inNeighbors = append(inNeighbors, edge)
		}
	}

	var outNeighbors []CHEdge
	for _, edge := range c.adj[v] {
		if !c.contracted[edge.To] {
			outNeighbors = append(outNeighbors, edge)
		}
	}

	shortcutsNeeded := 0
	for _, inEdge := range inNeighbors {
		u := inEdge.To
		for _, outEdge := range outNeighbors {
			w := outEdge.To
			if u == w {
				continue
			}

			limit := inEdge.DistMeters + outEdge.DistMeters
			witnessDist := c.witnessSearch(u, w, v, limit)
			if witnessDist > limit {
				shortcutsNeeded++
			}
		}
	}

	edgeDifference := shortcutsNeeded - (len(inNeighbors) + len(outNeighbors))

	// Dispersal heuristic: count contracted neighbors
	contractedNeighbors := 0
	seen := make(map[int32]bool)
	for _, edge := range c.inAdj[v] {
		n := edge.To
		if !seen[n] {
			seen[n] = true
			if c.contracted[n] {
				contractedNeighbors++
			}
		}
	}
	for _, edge := range c.adj[v] {
		n := edge.To
		if !seen[n] {
			seen[n] = true
			if c.contracted[n] {
				contractedNeighbors++
			}
		}
	}

	return int32(edgeDifference) + int32(contractedNeighbors)
}

func (c *contractor) addEdge(from, to int32, dist float32, bypassed int32) {
	// If the edge already exists, update it if the new one is shorter
	for i, edge := range c.adj[from] {
		if edge.To == to {
			if dist < edge.DistMeters {
				c.adj[from][i].DistMeters = dist
				c.adj[from][i].BypassedNode = bypassed

				for j, inEdge := range c.inAdj[to] {
					if inEdge.To == from {
						c.inAdj[to][j].DistMeters = dist
						c.inAdj[to][j].BypassedNode = bypassed
						break
					}
				}
				if bypassed != -1 {
					key := (int64(from) << 32) | int64(to)
					c.shortcuts[key] = bypassed
				}
			}
			return
		}
	}

	// Append new edge
	c.adj[from] = append(c.adj[from], CHEdge{To: to, DistMeters: dist, BypassedNode: bypassed})
	c.inAdj[to] = append(c.inAdj[to], CHEdge{To: from, DistMeters: dist, BypassedNode: bypassed})
	if bypassed != -1 {
		key := (int64(from) << 32) | int64(to)
		c.shortcuts[key] = bypassed
	}
}
