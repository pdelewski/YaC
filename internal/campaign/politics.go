package campaign

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Regime types.
const (
	RegimeDemocracy     = "democracy"
	RegimeAuthoritarian = "authoritarian" // Sanation-style "guided democracy"
	RegimeDictatorship  = "dictatorship"
)

// Party is a political party.
type Party struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Ideology    string `json:"ideology"`
	Color       string `json:"color"`
	Description string `json:"description"`
	// Bloc: right, centre, left, minority, far_left, state (Piłsudski camp).
	Bloc string `json:"bloc"`
}

// Parties of interwar Poland.
var Parties = []Party{
	{"endecja", "National Democrats", "nationalist", "#3a5a9a", "Polish nationalism, assimilation of minorities, Catholic, pro-French.", "right"},
	{"chadecja", "Christian Democrats", "christian-democratic", "#7a6aa0", "Catholic social teaching, moderate.", "centre"},
	{"peasant", "Peasant Party", "agrarian", "#4f8a3c", "Land reform and the interests of the peasant majority.", "centre"},
	{"pps", "Polish Socialist Party", "socialist", "#c0392b", "Workers' rights, social insurance, tolerance for minorities.", "left"},
	{"minorities", "Bloc of National Minorities", "minority rights", "#c9a227", "Ukrainian, Jewish, Belarusian and German parties: autonomy and equal rights.", "minority"},
	{"sanacja", "Piłsudski camp (Sanation)", "statist", "#8a5a2a", "Strong state, strong army, 'moral sanation' of politics.", "state"},
	{"communists", "Communist Party", "communist", "#7a0f0f", "Revolution and union with Soviet Russia. Illegal.", "far_left"},
}

var partyByID = func() map[string]*Party {
	m := map[string]*Party{}
	for i := range Parties {
		m[Parties[i].ID] = &Parties[i]
	}
	return m
}()

// Policy options.
var PolicyOptions = map[string][]string{
	"land_reform": {"none", "moderate", "radical"},
	"minorities":  {"assimilation", "tolerance", "autonomy"},
	"labour":      {"liberal", "social"},
	"press":       {"free", "censored"},
}

// Politics is the domestic political state.
type Politics struct {
	Regime       string             `json:"regime"`
	Support      map[string]float64 `json:"support"` // popular support, sums to 1
	Seats        map[string]float64 `json:"seats"`   // share of seats after the last election
	Government   []string           `json:"government"`
	Policies     map[string]string  `json:"policies"`
	Legitimacy   float64            `json:"legitimacy"`   // 0..100
	ArmyLoyalty  float64            `json:"army_loyalty"` // 0..100
	NextElection Date               `json:"next_election"`
	Patience     int                `json:"patience"` // months the coalition tolerates broken demands
	LastElection string             `json:"last_election"`
	Options      [][]string         `json:"coalition_options,omitempty"`
	Unrest       float64            `json:"unrest"` // share of revenue lost to unrest in disloyal provinces
}

// newPoliticsFor: the government of a nation other than Poland in 1921.
func newPoliticsFor(pk *nationPack) Politics {
	p := newPolitics()
	p.Regime = pk.Regime
	p.Support = map[string]float64{}
	for k, v := range pk.Support {
		p.Support[k] = v
	}
	p.Government = append([]string(nil), pk.Government...)
	p.NextElection = pk.NextElection
	switch pk.Regime {
	case RegimeDictatorship:
		p.Legitimacy, p.ArmyLoyalty = 45, 75
		p.Policies["press"] = "censored"
		p.Policies["minorities"] = "autonomy" // korenizatsiya
		p.Policies["labour"] = "social"
	default:
		p.Legitimacy = 60
	}
	return p
}

func newPolitics() Politics {
	return Politics{
		Regime: RegimeDemocracy,
		Support: map[string]float64{
			"endecja": 0.28, "chadecja": 0.08, "peasant": 0.24, "pps": 0.11,
			"minorities": 0.17, "sanacja": 0.10, "communists": 0.02,
		},
		Government:   []string{"peasant", "endecja", "chadecja"},
		Policies:     map[string]string{"land_reform": "moderate", "minorities": "tolerance", "labour": "liberal", "press": "free"},
		Legitimacy:   55,
		ArmyLoyalty:  70,
		NextElection: Date{1922, 11},
		Patience:     6,
	}
}

// Demand is a coalition partner's condition for staying in government.
type Demand struct {
	Party string `json:"party"`
	Text  string `json:"text"`
	Met   bool   `json:"met"`
}

// Demands lists what the governing parties require and whether it is met.
func (c *Campaign) Demands() []Demand {
	pol := &c.Politics
	b := c.Player().Budget.Shares
	var out []Demand
	add := func(party, text string, met bool) { out = append(out, Demand{party, text, met}) }
	for _, p := range pol.Government {
		switch p {
		case "endecja":
			add(p, "No minority autonomy", pol.Policies["minorities"] != "autonomy")
			add(p, "Military ≥ 25% of the budget", b.Military >= 0.25-1e-9)
		case "chadecja":
			add(p, "No radical land reform", pol.Policies["land_reform"] != "radical")
		case "peasant":
			add(p, "Land reform (moderate or radical)", pol.Policies["land_reform"] != "none")
		case "pps":
			add(p, "Social labour law", pol.Policies["labour"] == "social")
			add(p, "Administration & social ≥ 28% of the budget", b.Administration >= 0.28-1e-9)
		case "minorities":
			add(p, "No assimilation policy", pol.Policies["minorities"] != "assimilation")
		case "sanacja":
			add(p, "Military ≥ 30% of the budget", b.Military >= 0.30-1e-9)
		}
	}
	return out
}

// compatible reports whether two parties can sit in one government.
func compatible(a, b string) bool {
	bad := map[string]bool{
		"endecja|minorities": true, "endecja|communists": true, "endecja|pps": true,
		"chadecja|communists": true, "peasant|communists": true, "sanacja|communists": true,
		"sanacja|endecja": true, "chadecja|minorities": true, "pps|communists": true,
		"minorities|communists": true,
	}
	return !bad[a+"|"+b] && !bad[b+"|"+a]
}

// coalitionOptions lists minimal majority coalitions of compatible parties.
func (c *Campaign) coalitionOptions() [][]string {
	seats := c.Politics.Seats
	ids := []string{}
	for _, p := range Parties {
		if p.ID != "communists" && seats[p.ID] > 0.01 {
			ids = append(ids, p.ID)
		}
	}
	var out [][]string
	for mask := 1; mask < 1<<len(ids); mask++ {
		var set []string
		total := 0.0
		for i, id := range ids {
			if mask&(1<<i) != 0 {
				set = append(set, id)
				total += seats[id]
			}
		}
		if total <= 0.5 {
			continue
		}
		ok := true
		for i := 0; i < len(set) && ok; i++ {
			for j := i + 1; j < len(set); j++ {
				if !compatible(set[i], set[j]) {
					ok = false
					break
				}
			}
		}
		// Minimal: dropping any member loses the majority.
		for _, id := range set {
			if total-seats[id] > 0.5 {
				ok = false
			}
		}
		if ok {
			out = append(out, set)
		}
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) < len(out[j]) })
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

func (c *Campaign) coalitionName(set []string) string {
	names := make([]string, len(set))
	for i, id := range set {
		names[i] = c.partyName(id)
	}
	return strings.Join(names, " + ")
}

// holdElection computes the new parliament and asks the player to form a government.
func (c *Campaign) holdElection(early bool) {
	pol := &c.Politics
	seats := map[string]float64{}
	total := 0.0
	for id, s := range pol.Support {
		v := s
		if id == "communists" {
			v = 0 // illegal party: its voters stay home or vote via front lists
		}
		if pol.Regime == RegimeAuthoritarian && id == "sanacja" {
			v += 0.25 // administrative pressure and a skewed electoral law
		}
		seats[id] = v
		total += v
	}
	for id := range seats {
		seats[id] /= total
	}
	pol.Seats = seats
	pol.LastElection = c.Date.String()
	years := 4
	if pol.Regime == RegimeAuthoritarian {
		years = 5
	}
	pol.NextElection = Date{c.Date.Year + years, c.Date.Month}
	kind := "Parliamentary election"
	if early {
		kind = "Early election"
	}
	parts := []string{}
	for _, p := range c.parties() {
		if seats[p.ID] > 0.005 {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", p.Name, seats[p.ID]*100))
		}
	}
	c.logf("politics", "%s: %s.", kind, strings.Join(parts, ", "))

	pol.Options = c.coalitionOptions()
	if len(pol.Options) == 0 {
		// Hung parliament: a cabinet of experts.
		pol.Government = nil
		c.Player().Stability -= 5
		c.logf("politics", "No majority can be formed; a non-party cabinet of experts takes office.")
		return
	}
	if len(pol.Options) == 1 {
		c.formGovernment(pol.Options[0])
		return
	}
	choices := make([]EventChoice, len(pol.Options))
	for i, o := range pol.Options {
		total := 0.0
		demands := []string{}
		for _, id := range o {
			total += seats[id]
		}
		saved := pol.Government
		pol.Government = o
		for _, d := range c.Demands() {
			demands = append(demands, d.Text)
		}
		pol.Government = saved
		choices[i] = EventChoice{Label: fmt.Sprintf("%s (%.0f%% of seats)", c.coalitionName(o), total*100),
			Effect: "Demands: " + strings.Join(demands, "; ")}
	}
	c.PendingEvents = append(c.PendingEvents, PendingEvent{
		ID: "coalition", Title: kind + " — form a government", Date: c.Date.String(),
		Text:    "Parliament: " + strings.Join(parts, ", ") + ". Which coalition do you ask to form the government? Its parties will hold you to their demands.",
		Choices: choices,
	})
}

func (c *Campaign) formGovernment(set []string) {
	pol := &c.Politics
	pol.Government = set
	pol.Patience = 6
	pol.Options = nil
	c.logf("politics", "New government: %s.", c.coalitionName(set))
}

// politicsTick runs one month of domestic politics.
func (c *Campaign) politicsTick() {
	pol := &c.Politics
	if pol.Support == nil {
		*pol = newPolitics()
	}
	n := c.Player()

	// --- Support drifts with the economy and policies ---------------------
	target := c.supportTarget()
	if c.Flags[FlagSanation] {
		target["sanacja"] += 0.12
		target["endecja"] -= 0.04
		target["peasant"] -= 0.04
		target["pps"] -= 0.04
	}
	bad := math.Max(0, n.Unemployment-0.06)*2 + math.Max(0, math.Min(n.Inflation, 2)-0.1)*0.1
	target["pps"] += bad * 0.4
	target["communists"] += bad * 0.4
	target["peasant"] += bad * 0.2
	for _, g := range pol.Government {
		target[g] -= bad * 0.3 / float64(len(pol.Government))
		target[g] += clamp(n.GDPGrowth, -0.05, 0.05) * 0.5 / float64(len(pol.Government))
	}
	switch pol.Policies["minorities"] {
	case "assimilation":
		target["endecja"] += 0.04
		target["minorities"] += 0.02
	case "autonomy":
		target["endecja"] += 0.03 // backlash
		target["minorities"] -= 0.04
	}
	switch pol.Policies["land_reform"] {
	case "radical":
		target["peasant"] += 0.04
		target["chadecja"] -= 0.02
	case "none":
		target["peasant"] -= 0.03
		target["communists"] += 0.01
	}
	if pol.Policies["labour"] == "social" {
		target["pps"] += 0.03
		target["communists"] -= 0.01
	}
	if c.Flags[FlagGermanAligned] {
		target["endecja"] -= 0.08
		target["sanacja"] += 0.02
	}
	if c.Flags[FlagSovietInfluence] {
		target["communists"] += 0.05
		target["endecja"] += 0.04
	}
	if c.Flags[FlagSovietAligned] {
		target["chadecja"] -= 0.03
		target["endecja"] += 0.04
		target["pps"] += 0.02
	}
	sum := 0.0
	for id := range target {
		target[id] = math.Max(0.005, target[id])
		sum += target[id]
	}
	for id := range pol.Support {
		pol.Support[id] += 0.05 * (target[id]/sum - pol.Support[id])
	}

	// --- Province loyalty and unrest --------------------------------------
	policyFactor := map[string]float64{"assimilation": 1.3, "tolerance": 1.0, "autonomy": 0.55}[pol.Policies["minorities"]]
	unrest := 0.0
	totalPop := math.Max(c.totalPopulation(), 1)
	for _, p := range c.Provinces {
		if c.regionController(p.Region) != c.me() {
			continue
		}
		minority := 0.0
		for _, v := range p.Minorities {
			minority += v
		}
		t := 85 - 80*minority*policyFactor + 10*(p.Literacy-0.5)
		if pol.Policies["land_reform"] == "radical" && p.Partition == PartitionRussian {
			t += 4
		}
		if n.Unemployment > 0.1 {
			t -= 5
		}
		p.Loyalty += 0.04 * (clamp(t, 5, 100) - p.Loyalty)
		if p.Loyalty < 40 {
			unrest += p.Population / totalPop * (40 - p.Loyalty) / 100
		}
	}
	pol.Unrest = unrest

	// --- Legitimacy and army loyalty --------------------------------------
	legT := map[string]float64{RegimeDemocracy: 62, RegimeAuthoritarian: 50, RegimeDictatorship: 35}[pol.Regime]
	if pol.Policies["press"] == "censored" {
		legT -= 8
	}
	if len(pol.Government) == 0 {
		legT -= 10
	}
	pol.Legitimacy += 0.05 * (legT - pol.Legitimacy)
	armyT := 50 + 100*(n.Budget.Shares.Military-0.2)
	if contains(pol.Government, "sanacja") || pol.Regime != RegimeDemocracy {
		armyT += 15
	}
	pol.ArmyLoyalty += 0.05 * (clamp(armyT, 0, 100) - pol.ArmyLoyalty)

	// --- Coalition demands ------------------------------------------------
	broken := 0
	for _, d := range c.Demands() {
		if !d.Met {
			broken++
		}
	}
	if broken > 0 && pol.Regime != RegimeDictatorship {
		pol.Patience--
		n.Stability -= 0.5 * float64(broken)
		if pol.Patience == 2 {
			c.logf("warning", "Government crisis: coalition partners threaten to leave over broken demands.")
		}
		if pol.Patience <= 0 {
			c.logf("politics", "The government has fallen.")
			n.Stability -= 5
			if pol.Regime == RegimeDemocracy {
				pol.NextElection = c.Date.Next().Next()
				pol.Government = nil
			} else {
				pol.Patience = 6 // the regime reshuffles the cabinet
			}
		}
	} else if pol.Patience < 6 {
		pol.Patience++
	}

	// --- Elections --------------------------------------------------------
	if pol.Regime != RegimeDictatorship && !c.Date.Before(pol.NextElection.Year, pol.NextElection.Month) {
		c.holdElection(len(pol.Government) == 0)
	}

	// --- Coup risk --------------------------------------------------------
	if n.Stability < 22 && pol.ArmyLoyalty < 45 && pol.Regime != RegimeDictatorship && c.rng().Float64() < 0.08 {
		pol.Regime = RegimeDictatorship
		pol.Government = []string{"sanacja"}
		pol.Legitimacy -= 15
		n.Stability += 10
		c.changeRelations("FRA", -10, -5)
		c.changeRelations("GBR", -10, -5)
		c.logf("politics", "Military coup! Generals dissolve parliament and rule by decree.")
	}
	n.Stability = clamp(n.Stability, 0, 100)
}

// politicsStability is the political contribution to the stability target.
func (c *Campaign) politicsStability() float64 {
	pol := &c.Politics
	s := (pol.Legitimacy-50)*0.3 - pol.Unrest*60 + pol.Support["communists"]*-40
	if pol.Policies["press"] == "censored" {
		s += 3
	}
	if pol.Policies["labour"] == "social" {
		s += 2
	}
	return s
}

// warWeariness: how much the casualties and the bombing shake the state. A
// dictatorship hides its losses and punishes defeatism — the Reich held
// together until the end; a democracy feels every one.
func (c *Campaign) warWeariness() float64 {
	switch c.Politics.Regime {
	case RegimeDictatorship:
		return 0.5
	case RegimeAuthoritarian:
		return 0.75
	}
	return 1
}

// SetPolicy changes a domestic policy.
func (c *Campaign) SetPolicy(key, value string) error {
	opts, ok := PolicyOptions[key]
	if !ok || !contains(opts, value) {
		return &ActionError{"Unknown policy option."}
	}
	pol := &c.Politics
	if pol.Policies[key] == value {
		return nil
	}
	if key == "press" && value == "free" && pol.Regime == RegimeDictatorship {
		return &ActionError{"A dictatorship cannot allow a free press."}
	}
	pol.Policies[key] = value
	n := c.Player()
	switch key + ":" + value {
	case "land_reform:radical":
		n.Stability -= 3
	case "minorities:assimilation":
		c.changeRelations("GER", -5, -3)
		c.changeRelations("SOV", -3, -2)
		c.changeRelations("LTU", -5, -3)
	case "minorities:autonomy":
		n.Stability -= 2
		c.changeRelations("FRA", 3, 1)
		c.changeRelations("GBR", 3, 1)
	case "press:censored":
		pol.Legitimacy -= 3
	}
	c.logf("politics", "Policy changed: %s → %s.", strings.ReplaceAll(key, "_", " "), value)
	return nil
}

// PoliticalAction is a regime-level decision.
func (c *Campaign) PoliticalAction(action string) error {
	pol := &c.Politics
	n := c.Player()
	switch action {
	case "early_election":
		if pol.Regime == RegimeDictatorship {
			return &ActionError{"There are no elections in a dictatorship."}
		}
		pol.NextElection = c.Date.Next()
		c.logf("politics", "Parliament dissolved: early election next month.")
	case "rule_by_decree":
		if pol.Regime == RegimeDictatorship {
			return &ActionError{"Already ruling by decree."}
		}
		if pol.ArmyLoyalty < 60 {
			return &ActionError{"The army would not back it (army loyalty below 60)."}
		}
		pol.Regime = RegimeDictatorship
		pol.Policies["press"] = "censored"
		pol.Legitimacy -= 15
		n.Stability -= 5
		c.changeRelations("FRA", -8, -4)
		c.changeRelations("GBR", -8, -4)
		c.changeRelations("USA", -5, -2)
		c.logf("politics", "Parliament is dissolved; the government rules by decree.")
	case "authoritarian":
		if pol.Regime != RegimeDemocracy {
			return &ActionError{"Only a democracy can be turned into a guided democracy."}
		}
		if pol.ArmyLoyalty < 50 {
			return &ActionError{"The army would not back it (army loyalty below 50)."}
		}
		pol.Regime = RegimeAuthoritarian
		pol.Legitimacy -= 8
		c.Flags[FlagSanation] = true
		c.logf("politics", "A new constitution strengthens the executive: guided democracy.")
	case "restore_democracy":
		if pol.Regime == RegimeDemocracy {
			return &ActionError{"Poland is already a democracy."}
		}
		pol.Regime = RegimeDemocracy
		pol.Policies["press"] = "free"
		pol.Legitimacy += 10
		n.Stability -= 5
		pol.NextElection = c.Date.Next().Next()
		c.changeRelations("FRA", 8, 4)
		c.changeRelations("GBR", 8, 4)
		c.logf("politics", "Democracy is restored; free elections are called.")
	default:
		return &ActionError{"Unknown action."}
	}
	n.Stability = clamp(n.Stability, 0, 100)
	return nil
}

func (c *Campaign) resolveCoalition(choice int) error {
	pol := &c.Politics
	for i, pe := range c.PendingEvents {
		if pe.ID != "coalition" {
			continue
		}
		if choice < 0 || choice >= len(pol.Options) {
			return ErrUnknownEvent
		}
		c.formGovernment(pol.Options[choice])
		c.PendingEvents = append(c.PendingEvents[:i], c.PendingEvents[i+1:]...)
		return nil
	}
	return ErrUnknownEvent
}
