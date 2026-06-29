package osm

import "github.com/paulmach/osm"

// IsRoutableWay checks if a way is routable under a specific profile.
func IsRoutableWay(w *osm.Way, p Profile) bool {
	hw := w.Tags.Find("highway")
	if !p.IsRoutable(hw) {
		return false
	}
	if w.Tags.Find("access") == "no" {
		return false
	}
	return true
}

// IsOneWay checks if a way is configured as a one-way street.
func IsOneWay(w *osm.Way) bool {
	ow := w.Tags.Find("oneway")
	hw := w.Tags.Find("highway")
	return ow == "yes" || ow == "1" || ow == "true" ||
		hw == "motorway" || hw == "motorway_link"
}
