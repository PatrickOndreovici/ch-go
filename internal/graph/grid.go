package graph

import (
	"math"
)

// GridCell stores the indices of nodes located within a grid partition.
type GridCell struct {
	NodeIndices []int32
}

// GridIndex organizes nodes into a 2D spatial grid for O(1) average-time lookups.
type GridIndex struct {
	nodes    []Node
	cellSize float32
	minLat   float32
	maxLat   float32
	minLon   float32
	maxLon   float32
	numCols  int
	numRows  int
	grid     [][]GridCell
}

// NewGridIndex builds a new GridIndex from a slice of nodes.
// cellSize is in degrees (e.g., 0.01 is ~1.1km).
func NewGridIndex(nodes []Node, cellSize float32) *GridIndex {
	if len(nodes) == 0 {
		return &GridIndex{nodes: nodes}
	}

	minLat, maxLat := nodes[0].Lat, nodes[0].Lat
	minLon, maxLon := nodes[0].Lon, nodes[0].Lon

	for _, n := range nodes {
		if n.Lat < minLat {
			minLat = n.Lat
		}
		if n.Lat > maxLat {
			maxLat = n.Lat
		}
		if n.Lon < minLon {
			minLon = n.Lon
		}
		if n.Lon > maxLon {
			maxLon = n.Lon
		}
	}

	numCols := int(math.Ceil(float64((maxLon-minLon)/cellSize))) + 1
	numRows := int(math.Ceil(float64((maxLat-minLat)/cellSize))) + 1

	grid := make([][]GridCell, numRows)
	for r := 0; r < numRows; r++ {
		grid[r] = make([]GridCell, numCols)
	}

	for i, n := range nodes {
		col := int((n.Lon - minLon) / cellSize)
		row := int((n.Lat - minLat) / cellSize)
		// Clamp to prevent out of bounds due to float precision
		if col < 0 {
			col = 0
		}
		if col >= numCols {
			col = numCols - 1
		}
		if row < 0 {
			row = 0
		}
		if row >= numRows {
			row = numRows - 1
		}
		grid[row][col].NodeIndices = append(grid[row][col].NodeIndices, int32(i))
	}

	return &GridIndex{
		nodes:    nodes,
		cellSize: cellSize,
		minLat:   minLat,
		maxLat:   maxLat,
		minLon:   minLon,
		maxLon:   maxLon,
		numCols:  numCols,
		numRows:  numRows,
		grid:     grid,
	}
}

// FindNearest searches the grid for the nearest node index to a lat/lon point.
// Returns the internal node index and its distance in meters.
func (gi *GridIndex) FindNearest(lat, lon float32) (int32, float32) {
	if len(gi.nodes) == 0 {
		return -1, -1
	}

	// Clamp target to bounds to find initial cell search center
	targetCol := int((lon - gi.minLon) / gi.cellSize)
	if targetCol < 0 {
		targetCol = 0
	}
	if targetCol >= gi.numCols {
		targetCol = gi.numCols - 1
	}

	targetRow := int((lat - gi.minLat) / gi.cellSize)
	if targetRow < 0 {
		targetRow = 0
	}
	if targetRow >= gi.numRows {
		targetRow = gi.numRows - 1
	}

	var bestNode int32 = -1
	var bestDist float32 = math.MaxFloat32

	// We search in concentric rings around (targetRow, targetCol)
	// 1 degree lat is ~111,000 meters. A safe lower bound for a degree in meters:
	const minMetersPerDegree = 110000.0
	metersPerCell := gi.cellSize * minMetersPerDegree

	for r := 0; ; r++ {
		// If the minimum possible distance to any cell in this ring is greater than bestDist,
		// we are guaranteed that no cell in this or subsequent outer rings can contain a closer node.
		if r > 0 {
			minPossibleDist := float32(r-1) * metersPerCell
			if minPossibleDist > bestDist {
				break
			}
		}

		cellsChecked := 0
		foundInRing := false

		// Check all cells in the square ring of radius r
		for dr := -r; dr <= r; dr++ {
			for dc := -r; dc <= r; dc++ {
				// Only inspect cells on the perimeter of the r-ring
				if abs(dr) == r || abs(dc) == r {
					row := targetRow + dr
					col := targetCol + dc

					if row >= 0 && row < gi.numRows && col >= 0 && col < gi.numCols {
						cellsChecked++
						cell := gi.grid[row][col]
						for _, idx := range cell.NodeIndices {
							foundInRing = true
							n := gi.nodes[idx]
							d := Haversine(lat, lon, n.Lat, n.Lon)
							if d < bestDist {
								bestDist = d
								bestNode = idx
							}
						}
					}
				}
			}
		}

		// If we've searched all possible cells in the grid, stop
		if cellsChecked == 0 && r > gi.numCols && r > gi.numRows {
			break
		}

		// If we haven't found any node yet, and we checked all cells in this ring (or skipped them),
		// we must continue expanding. But if we are way past bounds and found nothing, break.
		if bestNode != -1 && !foundInRing && float32(r)*metersPerCell > bestDist {
			break
		}
	}

	return bestNode, bestDist
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
