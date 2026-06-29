package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"ch-go/internal/graph"
	"ch-go/internal/osm"
	"ch-go/internal/routing"
)

func main() {
	pbfPath := flag.String("pbf", "./data/romania.osm.pbf", "Path to OSM PBF file")
	startCoords := flag.String("start", "44.4396,26.0963", "Start coordinates as 'lat,lon' (default: Bucharest)")
	endCoords := flag.String("end", "46.7712,23.6236", "End coordinates as 'lat,lon' (default: Cluj-Napoca)")
	algo := flag.String("algo", "ch", "Routing algorithm: 'ch' or 'dijkstra'")
	flag.Parse()

	startLat, startLon, err := parseCoords(*startCoords)
	if err != nil {
		log.Fatalf("Invalid start coordinates: %v", err)
	}

	endLat, endLon, err := parseCoords(*endCoords)
	if err != nil {
		log.Fatalf("Invalid end coordinates: %v", err)
	}

	fmt.Printf("Loading OSM data from %s...\n", *pbfPath)

	start := time.Now()
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)

	rawNodes, rawEdges, err := osm.ScanOSM(*pbfPath, osm.CarProfile)
	if err != nil {
		log.Fatalf("Failed to scan OSM: %v", err)
	}
	scanDuration := time.Since(start)
	fmt.Printf("PBF Scan completed in %v\n", scanDuration)
	fmt.Printf("  Raw Nodes (routing intersections): %d\n", len(rawNodes))
	fmt.Printf("  Raw Edges: %d\n", len(rawEdges))

	buildStart := time.Now()
	g := graph.BuildGraph(rawNodes, rawEdges)
	buildDuration := time.Since(buildStart)
	fmt.Printf("Graph built in %v\n", buildDuration)

	// Count actual directed edges in Graph
	directedEdges := 0
	for _, edges := range g.Adj {
		directedEdges += len(edges)
	}
	fmt.Printf("  Graph Nodes: %d\n", len(g.Nodes))
	fmt.Printf("  Graph Directed Edges: %d\n", directedEdges)

	// Build Spatial Index (cellSize = 0.005 degrees, approx 500m)
	gridStart := time.Now()
	grid := graph.NewGridIndex(g.Nodes, 0.005)
	gridDuration := time.Since(gridStart)
	fmt.Printf("Spatial grid index built in %v\n", gridDuration)

	runtime.ReadMemStats(&m2)
	memUsedMiB := (m2.Alloc - m1.Alloc) / 1024 / 1024
	fmt.Printf("Memory allocated for graph: %d MiB\n", memUsedMiB)

	// Find nearest routing nodes for the query coordinates
	startNodeIdx, startDist := grid.FindNearest(startLat, startLon)
	endNodeIdx, endDist := grid.FindNearest(endLat, endLon)

	if startNodeIdx == -1 {
		log.Fatalf("Could not find a routing node near start coordinates")
	}
	if endNodeIdx == -1 {
		log.Fatalf("Could not find a routing node near end coordinates")
	}

	var router routing.Router

	if *algo == "dijkstra" {
		router = routing.NewDijkstraRouter(g)
	} else if *algo == "ch" {
		// Run CH preprocessing
		chG := routing.Preprocess(g)
		router = routing.NewCHRouter(chG)
	} else {
		log.Fatalf("Unknown algorithm: %s. Supported values: 'ch', 'dijkstra'", *algo)
	}

	fmt.Printf("\nRouting Query (Using %s):\n", *algo)
	fmt.Printf("  Start: %f, %f (nearest node index %d, distance %.2fm)\n", startLat, startLon, startNodeIdx, startDist)
	fmt.Printf("  End:   %f, %f (nearest node index %d, distance %.2fm)\n", endLat, endLon, endNodeIdx, endDist)

	routeStart := time.Now()
	res := router.FindShortestPath(startNodeIdx, endNodeIdx)
	routeDuration := time.Since(routeStart)

	if !res.Found {
		fmt.Println("No path found between the selected coordinates.")
		return
	}

	fmt.Printf("\nPath Found!\n")
	fmt.Printf("  Nodes in path: %d\n", len(res.NodeIndices))
	fmt.Printf("  Distance:      %.2f km\n", res.DistanceMeters/1000.0)
	fmt.Printf("  Query Time:    %v\n", routeDuration)
}

func parseCoords(s string) (float32, float32, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected format 'lat,lon'")
	}
	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 32)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid latitude: %v", err)
	}
	lon, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 32)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid longitude: %v", err)
	}
	return float32(lat), float32(lon), nil
}
