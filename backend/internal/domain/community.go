package domain

import (
	"cmp"
	"slices"
	"time"
)

// Identifiers of people who are registered before anything happens.
type (
	NeighborID string
	ProfileID  string
)

// Community is a neighborhood, a care home or a campus that searches together.
type Community struct {
	Name     string
	Places   []Landmark
	Profiles []Profile
}

// Profile describes a person who may go missing. The family fills it in on a
// quiet day, together with a passphrase that only they know.
type Profile struct {
	ID ProfileID
	// Subject is the person without their clothes of the day.
	Subject Subject
	// Usual lists the places they often go to.
	Usual  []LandmarkID
	Family Relative
	// Passphrase is a hash. See package passphrase.
	Passphrase string
}

// Neighbor is somebody who agreed to be called when a person is missing.
type Neighbor struct {
	ID       NeighborID
	Phone    PhoneNumber
	Language Language
	// Near is the place closest to their home. They never give an address.
	Near    LandmarkID
	Consent Consent
}

// Consent records what somebody agreed to, and when.
type Consent struct {
	Version string
	At      time.Time
}

// SignUp waits for a neighbor to confirm it from their own phone, which is the
// only way a number can get onto the list.
type SignUp struct {
	Code      string
	Language  Language
	Near      LandmarkID
	Consent   Consent
	OpenUntil time.Time
}

// Callee is somebody to call about a search.
type Callee struct {
	Phone    PhoneNumber
	Neighbor NeighborID // empty for a number from the settings
	Language Language
	Position *Point
}

// SearchRequest is what a family enters to start a search.
type SearchRequest struct {
	Profile    ProfileID
	Passphrase string
	LastSeen   LandmarkID
	Ago        time.Duration
	// Wearing describes today's clothes, such as "a blue cardigan".
	Wearing string
}

// OpenSearch is what was kept of a search that a server did not finish.
type OpenSearch struct {
	ID          SearchID
	Profile     ProfileID
	Wearing     string
	LastTrusted Observation
	StartedAt   time.Time
	Found       bool
	// LastSequence numbers the last event that was kept.
	LastSequence int64
}

// Wearing adds today's clothes to the description, in every language. The clothes
// themselves stay as the family wrote them.
func (s Subject) Wearing(clothes string) Subject {
	translations := make(map[Language]Subject, len(s.Translations))
	for language, translated := range s.Translations {
		translated.Appearance += ", " + clothes
		translations[language] = translated
	}
	s.Appearance += " and " + clothes
	s.Translations = translations
	return s
}

// PlacesFor returns the community's places, with those marked that a person often
// goes to.
func (c Community) PlacesFor(profile Profile) []Landmark {
	places := slices.Clone(c.Places)
	for i := range places {
		places[i].Usual = slices.Contains(profile.Usual, places[i].ID)
	}
	return places
}

// Place returns one of the community's places.
func (c Community) Place(id LandmarkID) (Landmark, bool) {
	for _, place := range c.Places {
		if place.ID == id {
			return place, true
		}
	}
	return Landmark{}, false
}

// Profile returns one of the people the community looks after.
func (c Community) Profile(id ProfileID) (Profile, bool) {
	for _, profile := range c.Profiles {
		if profile.ID == id {
			return profile, true
		}
	}
	return Profile{}, false
}

// Callees lists the neighbors to call about a place, closest first. Somebody
// whose place no longer exists comes last.
func (c Community) Callees(neighbors []Neighbor, about Point) []Callee {
	callees := make([]Callee, 0, len(neighbors))
	for _, neighbor := range neighbors {
		callee := Callee{Phone: neighbor.Phone, Neighbor: neighbor.ID, Language: neighbor.Language}
		if place, known := c.Place(neighbor.Near); known {
			callee.Position = &place.Point
		}
		callees = append(callees, callee)
	}
	slices.SortStableFunc(callees, func(a, b Callee) int {
		switch {
		case a.Position == nil || b.Position == nil:
			return cmp.Compare(unknown(a), unknown(b))
		default:
			return cmp.Compare(a.Position.DistanceTo(about), b.Position.DistanceTo(about))
		}
	})
	return callees
}

func unknown(callee Callee) int {
	if callee.Position == nil {
		return 1
	}
	return 0
}
