package graph

import (
	"math"
	"testing"
)

func TestHaversine(t *testing.T) {
	// Distance between Bucharest (44.4396, 26.0963) and Cluj-Napoca (46.7712, 23.6236)
	// is roughly 325 km.
	d := Haversine(44.4396, 26.0963, 46.7712, 23.6236)
	expectedMin := float32(322000.0)
	expectedMax := float32(324000.0)
	if d < expectedMin || d > expectedMax {
		t.Errorf("expected distance between Bucharest and Cluj-Napoca to be between %f and %f, got %f", expectedMin, expectedMax, d)
	}

	// Same point distance should be zero
	dZero := Haversine(44.4396, 26.0963, 44.4396, 26.0963)
	if math.Abs(float64(dZero)) > 1e-3 {
		t.Errorf("expected 0 for identical points, got %f", dZero)
	}
}
