// Package domain holds the entities and rules of a search. It imports nothing
// from the rest of the project, so every rule can be tested on its own.
package domain

import (
	"errors"
	"math"
)

const earthRadiusMeters = 6_371_000

// ErrInvalidPoint means a coordinate is outside the possible range.
var ErrInvalidPoint = errors.New("coordinates are out of range")

// Point is a place on the map, in degrees.
type Point struct {
	Latitude  float64
	Longitude float64
}

// Validate checks that the point can exist.
func (p Point) Validate() error {
	inRange := p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180
	if !inRange { // also catches NaN, because every comparison with NaN is false
		return ErrInvalidPoint
	}
	return nil
}

// DistanceTo returns the straight-line distance in meters.
func (p Point) DistanceTo(other Point) float64 {
	lat1, lat2 := radians(p.Latitude), radians(other.Latitude)
	halfLat := math.Sin((lat2 - lat1) / 2)
	halfLng := math.Sin(radians(other.Longitude-p.Longitude) / 2)
	h := halfLat*halfLat + math.Cos(lat1)*math.Cos(lat2)*halfLng*halfLng
	return 2 * earthRadiusMeters * math.Asin(math.Min(1, math.Sqrt(h)))
}

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }
