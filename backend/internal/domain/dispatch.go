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
