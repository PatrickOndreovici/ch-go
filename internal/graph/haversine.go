package graph

import "math"

const earthRadius = 6371000.0 // Earth's radius in meters

// Haversine calculates the great-circle distance between two coordinates in meters.
func Haversine(lat1, lon1, lat2, lon2 float32) float32 {
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0

	a := math.Sin(float64(dLat/2))*math.Sin(float64(dLat/2)) +
		math.Cos(float64(lat1Rad))*math.Cos(float64(lat2Rad))*
			math.Sin(float64(dLon/2))*math.Sin(float64(dLon/2))

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return float32(earthRadius * c)
}
