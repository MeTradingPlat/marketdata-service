package domain

import "time"

var newYorkLocation = loadNewYorkLocation()

func NewYorkLocation() *time.Location {
	return newYorkLocation
}

func loadNewYorkLocation() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.FixedZone("EST", -5*3600)
	}
	return loc
}
