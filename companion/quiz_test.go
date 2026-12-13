package main

import (
	"encoding/json"
	"math/rand"
	"os"
	"strings"
	"testing"
	"time"
)

func quizTestAirports() AirportData {
	data := AirportData{Details: map[string]AirportDetail{}}
	for i, a := range quizDiagramAirports {
		data.Airports = append(data.Airports, []interface{}{a[0], a[1], 50.0, float64(i), 1.0})
		data.Details[a[0]] = AirportDetail{}
		// two crossing runways, a bit different per airport
		data.RunwayGeometry = append(data.RunwayGeometry,
			RunwayGeometry{Airport: a[0], Ends: [2]RunwayEnd{{Lat: 50.0, Lon: float64(i)}, {Lat: 50.03, Lon: float64(i)}}},
			RunwayGeometry{Airport: a[0], Ends: [2]RunwayEnd{{Lat: 50.01, Lon: float64(i) - 0.02}, {Lat: 50.01 + 0.001*float64(i), Lon: float64(i) + 0.02}}})
	}
	return data
}

func checkQuestion(t *testing.T, code string, i int, q QuizQuestion) {
	t.Helper()
	if q.Prompt == "" || q.Explain == "" || q.Kind == "" {
		t.Errorf("%s #%d: empty prompt/explain/kind: %+v", code, i, q)
	}
	if len(q.Options) < 2 || q.Answer < 0 || q.Answer >= len(q.Options) {
		t.Errorf("%s #%d (%s): %d options, answer %d", code, i, q.Kind, len(q.Options), q.Answer)
		return
	}
	seen := map[string]bool{}
	for _, o := range q.Options {
		if o == "" || seen[o] {
			t.Errorf("%s #%d (%s): empty or duplicate option in %q", code, i, q.Kind, q.Options)
		}
		seen[o] = true
	}
	if q.Kind == "diagram" {
		if len(q.Diagram) < 2 {
			t.Errorf("%s #%d: diagram without runways", code, i)
		}
		for _, l := range q.Diagram {
			for _, v := range l {
				if v < 0 || v > 1 {
					t.Errorf("%s #%d: diagram point %v outside 0..1", code, i, v)
				}
			}
		}
	}
}

func TestQuizSameCodeSameQuestions(t *testing.T) {
	airports := quizTestAirports()
	a, err := newQuiz("Q-K7MPX", airports)
	if err != nil {
		t.Fatal(err)
	}
	b, err := newQuiz(" k7mpx ", airports)
	if err != nil {
		t.Fatal(err)
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatal("the same code gave different questions")
	}
	if a.Code != "Q-K7MPX" || len(a.Questions) != quizQuestions {
		t.Fatalf("code %q, %d questions", a.Code, len(a.Questions))
	}
	c, _ := newQuiz("Q-K7MPY", airports)
	jc, _ := json.Marshal(c)
	if string(jc) == string(ja) {
		t.Fatal("different codes gave the same round")
	}
}

func TestQuizManyRoundsAreSound(t *testing.T) {
	airports := quizTestAirports()
	r := rand.New(rand.NewSource(1))
	kinds := map[string]int{}
	for n := 0; n < 400; n++ {
		code := newQuizCode(r)
		quiz, err := newQuiz(code, airports)
		if err != nil {
			t.Fatal(err)
		}
		for i, q := range quiz.Questions {
			checkQuestion(t, code, i, q)
			kinds[q.Kind]++
		}
	}
	for _, k := range []string{"metar", "diagram", "runway", "phonetic", "prefix", "flag", "fact"} {
		if kinds[k] == 0 {
			t.Errorf("no %s questions in 400 rounds", k)
		}
	}
}

func TestQuizWithoutAirportData(t *testing.T) {
	quiz, err := newQuiz("Q-AAAAA", AirportData{})
	if err != nil {
		t.Fatal(err)
	}
	for i, q := range quiz.Questions {
		if q.Kind == "diagram" {
			t.Fatalf("#%d: diagram question without airport data", i)
		}
		checkQuestion(t, quiz.Code, i, q)
	}
}

func TestQuizBadCodes(t *testing.T) {
	for _, c := range []string{"", "Q-1234", "Q-ABCDEF", "Q-AB0DE", "Q-AB!DE"} {
		if _, err := newQuiz(c, AirportData{}); err == nil {
			t.Errorf("%q accepted", c)
		}
	}
}

func TestQuizMetarFormat(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 300; i++ {
		m := genMetar(r)
		s := m.String()
		f := strings.Fields(s)
		if len(f) < 5 || !strings.HasSuffix(f[2], "KT") || !strings.HasPrefix(f[len(f)-1], "Q") {
			t.Fatalf("odd METAR %q", s)
		}
		if m.dew > m.temp {
			t.Fatalf("dew point above temperature: %q", s)
		}
	}
}

func TestRunwayNames(t *testing.T) {
	for n, want := range map[int]string{0: "36", 1: "01", 18: "18", 36: "36", 37: "01", 27 + 18: "09", -1: "35"} {
		if got := rwyName(n); got != want {
			t.Errorf("rwyName(%d) = %s, want %s", n, got, want)
		}
	}
}

func TestQuizResults(t *testing.T) {
	dir := t.TempDir()
	old := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	defer func() { userConfigDir = old }()

	if _, err := saveQuizResult(QuizResult{Code: "Q-AAAAA", Points: 10, Correct: 11, Total: 10}, time.Unix(1, 0)); err == nil {
		t.Fatal("more correct than asked accepted")
	}
	saveQuizResult(QuizResult{Code: "Q-AAAAA", Points: 700, Correct: 6, Total: 10}, time.Unix(1, 0))
	st, err := saveQuizResult(QuizResult{Code: "Q-BBBBB", Points: 1200, Correct: 9, Total: 10}, time.Unix(2, 0))
	if err != nil {
		t.Fatal(err)
	}
	if st.Rounds != 2 || st.Best == nil || st.Best.Code != "Q-BBBBB" || st.Correct != 15 || st.Asked != 20 || st.Recent[0].Code != "Q-BBBBB" {
		t.Fatalf("stats %+v", st)
	}
	if _, err := os.Stat(dir + "/xpmulticrew-companion/quiz.json"); err != nil {
		t.Fatal(err)
	}
}
