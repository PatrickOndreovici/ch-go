package osm

// Profile defines routing characteristics and preferences for a profile.
type Profile struct {
	Name        string
	CarHighways map[string]bool
}

// CarProfile is the default profile for automobile routing.
var CarProfile = Profile{
	Name: "car",
	CarHighways: map[string]bool{
		"motorway":       true,
		"motorway_link":  true,
		"trunk":          true,
		"trunk_link":     true,
		"primary":        true,
		"primary_link":   true,
		"secondary":      true,
		"secondary_link": true,
		"tertiary":       true,
		"tertiary_link":  true,
		"unclassified":   true,
		"residential":    true,
		"living_street":  true,
		"road":           true,
	},
}

// IsRoutable checks if a highway type is supported by the profile.
func (p Profile) IsRoutable(highway string) bool {
	return p.CarHighways[highway]
}
