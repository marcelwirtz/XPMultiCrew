package main

// --- Explored (explored.go) ---

func (a *App) exploredInputs() ([]LogbookEntry, AirportData, error) {
	flights, err := a.flights.list()
	if err != nil {
		return nil, AirportData{}, err
	}
	airports := AirportData{}
	if root := loadConfig().XPlanePath; root != "" {
		airports, _ = loadAirports(root)
	}
	return loadLogbookEntries(flights), airports, nil
}

// GetExplored returns the explored area, the tracks for the fog of war and
// the airport progress per country.
func (a *App) GetExplored() (Explored, error) {
	entries, airports, err := a.exploredInputs()
	if err != nil {
		return Explored{}, err
	}
	return buildExplored(entries, airports), nil
}

// GetExploredAirports lists one country's airports with their status
// (2 visited, 1 seen from above, 0 not yet).
func (a *App) GetExploredAirports(iso3 string) ([][]interface{}, error) {
	entries, airports, err := a.exploredInputs()
	if err != nil {
		return nil, err
	}
	return exploredAirports(entries, airports, iso3), nil
}

// --- Sights collection (sightcollection.go) ---

// GetSightCollection returns the sights collected so far and the flights
// not looked at yet (the page scans them one by one with ScanFlightSights).
func (a *App) GetSightCollection() (SightCollection, error) {
	flights, err := a.flights.list()
	if err != nil {
		return SightCollection{}, err
	}
	return sightCollection(loadSightStore(), loadLogbookEntries(flights)), nil
}

// ScanFlightSights looks up the sights along one recorded flight.
func (a *App) ScanFlightSights(id string) (SightCollection, error) {
	flights, err := a.flights.list()
	if err != nil {
		return SightCollection{}, err
	}
	entries := loadLogbookEntries(flights)
	a.sightsMu.Lock()
	defer a.sightsMu.Unlock()
	st := loadSightStore()
	for _, e := range entries {
		if e.ID != id || st.Scanned[id] {
			continue
		}
		found, err := scanFlightSights(e.Track)
		if err != nil {
			return sightCollection(st, entries), err
		}
		ids := []string{}
		for _, s := range found {
			if c := st.Sights[s.ID]; c == nil || c.Image == "" {
				ids = append(ids, s.ID)
			}
		}
		addFlightSights(&st, e, found, sightImages(ids))
		if err := saveSightStore(st); err != nil {
			return sightCollection(st, entries), err
		}
	}
	return sightCollection(st, entries), nil
}
