package osm

import (
	"context"
	"fmt"
	"os"
	"time"

	"ch-go/internal/graph"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"
)

// Coordinate represents a simple float32 latitude/longitude.
type Coordinate struct {
	Lat float32
	Lon float32
}

// ScanOSM scans the PBF file in two passes to construct raw nodes and edges.
func ScanOSM(filePath string, profile Profile) ([]graph.RawNode, []graph.RawEdge, error) {
	// PASS 1: Count referenced nodes in routable ways and identify routing nodes
	f, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}

	// Track how many ways reference each node ID
	// 0 = unseen, 1 = seen once, 2 = seen 2+ times
	refCounts := make(map[int64]uint8)
	// Track nodes that are endpoints (endpoints are always routing nodes)
	endpoints := make(map[int64]bool)

	ctx := context.Background()
	startTime := time.Now()
	scanner := osmpbf.New(ctx, f, 10)
	for scanner.Scan() {
		obj := scanner.Object()
		way, ok := obj.(*osm.Way)
		if !ok || !IsRoutableWay(way, profile) {
			continue
		}
		nodes := way.Nodes
		if len(nodes) == 0 {
			continue
		}
		endpoints[int64(nodes[0].ID)] = true
		endpoints[int64(nodes[len(nodes)-1].ID)] = true
		for _, n := range nodes {
			id := int64(n.ID)
			c := refCounts[id]
			if c < 2 {
				refCounts[id] = c + 1
			}
		}
	}
	if err := scanner.Err(); err != nil {
		scanner.Close()
		f.Close()
		return nil, nil, err
	}
	scanner.Close()
	f.Close()

	endTime := time.Now()

	fmt.Println("Time to parse pbf file: ", endTime.Sub(startTime))

	// Identify routing nodes
	routingNodesSet := make(map[int64]bool)
	for id, count := range refCounts {
		if count >= 2 || endpoints[id] {
			routingNodesSet[id] = true
		}
	}
	endpoints = nil // free memory

	// PASS 2: Store coordinates of referenced nodes and build edges
	f, err = os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	scanner2 := osmpbf.New(ctx, f, 3)
	defer scanner2.Close()

	nodeCoords := make(map[int64]Coordinate, len(refCounts))
	var rawEdges []graph.RawEdge

	for scanner2.Scan() {
		obj := scanner2.Object()
		switch o := obj.(type) {
		case *osm.Node:
			id := int64(o.ID)
			if _, exists := refCounts[id]; exists {
				nodeCoords[id] = Coordinate{
					Lat: float32(o.Lat),
					Lon: float32(o.Lon),
				}
			}
		case *osm.Way:
			if !IsRoutableWay(o, profile) {
				continue
			}
			nodes := o.Nodes
			if len(nodes) < 2 {
				continue
			}

			oneWay := IsOneWay(o)
			segStart := 0

			for i := 1; i < len(nodes); i++ {
				id := int64(nodes[i].ID)
				if routingNodesSet[id] {
					// Segment between way.Nodes[segStart] and way.Nodes[i]
					// Sum haversine distance along the polyline path
					var dist float32
					valid := true
					for j := segStart; j < i; j++ {
						c1, ok1 := nodeCoords[int64(nodes[j].ID)]
						c2, ok2 := nodeCoords[int64(nodes[j+1].ID)]
						if !ok1 || !ok2 {
							valid = false
							break
						}
						dist += graph.Haversine(c1.Lat, c1.Lon, c2.Lat, c2.Lon)
					}

					if valid {
						fromID := int64(nodes[segStart].ID)
						toID := id
						rawEdges = append(rawEdges, graph.RawEdge{
							From:       fromID,
							To:         toID,
							DistMeters: dist,
							OneWay:     oneWay,
						})
					}
					segStart = i
				}
			}
		}
	}

	if err := scanner2.Err(); err != nil {
		return nil, nil, err
	}

	// Prepare list of raw routing nodes to return
	var rawNodes []graph.RawNode
	for id := range routingNodesSet {
		c, exists := nodeCoords[id]
		if exists {
			rawNodes = append(rawNodes, graph.RawNode{
				ID:  id,
				Lat: c.Lat,
				Lon: c.Lon,
			})
		}
	}

	return rawNodes, rawEdges, nil
}
