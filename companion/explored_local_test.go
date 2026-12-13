package main

import (
	"os"
	"testing"
	"time"
)

// Runs only with XPMC_XPLANE set: the real apt.dat and the real logbook.
func TestExploredLocal(t *testing.T) {
	root := os.Getenv("XPMC_XPLANE")
	if root == "" {
		t.Skip("XPMC_XPLANE not set")
	}
	airports, err := loadAirports(root)
	if err != nil {
		t.Fatal(err)
	}
	var idx flightIndex
	list, _ := idx.list()
	start := time.Now()
	ex := buildExplored(loadLogbookEntries(list), airports)
	t.Logf("%v: %d flights, %.0f km², visited %d, overflown %d", time.Since(start), ex.Flights, ex.AreaKm2, ex.Visited, ex.Overflown)
	for _, c := range ex.Countries {
		t.Logf("%s %d/%d/%d", c.ISO3, c.Visited, c.Overflown, c.Total)
	}
}
