package main

import "math/rand"

// --- Pilot quiz (quiz.go) ---

// NewQuizRound makes a round: a new one for an empty code, or a buddy's
// round from their code (same code, same questions).
func (a *App) NewQuizRound(code string) (Quiz, error) {
	if code == "" {
		code = newQuizCode(rand.New(rand.NewSource(nowUTC().UnixNano())))
	}
	airports := AirportData{}
	if root := loadConfig().XPlanePath; root != "" {
		airports, _ = loadAirports(root)
	}
	return newQuiz(code, airports)
}

// SaveQuizResult keeps a finished round and returns the stats.
func (a *App) SaveQuizResult(res QuizResult) (QuizStats, error) {
	return saveQuizResult(res, nowUTC())
}

// GetQuizStats returns the stats of the rounds played so far.
func (a *App) GetQuizStats() QuizStats {
	return quizStats(loadQuizResults())
}
