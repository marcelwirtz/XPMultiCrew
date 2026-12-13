package main

import "strings"

// --- SimBrief (simbrief.go) ---

// GetSimbriefUser returns the SimBrief username or pilot ID last used.
func (a *App) GetSimbriefUser() string {
	return loadConfig().SimbriefUser
}

// LoadSimbrief fetches the user's latest SimBrief plan, keeps it for the
// Debrief and returns it as a map route (plus the full plan).
func (a *App) LoadSimbrief(user string) (SimbriefImport, error) {
	user = strings.TrimSpace(user)
	plan, err := fetchSimbrief(user)
	if err != nil {
		return SimbriefImport{}, err
	}
	if user != loadConfig().SimbriefUser {
		_ = updateConfig(func(c *companionConfig) { c.SimbriefUser = user })
	}
	_ = keepSimbriefPlan(plan)
	return SimbriefImport{Plan: plan, Route: simbriefRoute(plan)}, nil
}

// SimbriefImport is a loaded plan and the route made from it.
type SimbriefImport struct {
	Plan  SimbriefPlan `json:"plan"`
	Route PlannedRoute `json:"route"`
}

// SimbriefPlanForFlight returns the SimBrief plan a recorded flight was
// flown with, if one was loaded (nil otherwise).
func (a *App) SimbriefPlanForFlight(id string) (*SimbriefPlan, error) {
	f, err := loadFlight(id)
	if err != nil || f == nil {
		return nil, nil
	}
	return simbriefPlanFor(f.Departure, f.Arrival, f.Start), nil
}
