package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Pilot quiz: short multiple-choice rounds for loading screens - decode a
// METAR, name the airport from its runway layout, runway numbers, the
// phonetic alphabet, ICAO prefixes, flags and a few rules of the air.
// Every round has a code: the same code gives the same questions (the
// generator is seeded with it), so two pilots can play the same round
// each on their own and compare points - no network needed.

// QuizQuestion is one question.
type QuizQuestion struct {
	Kind    string       `json:"kind"`    // metar, diagram, runway, phonetic, prefix, flag, fact
	Prompt  string       `json:"prompt"`  // the question
	Detail  string       `json:"detail"`  // shown big: the METAR, the callsign, the flag...
	Diagram [][4]float64 `json:"diagram"` // diagram: runways as x1,y1,x2,y2 in 0..1, north up
	Options []string     `json:"options"`
	Answer  int          `json:"answer"`
	Explain string       `json:"explain"`
}

// Quiz is one round.
type Quiz struct {
	Code      string         `json:"code"`
	Questions []QuizQuestion `json:"questions"`
}

const (
	quizCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	quizCodeLength   = 5
	quizQuestions    = 10
)

// quizSeed turns a round code into the generator's seed.
func quizSeed(code string) (int64, string, error) {
	code = strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(code)), "Q-")))
	if len(code) != quizCodeLength {
		return 0, "", fmt.Errorf("a round code has %d letters/digits, like Q-%s", quizCodeLength, "K7MPX")
	}
	var seed int64
	for _, c := range code {
		i := strings.IndexRune(quizCodeAlphabet, c)
		if i < 0 {
			return 0, "", fmt.Errorf("%q isn't a valid round code", code)
		}
		seed = seed*int64(len(quizCodeAlphabet)) + int64(i)
	}
	return seed, "Q-" + code, nil
}

func newQuizCode(r *rand.Rand) string {
	b := make([]byte, quizCodeLength)
	for i := range b {
		b[i] = quizCodeAlphabet[r.Intn(len(quizCodeAlphabet))]
	}
	return "Q-" + string(b)
}

// shuffleOptions puts the right answer among the wrong ones at a random
// place, and returns the options and the right one's index.
func shuffleOptions(r *rand.Rand, right string, wrong []string) ([]string, int) {
	opts := []string{right}
	seen := map[string]bool{right: true}
	for _, w := range wrong {
		if !seen[w] && len(opts) < 4 {
			seen[w] = true
			opts = append(opts, w)
		}
	}
	r.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	for i, o := range opts {
		if o == right {
			return opts, i
		}
	}
	return opts, 0
}

// --- METAR ---------------------------------------------------------------------------

type quizMetar struct {
	station         string
	windDir, windKt int // windDir 0 = variable
	gustKt          int
	visM            int // 9999 = 10 km or more
	cavok           bool
	wx              string
	clouds          [][2]interface{} // cover, hundreds of ft
	temp, dew       int
	qnh             int
}

var quizWeather = map[string]string{
	"-RA": "light rain", "RA": "moderate rain", "+RA": "heavy rain", "-SHRA": "light rain showers", "SHRA": "rain showers",
	"TSRA": "thunderstorm with rain", "-SN": "light snow", "SN": "moderate snow", "BR": "mist", "FG": "fog", "-DZ": "light drizzle",
	"HZ": "haze", "FZFG": "freezing fog", "+TSRA": "heavy thunderstorm with rain",
}

var quizStations = []string{"EDDF", "EDDM", "EDDH", "LOWI", "LSZH", "EGLL", "LFPG", "EHAM", "ENGM", "BIKF", "LIRF", "LEBL", "EDDB", "EKCH"}

func temp(t int) string {
	if t < 0 {
		return fmt.Sprintf("M%02d", -t)
	}
	return fmt.Sprintf("%02d", t)
}

func genMetar(r *rand.Rand) quizMetar {
	m := quizMetar{station: quizStations[r.Intn(len(quizStations))]}
	m.windKt = r.Intn(28)
	if m.windKt >= 3 {
		m.windDir = (r.Intn(36) + 1) * 10
		if m.windKt >= 12 && r.Intn(2) == 0 {
			m.gustKt = m.windKt + 8 + r.Intn(12)
		}
	}
	m.temp = r.Intn(34) - 8
	m.dew = m.temp - r.Intn(9)
	m.qnh = 990 + r.Intn(41)
	if r.Intn(5) == 0 {
		m.cavok = true
		return m
	}
	m.visM = []int{9999, 9999, 8000, 6000, 4500, 3000, 1500, 800}[r.Intn(8)]
	if m.visM < 9999 {
		keys := []string{"-RA", "RA", "-SHRA", "SHRA", "TSRA", "-SN", "BR", "-DZ", "HZ"}
		if m.visM <= 800 {
			keys = []string{"FG", "FZFG", "+RA", "SN"}
		}
		m.wx = keys[r.Intn(len(keys))]
		// Weather that fits the temperature: snow and freezing fog
		// below +2, rain and thunderstorms above +3, fog and mist with
		// a small spread.
		switch m.wx {
		case "-SN", "SN", "FZFG":
			m.temp = -8 + r.Intn(10)
		case "-RA", "RA", "+RA", "-SHRA", "SHRA", "TSRA", "-DZ":
			m.temp = max(m.temp, 3+r.Intn(20))
		}
		switch m.wx {
		case "FG", "FZFG":
			m.dew = m.temp - r.Intn(2)
		case "BR", "-DZ", "-SN", "SN", "-RA", "RA", "+RA":
			m.dew = m.temp - r.Intn(4)
		default:
			m.dew = min(m.dew, m.temp)
		}
	}
	base := []int{3, 6, 8, 12, 15, 20, 25, 30, 45}[r.Intn(9)]
	covers := []string{"FEW", "SCT", "BKN", "OVC"}
	n := 1 + r.Intn(3)
	for i := 0; i < n; i++ {
		c := covers[min(3, r.Intn(4)+i)]
		m.clouds = append(m.clouds, [2]interface{}{c, base})
		base += 10 + r.Intn(30)
		if c == "OVC" {
			break
		}
	}
	return m
}

func (m quizMetar) String() string {
	parts := []string{m.station, "121650Z"}
	switch {
	case m.windKt < 3:
		parts = append(parts, fmt.Sprintf("VRB%02dKT", m.windKt))
	case m.gustKt > 0:
		parts = append(parts, fmt.Sprintf("%03d%02dG%02dKT", m.windDir, m.windKt, m.gustKt))
	default:
		parts = append(parts, fmt.Sprintf("%03d%02dKT", m.windDir, m.windKt))
	}
	if m.cavok {
		parts = append(parts, "CAVOK")
	} else {
		parts = append(parts, fmt.Sprintf("%04d", m.visM))
		if m.wx != "" {
			parts = append(parts, m.wx)
		}
		for _, c := range m.clouds {
			parts = append(parts, fmt.Sprintf("%s%03d", c[0], c[1]))
		}
	}
	parts = append(parts, temp(m.temp)+"/"+temp(m.dew), fmt.Sprintf("Q%04d", m.qnh))
	return strings.Join(parts, " ")
}

func windText(dir, kt, gust int) string {
	if kt < 3 {
		return fmt.Sprintf("Variable at %d kt", kt)
	}
	s := fmt.Sprintf("%03d° at %d kt", dir, kt)
	if gust > 0 {
		s += fmt.Sprintf(", gusts %d kt", gust)
	}
	return s
}

// ceiling: the lowest BKN or OVC layer, in feet (0 = none).
func (m quizMetar) ceiling() int {
	for _, c := range m.clouds {
		if c[0] == "BKN" || c[0] == "OVC" {
			return c[1].(int) * 100
		}
	}
	return 0
}

func visText(v int) string {
	if v >= 9999 {
		return "10 km or more"
	}
	if v >= 5000 {
		return fmt.Sprintf("%d km", v/1000)
	}
	return fmt.Sprintf("%s m", thousands(v))
}

func thousands(v int) string {
	s := fmt.Sprint(v)
	if v >= 1000 {
		s = s[:len(s)-3] + "," + s[len(s)-3:]
	}
	return s
}

func metarQuestion(r *rand.Rand) QuizQuestion {
	m := genMetar(r)
	q := QuizQuestion{Kind: "metar", Detail: m.String()}
	variants := []string{"wind", "temp"}
	if !m.cavok {
		variants = append(variants, "vis", "ceiling", "vfr")
		if m.wx != "" {
			variants = append(variants, "wx")
		}
	} else {
		variants = append(variants, "cavok")
	}
	switch variants[r.Intn(len(variants))] {
	case "wind":
		q.Prompt = "What's the wind?"
		var wrong []string
		if m.windKt < 3 {
			wrong = []string{"Calm", fmt.Sprintf("%03d° at %d kt", 10*(1+r.Intn(36)), m.windKt), fmt.Sprintf("Variable at %d kt", m.windKt+10)}
		} else {
			wrong = []string{
				windText((m.windDir+180-1)%360+1, m.windKt, m.gustKt),
				windText(m.windDir, m.windKt+m.gustKt/2+5, 0),
				fmt.Sprintf("%03d° at %d km/h", m.windDir, m.windKt),
				windText(m.windDir, m.windKt, m.windKt+10),
			}
		}
		q.Options, q.Answer = shuffleOptions(r, windText(m.windDir, m.windKt, m.gustKt), wrong)
		q.Explain = "dddssKT: direction in degrees true, speed in knots; Gxx = gusts; VRB = variable."
	case "temp":
		q.Prompt = "How far apart are temperature and dew point (the spread)?"
		spread := m.temp - m.dew
		q.Options, q.Answer = shuffleOptions(r, fmt.Sprintf("%d °C", spread),
			[]string{fmt.Sprintf("%d °C", spread+3), fmt.Sprintf("%d °C", abs(m.temp+m.dew)), fmt.Sprintf("%d °C", max(0, spread-2)), fmt.Sprintf("%d °C", spread+6)})
		q.Explain = "TT/DD in °C, M = minus. A small spread means fog or low cloud are likely."
	case "vis":
		q.Prompt = "What's the visibility?"
		q.Options, q.Answer = shuffleOptions(r, visText(m.visM), []string{visText(9999), "800 m", "3,000 m", "5 km", "1,500 m", "9 km"})
		q.Explain = "Four digits in meters; 9999 means 10 km or more."
	case "ceiling":
		q.Prompt = "What's the ceiling (lowest broken or overcast layer)?"
		right := "No ceiling"
		if c := m.ceiling(); c > 0 {
			right = thousands(c) + " ft"
		}
		first := m.clouds[0][1].(int) * 100
		q.Options, q.Answer = shuffleOptions(r, right, []string{thousands(first) + " ft", thousands(first*10) + " ft", "No ceiling", thousands(first+1000) + " ft", "300 ft"})
		q.Explain = "Cloud heights are in hundreds of feet above the airport. FEW/SCT don't count as a ceiling, BKN/OVC do."
	case "vfr":
		q.Prompt = "With the simple rule \"ceiling at least 1,500 ft and visibility at least 5 km\" - is this good VFR weather?"
		c := m.ceiling()
		ok := m.visM >= 5000 && (c == 0 || c >= 1500)
		right, wrongAns := "Yes", "No"
		if !ok {
			right, wrongAns = "No", "Yes"
		}
		q.Options, q.Answer = shuffleOptions(r, right, []string{wrongAns})
		q.Explain = fmt.Sprintf("Visibility %s, ceiling %s.", visText(m.visM), map[bool]string{true: "none", false: thousands(c) + " ft"}[c == 0])
	case "wx":
		q.Prompt = fmt.Sprintf("What does %s mean?", m.wx)
		var wrong []string
		for k, v := range quizWeather {
			if k != m.wx {
				wrong = append(wrong, v)
			}
		}
		sort.Strings(wrong)
		r.Shuffle(len(wrong), func(i, j int) { wrong[i], wrong[j] = wrong[j], wrong[i] })
		q.Options, q.Answer = shuffleOptions(r, quizWeather[m.wx], wrong)
		q.Explain = "- light, + heavy, SH showers, TS thunderstorm, FZ freezing; RA rain, SN snow, DZ drizzle, BR mist, FG fog, HZ haze."
	case "cavok":
		q.Prompt = "What does CAVOK promise?"
		q.Options, q.Answer = shuffleOptions(r, "Visibility 10 km+, no cloud below 5,000 ft or CB/TCU, no significant weather",
			[]string{"Clear skies, no cloud at all", "Visibility 5 km+, no rain", "Ceiling above 1,500 ft"})
		q.Explain = "Ceiling And Visibility OK - there can still be cloud above 5,000 ft."
	}
	q.Prompt = q.Prompt + " (" + m.station + ")"
	return q
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// --- Airport diagrams ---------------------------------------------------------------

var quizDiagramAirports = [][2]string{
	{"EDDF", "Frankfurt"}, {"EDDM", "Munich"}, {"EGLL", "London Heathrow"}, {"KJFK", "New York JFK"}, {"KLAX", "Los Angeles"},
	{"KSFO", "San Francisco"}, {"LFPG", "Paris Charles de Gaulle"}, {"EHAM", "Amsterdam Schiphol"}, {"LSZH", "Zurich"},
	{"LIRF", "Rome Fiumicino"}, {"LEMD", "Madrid"}, {"RJTT", "Tokyo Haneda"}, {"YSSY", "Sydney"}, {"VHHH", "Hong Kong"},
	{"CYYZ", "Toronto"}, {"LOWW", "Vienna"}, {"EKCH", "Copenhagen"}, {"ESSA", "Stockholm Arlanda"}, {"EIDW", "Dublin"},
	{"KORD", "Chicago O'Hare"}, {"KATL", "Atlanta"}, {"KDEN", "Denver"}, {"LEBL", "Barcelona"}, {"BIKF", "Keflavik"},
	{"EDDH", "Hamburg"}, {"WSSS", "Singapore Changi"},
}

// diagramOf: the airport's runways, north up, fitted into 0..1.
func diagramOf(airports AirportData, ident string) [][4]float64 {
	var rw []RunwayGeometry
	for _, g := range airports.RunwayGeometry {
		if g.Airport == ident {
			rw = append(rw, g)
		}
	}
	if len(rw) == 0 {
		return nil
	}
	cos := math.Cos(rw[0].Ends[0].Lat * math.Pi / 180)
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	pts := make([][4]float64, len(rw))
	for i, g := range rw {
		x1, y1 := g.Ends[0].Lon*cos, -g.Ends[0].Lat
		x2, y2 := g.Ends[1].Lon*cos, -g.Ends[1].Lat
		pts[i] = [4]float64{x1, y1, x2, y2}
		minX, maxX = math.Min(minX, math.Min(x1, x2)), math.Max(maxX, math.Max(x1, x2))
		minY, maxY = math.Min(minY, math.Min(y1, y2)), math.Max(maxY, math.Max(y1, y2))
	}
	size := math.Max(maxX-minX, maxY-minY)
	if size <= 0 {
		return nil
	}
	ox, oy := (size-(maxX-minX))/2, (size-(maxY-minY))/2
	for i, p := range pts {
		for k := 0; k < 4; k += 2 {
			pts[i][k] = math.Round((p[k]-minX+ox)/size*1000) / 1000
			pts[i][k+1] = math.Round((p[k+1]-minY+oy)/size*1000) / 1000
		}
	}
	return pts
}

func diagramQuestion(r *rand.Rand, airports AirportData) (QuizQuestion, bool) {
	pool := []([2]string){}
	for _, a := range quizDiagramAirports {
		if _, ok := airports.Details[a[0]]; ok {
			pool = append(pool, a)
		}
	}
	if len(pool) < 4 {
		return QuizQuestion{}, false
	}
	pick := pool[r.Intn(len(pool))]
	d := diagramOf(airports, pick[0])
	if len(d) < 2 {
		return QuizQuestion{}, false
	}
	var wrong []string
	for _, i := range r.Perm(len(pool)) {
		if pool[i] != pick {
			wrong = append(wrong, pool[i][1])
		}
	}
	q := QuizQuestion{Kind: "diagram", Prompt: "Which airport has these runways? (north is up)", Diagram: d}
	q.Options, q.Answer = shuffleOptions(r, pick[1], wrong)
	q.Explain = fmt.Sprintf("%s (%s) - %d runways.", pick[1], pick[0], len(d))
	return q, true
}

// --- Runways, phonetic alphabet, prefixes, flags, facts ----------------------------------

func rwyName(n int) string {
	return fmt.Sprintf("%02d", (n+35)%36+1)
}

func runwayQuestion(r *rand.Rand) QuizQuestion {
	q := QuizQuestion{Kind: "runway"}
	if r.Intn(2) == 0 {
		hdg := 1 + r.Intn(360)
		if hdg%10 == 5 { // exactly between two numbers
			hdg++
		}
		n := int(math.Round(float64(hdg) / 10))
		if n == 0 {
			n = 36
		}
		q.Prompt = "A runway points to this magnetic heading. What is it called?"
		q.Detail = fmt.Sprintf("%03d°", hdg)
		q.Options, q.Answer = shuffleOptions(r, rwyName(n), []string{rwyName(n + 18), rwyName(n + 1), rwyName(n - 1), rwyName(n + 9)})
		q.Explain = "The heading divided by ten and rounded; 360° is runway 36."
		return q
	}
	n := 1 + r.Intn(36)
	sides := [][2]string{{"", ""}, {"L", "R"}, {"R", "L"}, {"C", "C"}}
	s := sides[r.Intn(len(sides))]
	q.Prompt = "What is the other end of this runway called?"
	q.Detail = "RWY " + rwyName(n) + s[0]
	q.Options, q.Answer = shuffleOptions(r, rwyName(n+18)+s[1], []string{rwyName(n+18) + s[0], rwyName(n+9) + s[1], rwyName(n) + s[1], rwyName(n+17) + s[1]})
	q.Explain = "Add or subtract 18 (180°) - and left becomes right, seen from the other end."
	return q
}

var phonetic = strings.Fields("Alfa Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliett Kilo Lima Mike November Oscar Papa Quebec Romeo Sierra Tango Uniform Victor Whiskey X-ray Yankee Zulu")

func phoneticQuestion(r *rand.Rand) QuizQuestion {
	letters := make([]byte, 3)
	for i := range letters {
		letters[i] = byte('A' + r.Intn(26))
	}
	spell := func(b []byte) string {
		w := make([]string, len(b))
		for i, c := range b {
			w[i] = phonetic[c-'A']
		}
		return strings.Join(w, " ")
	}
	q := QuizQuestion{Kind: "phonetic", Prompt: "How do you say the last three letters of this callsign on the radio?", Detail: "D-E" + string(letters)}
	var wrong []string
	for len(wrong) < 6 {
		b := append([]byte{}, letters...)
		b[r.Intn(3)] = byte('A' + r.Intn(26))
		wrong = append(wrong, spell(b))
	}
	q.Options, q.Answer = shuffleOptions(r, spell(letters), wrong)
	q.Explain = "The ICAO spelling alphabet."
	return q
}

var quizPrefixes = [][2]string{
	{"ED", "Germany"}, {"LF", "France"}, {"EG", "United Kingdom"}, {"LO", "Austria"}, {"LS", "Switzerland"}, {"LI", "Italy"},
	{"LE", "Spain"}, {"EH", "Netherlands"}, {"EB", "Belgium"}, {"EK", "Denmark"}, {"EN", "Norway"}, {"ES", "Sweden"},
	{"EF", "Finland"}, {"EP", "Poland"}, {"LK", "Czechia"}, {"LH", "Hungary"}, {"LP", "Portugal"}, {"LG", "Greece"},
	{"BI", "Iceland"}, {"EI", "Ireland"}, {"LJ", "Slovenia"}, {"LD", "Croatia"}, {"LZ", "Slovakia"}, {"LR", "Romania"},
	{"LB", "Bulgaria"}, {"RJ", "Japan"}, {"NZ", "New Zealand"}, {"GM", "Morocco"}, {"HE", "Egypt"},
}

func prefixQuestion(r *rand.Rand) QuizQuestion {
	p := quizPrefixes[r.Intn(len(quizPrefixes))]
	var wrong []string
	for _, i := range r.Perm(len(quizPrefixes)) {
		wrong = append(wrong, quizPrefixes[i][1])
	}
	q := QuizQuestion{Kind: "prefix", Prompt: "Airports whose ICAO code starts with these letters are in...", Detail: p[0] + "xx"}
	q.Options, q.Answer = shuffleOptions(r, p[1], wrong)
	q.Explain = "The first letters of an ICAO code tell the region and country."
	return q
}

func flagQuestion(r *rand.Rand) QuizQuestion {
	var all []CountryInfo
	for _, line := range strings.Split(countryTable, "\n") {
		if f := strings.Fields(line); len(f) >= 4 {
			if c, ok := countryByISO3(f[0]); ok {
				all = append(all, c)
			}
		}
	}
	c := all[r.Intn(len(all))]
	var wrong []string
	// Mostly neighbours (same continent) - harder than random countries.
	for _, i := range r.Perm(len(all)) {
		if all[i].Continent == c.Continent {
			wrong = append(wrong, all[i].Name)
		}
	}
	q := QuizQuestion{Kind: "flag", Prompt: "Whose flag is this?", Detail: c.ISO2}
	q.Options, q.Answer = shuffleOptions(r, c.Name, wrong)
	q.Explain = c.Name + " - for your passport!"
	return q
}

// quizFacts: question, right answer, wrong answers, explanation.
var quizFacts = [][4]string{
	{"Which transponder code means emergency?", "7700", "7600|7500|7000", "7700 emergency, 7600 radio failure, 7500 unlawful interference."},
	{"Which transponder code means radio failure?", "7600", "7700|7500|2000", "7600 radio failure (\"76 - radio is out of tricks\")."},
	{"Which transponder code do VFR flights squawk in most of Europe?", "7000", "1200|2000|7600", "7000 in Europe, 1200 in the USA."},
	{"Which transponder code do VFR flights squawk in the USA?", "1200", "7000|2000|0000", "1200 in the USA, 7000 in Europe."},
	{"What's standard pressure in hPa?", "1013.25 hPa", "1000 hPa|1023.25 hPa|29.92 hPa", "1013.25 hPa = 29.92 inHg, set above the transition altitude."},
	{"How many meters is one nautical mile?", "1,852 m", "1,609 m|1,000 m|2,000 m", "1 NM = 1,852 m; a statute mile is 1,609 m."},
	{"Roughly how many feet is 1,000 m?", "3,300 ft", "1,000 ft|2,200 ft|5,000 ft", "1 ft = 0.3048 m, so 1,000 m ≈ 3,281 ft."},
	{"Tower shows you a steady green light while you're in the air. What does it mean?", "Cleared to land", "Return for landing|Give way and keep circling|Airport unsafe, don't land", "Steady green in the air = cleared to land; flashing green = return for landing."},
	{"Tower shows you a steady red light while you're in the air. What does it mean?", "Give way to other aircraft and keep circling", "Cleared to land|Airport unsafe, don't land|Land and taxi clear", "Steady red in the air = give way and continue circling; flashing red = airport unsafe."},
	{"On a PAPI you see two white and two red lights. You are...", "On the glide path", "Too high|Too low|Far too low", "4 white = too high, 4 red = too low, 2 and 2 = on slope."},
	{"On a PAPI you see four red lights. You are...", "Too low", "Too high|On the glide path|Slightly high", "All red: you're well below the glide path - add power."},
	{"Which call is the highest priority - a distress call?", "MAYDAY", "PAN PAN|SECURITE|ROGER", "MAYDAY = distress (grave and imminent danger), PAN PAN = urgency."},
	{"What does QFE show on the altimeter after landing?", "Zero - height above the airfield", "The airfield elevation|Pressure altitude|1013 hPa", "QNH shows the elevation, QFE shows zero on the field."},
	{"What colour are the lights at the end of a runway (seen when landing)?", "Red", "Green|White|Blue", "Threshold lights are green, runway end lights red, taxiway edges blue."},
	{"What colour are taxiway edge lights?", "Blue", "Green|White|Yellow", "Blue edges, green centerline."},
	{"A hot day at a high airfield means...", "Longer takeoff run and weaker climb", "Shorter takeoff run|No difference|Better engine power", "High density altitude: thinner air, less lift and less power."},
	{"Under ICAO's VFR cruising rule, which altitude fits a magnetic track of 090°?", "5,500 ft", "4,500 ft|5,000 ft|6,000 ft", "Track 000-179°: odd thousands + 500 ft (3,500, 5,500...); 180-359°: even thousands + 500."},
	{"Under ICAO's VFR cruising rule, which altitude fits a magnetic track of 270°?", "4,500 ft", "5,500 ft|4,000 ft|3,500 ft", "Track 180-359°: even thousands + 500 ft."},
	{"What does \"wilco\" mean?", "Will comply", "Understood, no further action|Say again|Wait", "\"Roger\" = message received; \"wilco\" = understood and will comply."},
	{"Wind 270° at 20 kt, you land on runway 36. The crosswind is about...", "20 kt", "10 kt|0 kt|14 kt", "Wind 90° to the runway: all of it is crosswind."},
	{"Wind 300° at 20 kt, you land on runway 27. The crosswind is about...", "10 kt", "20 kt|17 kt|5 kt", "30° off the runway: crosswind ≈ half the wind (sin 30° = 0.5)."},
	{"Which way does a magnetic compass in the northern hemisphere lag when you turn through north?", "It lags behind the turn", "It leads the turn|It's exact|It swings to south", "Turning through north it lags, through south it leads (UNOS: undershoot north, overshoot south)."},
}

func factQuestion(r *rand.Rand, used map[int]bool) QuizQuestion {
	i := r.Intn(len(quizFacts))
	for n := 0; used[i] && n < len(quizFacts); n++ {
		i = (i + 1) % len(quizFacts)
	}
	used[i] = true
	f := quizFacts[i]
	q := QuizQuestion{Kind: "fact", Prompt: f[0], Explain: f[3]}
	q.Options, q.Answer = shuffleOptions(r, f[1], strings.Split(f[2], "|"))
	return q
}

// newQuiz makes a round: the same code always gives the same questions
// (with the same apt.dat).
func newQuiz(code string, airports AirportData) (Quiz, error) {
	seed, code, err := quizSeed(code)
	if err != nil {
		return Quiz{}, err
	}
	r := rand.New(rand.NewSource(seed))
	kinds := []string{"metar", "metar", "metar", "diagram", "diagram", "runway", "phonetic", "prefix", "flag", "fact", "fact", "fact"}
	r.Shuffle(len(kinds), func(i, j int) { kinds[i], kinds[j] = kinds[j], kinds[i] })
	quiz := Quiz{Code: code, Questions: []QuizQuestion{}}
	usedFacts := map[int]bool{}
	for _, k := range kinds {
		if len(quiz.Questions) >= quizQuestions {
			break
		}
		var q QuizQuestion
		switch k {
		case "metar":
			q = metarQuestion(r)
		case "diagram":
			var ok bool
			if q, ok = diagramQuestion(r, airports); !ok {
				q = factQuestion(r, usedFacts)
			}
		case "runway":
			q = runwayQuestion(r)
		case "phonetic":
			q = phoneticQuestion(r)
		case "prefix":
			q = prefixQuestion(r)
		case "flag":
			q = flagQuestion(r)
		default:
			q = factQuestion(r, usedFacts)
		}
		if q.Diagram == nil {
			q.Diagram = [][4]float64{}
		}
		quiz.Questions = append(quiz.Questions, q)
	}
	return quiz, nil
}

// --- Scores ------------------------------------------------------------------------------

// QuizResult is one finished round.
type QuizResult struct {
	Code    string `json:"code"`
	Points  int    `json:"points"`
	Correct int    `json:"correct"`
	Total   int    `json:"total"`
	At      int64  `json:"at"`
}

// QuizStats is what the quiz page shows about your rounds.
type QuizStats struct {
	Rounds  int          `json:"rounds"`
	Best    *QuizResult  `json:"best,omitempty"`
	Recent  []QuizResult `json:"recent"`
	Correct int          `json:"correct"`
	Asked   int          `json:"asked"`
}

const quizKeepResults = 200

func quizFile() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "xpmulticrew-companion", "quiz.json"), nil
}

func loadQuizResults() []QuizResult {
	path, err := quizFile()
	if err != nil {
		return []QuizResult{}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return []QuizResult{}
	}
	var out []QuizResult
	if json.Unmarshal(raw, &out) != nil {
		return []QuizResult{}
	}
	return out
}

func saveQuizResult(res QuizResult, now time.Time) (QuizStats, error) {
	if res.Total <= 0 || res.Total > 50 || res.Correct < 0 || res.Correct > res.Total || res.Points < 0 {
		return QuizStats{}, errors.New("invalid quiz result")
	}
	res.At = now.Unix()
	list := append(loadQuizResults(), res)
	if len(list) > quizKeepResults {
		list = list[len(list)-quizKeepResults:]
	}
	path, err := quizFile()
	if err != nil {
		return QuizStats{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return QuizStats{}, err
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return QuizStats{}, err
	}
	if err := os.WriteFile(path+".tmp", raw, 0644); err != nil {
		return QuizStats{}, err
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return QuizStats{}, err
	}
	return quizStats(list), nil
}

func quizStats(list []QuizResult) QuizStats {
	st := QuizStats{Rounds: len(list), Recent: []QuizResult{}}
	for i := range list {
		r := list[i]
		st.Correct += r.Correct
		st.Asked += r.Total
		if st.Best == nil || r.Points > st.Best.Points {
			st.Best = &r
		}
	}
	for i := len(list) - 1; i >= 0 && len(st.Recent) < 5; i-- {
		st.Recent = append(st.Recent, list[i])
	}
	return st
}
