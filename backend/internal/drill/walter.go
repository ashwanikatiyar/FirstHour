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

// Relative is the name of Walter's daughter.
const Relative = "Grace"

const (
	missingFor      = 20 * time.Minute
	metersPerDegree = 111_195 // of latitude
	longitudeRatio  = 0.777   // at 39 degrees north
)

var home = domain.Point{Latitude: 39.0300, Longitude: -94.5800}

// Where each place is, far enough apart that they stay readable on a map.
var (
	BakeryAt  = Offset(520, -200)
	ParkAt    = Offset(700, 150)
	LibraryAt = Offset(330, 400)
	StationAt = Offset(-600, -300)
	SchoolAt  = Offset(120, -600)
	ChurchAt  = Offset(-300, 450)
)

// Offset returns the point this far north and east of the drill's home.
func Offset(northMeters, eastMeters float64) domain.Point {
	return domain.Point{
		Latitude:  home.Latitude + northMeters/metersPerDegree,
		Longitude: home.Longitude + eastMeters/(metersPerDegree*longitudeRatio),
	}
}

// in gives a place its names in the other languages the agent speaks.
func in(spanish, hindi string) map[domain.Language]string {
	return map[domain.Language]string{domain.Spanish: spanish, domain.Hindi: hindi}
}

// Walter returns the practice search as it looks at the given time.
func Walter(now time.Time) domain.Search {
	return domain.Search{
		Subject: domain.Subject{
			Name: "Walter", Appearance: "a blue cardigan and white hair",
			Calming: "He was a mail carrier for forty years, so ask him about his route.",
			Translations: map[domain.Language]domain.Subject{
				domain.Spanish: {
					Name: "Walter", Appearance: "un suéter azul y tiene el pelo blanco",
					Calming: "Fue cartero durante cuarenta años, así que pregúntele por su ruta.",
				},
				domain.Hindi: {
					Name: "वॉल्टर", Appearance: "नीला कार्डिगन और सफ़ेद बाल",
					Calming: "वे चालीस साल तक डाकिया थे, इसलिए उनसे उनके रास्ते के बारे में पूछिए।",
				},
			},
		},
		LastTrusted: domain.Observation{Point: home, Place: "his home", At: now.Add(-missingFor)},
		Landmarks: []domain.Landmark{
			{ID: Home, Name: "Walter's home", Point: home, Translations: in("la casa de Walter", "वॉल्टर का घर")},
			{ID: Bakery, Name: "the bakery", Point: BakeryAt, Translations: in("la panadería", "बेकरी")},
			{ID: Park, Name: "the park gate", Point: ParkAt, Translations: in("la puerta del parque", "पार्क का गेट")},
			{ID: Library, Name: "the library", Point: LibraryAt, Usual: true, Translations: in("la biblioteca", "पुस्तकालय")},
			{ID: Station, Name: "the train station", Point: StationAt, Usual: true, Translations: in("la estación de tren", "रेलवे स्टेशन")},
			{ID: School, Name: "the school", Point: SchoolAt, Translations: in("la escuela", "स्कूल")},
			{ID: Church, Name: "the church", Point: ChurchAt, Usual: true, Translations: in("la iglesia", "गिरजाघर")},
		},
		Family:    &domain.Relative{Name: Relative},
		IsDrill:   true,
		StartedAt: now,
	}
}
