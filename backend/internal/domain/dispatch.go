package domain

import (
	"cmp"
	"slices"
)

// Nearest orders searchers by distance to a point, closest first, and leaves
// out the excluded calls. Ties are broken by call ID so the result is stable.
func Nearest(searchers []Searcher, to Point, exclude map[CallID]bool) []Searcher {
	available := make([]Searcher, 0, len(searchers))
	for _, searcher := range searchers {
		if !exclude[searcher.CallID] {
			available = append(available, searcher)
		}
	}
	slices.SortFunc(available, func(a, b Searcher) int {
		return cmp.Or(
			cmp.Compare(a.Position.DistanceTo(to), b.Position.DistanceTo(to)),
			cmp.Compare(a.CallID, b.CallID),
		)
	})
	return available
}

// NextUsualPlace picks the closest place the missing person often goes to that
// nobody has been asked to look at. Places out of reach do not count.
func NextUsualPlace(landmarks []Landmark, from Point, within float64, asked map[string]bool) (Landmark, bool) {
	var next Landmark
	found, nearest := false, within
	for _, landmark := range landmarks {
		if distance := from.DistanceTo(landmark.Point); landmark.Usual && !asked[landmark.Name] && distance <= nearest {
			next, nearest, found = landmark, distance, true
		}
	}
	return next, found
}
