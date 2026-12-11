package campaign

import (
	"math"
)

// Goal is a scenario objective. Goals are tracked automatically; a goal
// with a deadline fails if it is not achieved by then.
type Goal struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Deadline (optional): the goal must be met by this date.
	DeadlineYear  int `json:"deadline_year,omitempty"`
	DeadlineMonth int `json:"deadline_month,omitempty"`
	// At: the goal is judged on this date only (e.g. "independent in 1946").
	AtDate bool                   `json:"at_date,omitempty"`
	check  func(c *Campaign) bool // is the goal met now?
}

func (c *Campaign) controlsRegion(name string) bool {
	for i, r := range c.Regions {
		if r.Name == name && c.regionController(i) == c.me() {
			return true
		}
	}
	return false
}

// Goals are the scenario's objectives, one per strategy the campaign is
// meant to test.
var Goals = []Goal{
	{ID: "stable_currency", Name: "Sound money", Description: "Introduce a stable currency before 1925.",
		DeadlineYear: 1925, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Player().CurrencyReformed }},
	{ID: "miracle", Name: "Economic miracle", Description: "Reach a GDP per capita of 1,400 zł (1927 prices) before September 1939. Historically: about 950.",
		DeadlineYear: 1939, DeadlineMonth: 9,
		check: func(c *Campaign) bool { p := c.Player(); return p.GDP/p.Population >= 1400 }},
	{ID: "democracy", Name: "The Republic endures", Description: "Be a democracy with stability of at least 50 in August 1939.",
		DeadlineYear: 1939, DeadlineMonth: 8, AtDate: true,
		check: func(c *Campaign) bool { return c.Politics.Regime == RegimeDemocracy && c.Player().Stability >= 50 }},
	{ID: "intermarium", Name: "Intermarium", Description: "Lead a Central European bloc of at least three full allies before 1940.",
		DeadlineYear: 1940, DeadlineMonth: 1,
		check: func(c *Campaign) bool { return c.Alignment() == "Intermarium" }},
	{ID: "polish_bomb", Name: "Polish bomb", Description: "Build a nuclear weapon before September 1939.",
		DeadlineYear: 1939, DeadlineMonth: 9,
		check: func(c *Campaign) bool { return c.Tech.Researched["nuclear_weapon"] }},
	{ID: "deterrence", Name: "Deterrence", Description: "Avoid a German invasion through 1941 without becoming Germany's ally.",
		DeadlineYear: 1942, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool {
			return !c.GameOver && !c.Flags[FlagFoughtGermany] && !c.wasAtWarWith("GER") && !c.allied(c.me(), "GER")
		}},
	{ID: "survive_1939", Name: "Not lost in 1939", Description: "Remain independent on 1 January 1940.",
		DeadlineYear: 1940, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool { return !c.GameOver }},
	{ID: "survive_war", Name: "Through the storm", Description: "Remain independent on 1 January 1946.",
		DeadlineYear: 1946, DeadlineMonth: 1, AtDate: true,
		check: func(c *Campaign) bool { return !c.GameOver }},
	{ID: "eastern_lands", Name: "Eastern march", Description: "Hold Kiev (the alliance-with-Germany road).",
		check: func(c *Campaign) bool { return c.controlsRegion("Kiev") }},
	{ID: "western_lands", Name: "Western lands", Description: "Hold Silesia or Pomerania (the anti-German road).",
		check: func(c *Campaign) bool { return c.controlsRegion("Silesia") || c.controlsRegion("Pomerania") }},
	{ID: "nato", Name: "Anchored in the West", Description: "Join NATO.",
		check: func(c *Campaign) bool { return c.Flags[FlagNATO] }},
	{ID: "rich", Name: "Rich country", Description: "Reach a GDP per capita of 5,000 zł (1927 prices).",
		check: func(c *Campaign) bool { p := c.Player(); return p.GDP/p.Population >= 5000 }},
	{ID: "great_power", Name: "Great power", Description: "Have a larger economy than Germany.",
		check: func(c *Campaign) bool {
			return c.Player().GDP > c.Nations["GER"].GDP && c.controller("GER") == "GER"
		}},
}

// GoalStatus is a goal's state for the UI.
type GoalStatus struct {
	Goal
	Status string `json:"status"` // open, achieved, failed
	Date   string `json:"date,omitempty"`
}

// wasAtWarWith checks the log for a war with id (wars end; the log remembers).
func (c *Campaign) wasAtWarWith(id string) bool {
	if c.AtWar(id) {
		return true
	}
	return c.WarHistory[id] > 0
}

// checkGoals updates achievements; called at the end of every turn.
func (c *Campaign) checkGoals() {
	if c.Achievements == nil {
		c.Achievements = map[string]string{}
	}
	for _, g := range c.goals() {
		if _, done := c.Achievements[g.ID]; done {
			continue
		}
		if c.GameOver {
			c.Achievements[g.ID] = "failed" // nothing more can be achieved
			continue
		}
		deadline := g.DeadlineYear > 0
		past := deadline && !c.Date.Before(g.DeadlineYear, g.DeadlineMonth)
		if g.AtDate {
			if !past {
				continue
			}
			if g.check(c) {
				c.Achievements[g.ID] = c.Date.String()
				c.logf("goal", "Goal achieved: %s.", g.Name)
			} else {
				c.Achievements[g.ID] = "failed"
			}
			continue
		}
		if past {
			c.Achievements[g.ID] = "failed"
			continue
		}
		if g.check(c) {
			c.Achievements[g.ID] = c.Date.String()
			c.logf("goal", "Goal achieved: %s.", g.Name)
		}
	}
}

// GoalStatuses lists all goals with their state.
func (c *Campaign) GoalStatuses() []GoalStatus {
	out := make([]GoalStatus, 0, len(c.goals()))
	for _, g := range c.goals() {
		s := GoalStatus{Goal: g, Status: "open"}
		if v, ok := c.Achievements[g.ID]; ok {
			if v == "failed" {
				s.Status = "failed"
			} else {
				s.Status, s.Date = "achieved", v
			}
		}
		out = append(out, s)
	}
	return out
}

// Report summarises the campaign so far (shown at the end, or any time).
type Report struct {
	Start          string       `json:"start"`
	Date           string       `json:"date"`
	Years          float64      `json:"years"`
	Over           bool         `json:"over"`
	Verdict        string       `json:"verdict"`
	GDP            float64      `json:"gdp"`
	GDPPerCap      float64      `json:"gdp_per_cap"`
	PeakGDP        float64      `json:"peak_gdp"`
	Population     float64      `json:"population"`
	Military       float64      `json:"military"`
	Alignment      string       `json:"alignment"`
	Regime         string       `json:"regime"`
	Territory      float64      `json:"territory"` // share of 1921 provinces held
	Gains          []string     `json:"gains"`
	Losses         []string     `json:"losses"`
	Wars           int          `json:"wars"`
	Techs          int          `json:"techs"`
	Benchmarks     []Benchmark  `json:"benchmarks"`
	Goals          []GoalStatus `json:"goals"`
	GoalsAchieved  int          `json:"goals_achieved"`
	Score          float64      `json:"score"`
	NotableChoices []string     `json:"notable_choices"`
}

// Benchmark compares the player's Poland with the historical one.
type Benchmark struct {
	Label      string  `json:"label"`
	Player     float64 `json:"player"`
	Historical float64 `json:"historical"`
}

// historical values in the model's units (GDP in mln zł at 1927 prices,
// per-capita in zł), calibrated on the passive run that tracks history.
var historicalBenchmarks = []struct {
	label     string
	year      int
	gdp, pcap float64
}{
	{"GDP 1929", 1929, 27000, 860},
	{"GDP 1933", 1933, 21500, 650},
	{"GDP 1938", 1938, 31500, 900},
}

// MakeReport builds the campaign report.
func (c *Campaign) MakeReport() *Report {
	p := c.Player()
	r := &Report{Start: "Jan 1921", Date: c.Date.String(), Over: c.GameOver,
		GDP: p.GDP, GDPPerCap: p.GDP / p.Population, Population: p.Population,
		Military: c.warPower(), Alignment: c.Alignment(), Regime: c.Politics.Regime,
		Gains: []string{}, Losses: []string{}, NotableChoices: []string{}}
	r.Years = float64(c.Date.Index()-Date{1921, 1}.Index()) / 12
	for _, h := range c.History {
		r.PeakGDP = math.Max(r.PeakGDP, h.GDP)
	}
	held := 0
	for _, pr := range c.Provinces {
		if c.regionController(pr.Region) == c.me() {
			held++
		} else {
			r.Losses = append(r.Losses, pr.Name)
		}
	}
	if len(c.Provinces) > 0 {
		r.Territory = float64(held) / float64(len(c.Provinces))
	}
	for i, reg := range c.Regions {
		if reg.Owner != c.me() && c.regionController(i) == c.me() && c.Annexed[i] {
			r.Gains = append(r.Gains, reg.Name)
		}
	}
	for _, n := range c.WarHistory {
		r.Wars += n
	}
	for _, done := range c.Tech.Researched {
		if done {
			r.Techs++
		}
	}
	for _, b := range historicalBenchmarks {
		if !c.polish() {
			break // Poland's history
		}
		for _, h := range c.History {
			if h.Date == "Jan "+itoa(b.year+1) || h.Date == "Dec "+itoa(b.year) {
				r.Benchmarks = append(r.Benchmarks, Benchmark{b.label, h.GDP, b.gdp})
				break
			}
		}
	}
	r.Goals = c.GoalStatuses()
	for _, g := range r.Goals {
		if g.Status == "achieved" {
			r.GoalsAchieved++
		}
	}
	for _, f := range []struct{ flag, text string }{
		{FlagCurrencyReform, "Currency reform"}, {FlagSanation, "Sanation regime"}, {FlagCOP, "Central Industrial Region"},
		{FlagGermanAligned, "Alignment with Germany"}, {FlagSovietAligned, "Alliance with the USSR"},
		{FlagZaolzie, "Took Zaolzie"}, {FlagWilnoCompromise, "Wilno compromise"}, {FlagMarshall, "Marshall Plan"},
		{FlagNATO, "NATO"}, {FlagEEC, "European Community"},
	} {
		if c.Flags[f.flag] {
			r.NotableChoices = append(r.NotableChoices, f.text)
		}
	}
	// Score: years of independence, prosperity relative to history, goals.
	r.Score = math.Round(r.Years*10 + r.GDPPerCap/20 + float64(r.GoalsAchieved)*50 + r.Territory*100)
	switch {
	case c.GameOver && c.Date.Before(1940, 1):
		r.Verdict = "Poland fell as it did in history — or sooner. The interwar choices did not change its fate."
	case c.GameOver && c.Date.Before(1946, 1):
		r.Verdict = "Poland held out longer than in history but did not survive the war."
	case c.GameOver:
		r.Verdict = "Poland survived the Second World War but lost its independence later."
	case !c.Date.Before(1946, 1):
		r.Verdict = "Poland came through the Second World War as an independent state — an alternative history."
	case !c.Date.Before(1940, 1):
		r.Verdict = "Poland is still independent after 1939 — history has already changed."
	default:
		r.Verdict = "The story is still being written."
	}
	return r
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
