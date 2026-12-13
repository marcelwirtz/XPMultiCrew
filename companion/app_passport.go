package main

// --- Pilot passport (passport.go) ---

// GetPassport returns your own passport, built from the logbook.
func (a *App) GetPassport() (Passport, error) {
	flights, err := a.flights.list()
	if err != nil {
		return Passport{}, err
	}
	airports := AirportData{}
	if root := loadConfig().XPlanePath; root != "" {
		airports, _ = loadAirports(root)
	}
	callsign := loadConfig().Callsign
	if callsign == "" {
		callsign = "Me"
	}
	return buildPassport(callsign, loadLogbookEntries(flights), airports, nowUTC()), nil
}

// PassportShareCode returns a code a buddy can paste into ImportPassportCode.
func (a *App) PassportShareCode() (string, error) {
	p, err := a.GetPassport()
	if err != nil {
		return "", err
	}
	return passportCode(p)
}

// ImportPassportCode keeps a buddy's passport from their code.
func (a *App) ImportPassportCode(code string) (Passport, error) {
	p, err := parsePassportCode(code)
	if err != nil {
		return Passport{}, err
	}
	return p, saveBuddyPassport(p)
}

// ListBuddyPassports returns the buddies' passports imported so far.
func (a *App) ListBuddyPassports() ([]Passport, error) {
	return listBuddyPassports()
}

// DeleteBuddyPassport removes a buddy's passport.
func (a *App) DeleteBuddyPassport(callsign string) error {
	return deleteBuddyPassport(callsign)
}
