// Package drill holds the standard practice search. Every person in it is
// invented, and its places are ordinary ones around a made-up home.
package drill

import (
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
)

// Places a caller can name during the drill.
const (
	Home    domain.LandmarkID = "home"
	Bakery  domain.LandmarkID = "bakery"
	Park    domain.LandmarkID = "park_gate"
	Library domain.LandmarkID = "library"
	Station domain.LandmarkID = "station"
	School  domain.LandmarkID = "school"
	Church  domain.LandmarkID = "church"
)

const (
	missingFor      = 20 * time.Minute
	metersPerDegree = 111_195 // of latitude
	longitudeRatio  = 0.777   // at 39 degrees north
)

var home = domain.Point{Latitude: 39.0300, Longitude: -94.5800}

// Offset returns the point this far north and east of the drill's home.
func Offset(northMeters, eastMeters float64) domain.Point {
	return domain.Point{
		Latitude:  home.Latitude + northMeters/metersPerDegree,
		Longitude: home.Longitude + eastMeters/(metersPerDegree*longitudeRatio),
	}
}

// Walter returns the practice search as it looks at the given time.
func Walter(now time.Time) domain.Search {
	return domain.Search{
		Subject:     domain.Subject{Name: "Walter", Appearance: "a blue cardigan and white hair"},
		LastTrusted: domain.Observation{Point: home, Place: "his home", At: now.Add(-missingFor)},
		Landmarks: []domain.Landmark{
			{ID: Home, Name: "Walter's home", Point: home},
			{ID: Bakery, Name: "the bakery", Point: Offset(450, 60)},
			{ID: Park, Name: "the park gate", Point: Offset(700, 150)},
			{ID: Library, Name: "the library", Point: Offset(450, 200)},
			{ID: Station, Name: "the train station", Point: Offset(-600, -300)},
			{ID: School, Name: "the school", Point: Offset(200, -550)},
			{ID: Church, Name: "the church", Point: Offset(-250, 420)},
		},
		IsDrill:   true,
		StartedAt: now,
	}
}
