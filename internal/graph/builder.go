package graph

// BuildGraph takes raw nodes and raw edges from OSM,
// maps OSM node IDs to sequential 0-indexed internal node IDs,
// and constructs the Graph adjacency lists.
func BuildGraph(rawNodes []RawNode, rawEdges []RawEdge) *Graph {
	nodes := make([]Node, len(rawNodes))
	osmToInternal := make(map[int64]int32, len(rawNodes))

	for i, rn := range rawNodes {
		nodes[i] = Node{
			ID:  rn.ID,
			Lat: rn.Lat,
			Lon: rn.Lon,
		}
		osmToInternal[rn.ID] = int32(i)
	}

	// Adjacency lists
	adj := make([][]Edge, len(rawNodes))

	// Group and deduplicate edges by keeping the shortest one.
	type edgeKey struct {
		from int32
		to   int32
	}
	minDistances := make(map[edgeKey]float32)

	addEdge := func(fromID, toID int64, dist float32) {
		fromIdx, ok1 := osmToInternal[fromID]
		toIdx, ok2 := osmToInternal[toID]
		if ok1 && ok2 && fromIdx != toIdx {
			key := edgeKey{fromIdx, toIdx}
			if existingDist, exists := minDistances[key]; !exists || dist < existingDist {
				minDistances[key] = dist
			}
		}
	}

	for _, re := range rawEdges {
		addEdge(re.From, re.To, re.DistMeters)
		if !re.OneWay {
			addEdge(re.To, re.From, re.DistMeters)
		}
	}

	// Populate adjacency list
	for key, dist := range minDistances {
		adj[key.from] = append(adj[key.from], Edge{
			To:         key.to,
			DistMeters: dist,
		})
	}

	return &Graph{
		Nodes: nodes,
		Adj:   adj,
	}
}
