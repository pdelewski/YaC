package campaign

import (
	"fmt"
	"math"
	"sort"
)

// Treaty types.
const (
	TreatyAlliance  = "alliance"      // mutual defence
	TreatyNAP       = "nonaggression" // non-aggression pact
	TreatyGuarantee = "guarantee"     // A guarantees B's independence
)

// Treaty is a political agreement between two nations (Poland or AI powers).
type Treaty struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	A     string `json:"a"`
	B     string `json:"b"`
	Name  string `json:"name"`
	Since string `json:"since"`
	// Against limits an alliance to one enemy (the Polish-Romanian alliance
	// only covers a Soviet attack). Empty: any aggressor.
	Against string `json:"against,omitempty"`
	Secret  bool   `json:"secret,omitempty"`
}

// Has reports whether the treaty binds nation id.
func (t *Treaty) Has(id string) bool { return t.A == id || t.B == id }

// Other returns the other party.
func (t *Treaty) Other(id string) string {
	if t.A == id {
		return t.B
	}
	return t.A
}

// More flags for diplomacy.
const (
	FlagNazi            = "nazi_germany"
	FlagPartitionPact   = "partition_protocol" // Molotov–Ribbentrop secret protocol
	FlagSovietAligned   = "soviet_alignment"
	FlagWilnoCompromise = "wilno_compromise"
)

// powerProfile describes how an AI power behaves towards Poland.
type powerProfile struct {
	Claims      float64 // territorial claims on Poland (adds to hostility)
	Reliability float64 // how much an alliance with it is worth in practice
	Neighbour   bool
	Great       bool
}

var powerProfiles = map[string]powerProfile{
	"GER": {Claims: 30, Reliability: 0.9, Neighbour: true, Great: true},
	"SOV": {Claims: 30, Reliability: 0.8, Neighbour: true, Great: true},
	"FRA": {Reliability: 0.3, Great: true}, // Maginot mentality
	"GBR": {Reliability: 0.2, Great: true},
	"USA": {Reliability: 0.05, Great: true},
	"ITA": {Reliability: 0.2, Great: true},
	"CZE": {Claims: 5, Reliability: 0.7, Neighbour: true},
	"ROU": {Reliability: 0.7, Neighbour: true},
	"LTU": {Claims: 20, Reliability: 0.8, Neighbour: true},
	"LVA": {Reliability: 0.8, Neighbour: true},
	"HUN": {Reliability: 0.5},
	"SWE": {Reliability: 0.1},
	"JPN": {Reliability: 0.2, Great: true},
	"CHN": {Reliability: 0.1},
}

// IntermariumMembers can join a Central European bloc led by Poland.
var IntermariumMembers = []string{"ROU", "CZE", "LTU", "LVA", "HUN"}

func initialTreaties() []*Treaty {
	return []*Treaty{
		{ID: "t-fra-pol", Type: TreatyAlliance, A: "POL", B: "FRA", Name: "Franco-Polish Alliance", Since: "Feb 1921", Against: "GER"},
		{ID: "t-pol-rou", Type: TreatyAlliance, A: "POL", B: "ROU", Name: "Polish-Romanian Alliance", Since: "Mar 1921", Against: "SOV"},
		{ID: "t-fra-gbr", Type: TreatyAlliance, A: "FRA", B: "GBR", Name: "Entente", Since: "1904"},
		{ID: "t-fra-cze", Type: TreatyAlliance, A: "FRA", B: "CZE", Name: "Franco-Czechoslovak Alliance", Since: "1924", Against: "GER"},
	}
}

// treaty returns the treaty of a type between a and b, if any.
func (c *Campaign) treaty(a, b, typ string) *Treaty {
	for _, t := range c.Treaties {
		if t.Type == typ && t.Has(a) && t.Has(b) {
			return t
		}
	}
	return nil
}

func (c *Campaign) allied(a, b string) bool { return c.treaty(a, b, TreatyAlliance) != nil }

func (c *Campaign) addTreaty(typ, a, b, name, against string) *Treaty {
	if t := c.treaty(a, b, typ); t != nil {
		return t
	}
	t := &Treaty{ID: c.newID("t"), Type: typ, A: a, B: b, Name: name, Since: c.Date.String(), Against: against}
	c.Treaties = append(c.Treaties, t)
	return t
}

func (c *Campaign) removeTreaty(t *Treaty) {
	for i, x := range c.Treaties {
		if x == t {
			c.Treaties = append(c.Treaties[:i], c.Treaties[i+1:]...)
			return
		}
	}
}

// controller returns who controls a nation (itself unless annexed).
func (c *Campaign) controller(id string) string {
	if to, ok := c.Control[id]; ok {
		return to
	}
	return id
}

// Hostility of an AI power towards Poland, 0..100+.
func (c *Campaign) Hostility(id string) float64 {
	n := c.Nations[id]
	if n == nil || c.controller(id) != id {
		return 0
	}
	if c.allied(c.me(), id) {
		return 0
	}
	h := -n.Relations + c.profile(id).Claims
	if id == "GER" && c.Flags[FlagNazi] {
		h += 20
	}
	if id == "SOV" && c.Flags[FlagPartitionPact] && c.polish() {
		h += 40
	}
	if id == "LTU" && c.Flags[FlagWilnoCompromise] {
		h -= 20
	}
	if c.treaty(c.me(), id, TreatyNAP) != nil {
		h -= 40
	}
	return clamp(h, 0, 100)
}

// Deterrence is Poland's effective strength against an attack by id:
// its own forces plus what its allies would realistically contribute.
func (c *Campaign) Deterrence(id string) float64 {
	d := c.warPower()
	for _, t := range c.Treaties {
		if !t.Has(c.me()) {
			continue
		}
		ally := t.Other(c.me())
		if ally == id || c.allied(ally, id) || c.controller(ally) != ally {
			continue
		}
		if t.Against != "" && t.Against != id {
			continue
		}
		weight := 0.0
		switch {
		case t.Type == TreatyAlliance:
			weight = c.reliability(ally)
		case t.Type == TreatyGuarantee && t.B == c.me():
			weight = c.reliability(ally) * 0.6
		}
		d += c.Nations[ally].MilitaryStock * weight
	}
	if c.Tech.Researched["nuclear_weapon"] {
		if c.nuclearPower(id) {
			d *= 2 // mutual deterrence
		} else {
			d *= 5 // nobody invades a nuclear power lightly
		}
	} else {
		// A nuclear ally's umbrella.
		for _, t := range c.Treaties {
			if t.Has(c.me()) && t.Other(c.me()) == "USA" && c.Flags[FlagUSBomb] &&
				(t.Type == TreatyAlliance || t.Type == TreatyGuarantee) {
				d *= 1.8
				break
			}
		}
	}
	return d
}

// nuclearPower reports whether an AI nation has the bomb.
func (c *Campaign) nuclearPower(id string) bool {
	return id == "USA" && c.Flags[FlagUSBomb] || id == "SOV" && c.Flags[FlagSovietBomb] && !c.Flags[FlagSovietDefeated]
}

// attackForce is the strength id can bring against Poland, with partners.
func (c *Campaign) attackForce(id string) float64 {
	f := c.Nations[id].MilitaryStock * (1 - c.farEastShare(id))
	if c.aiAtWar(id) && !c.AtWar(id) {
		f *= 0.3 // busy elsewhere
	}
	if c.nuclearPower(id) && !c.Tech.Researched["nuclear_weapon"] {
		f *= 1.3 // nuclear blackmail
	}
	if c.Flags[FlagPartitionPact] && (id == "GER" || id == "SOV") && c.polish() {
		other := map[string]string{"GER": "SOV", "SOV": "GER"}[id]
		f += c.Nations[other].MilitaryStock * 0.5
	}
	return f
}

// ready reports whether a power is willing to go to war at all.
func (c *Campaign) ready(id string) bool {
	if !c.polish() {
		return c.readyAgainst(id)
	}
	switch id {
	case "GER":
		return c.Flags[FlagNazi] && !c.Date.Before(1938, 10)
	case "SOV":
		// Stalin attacks only in partnership, against a Poland already at
		// war, or once the post-war order lets him.
		return c.Flags[FlagPartitionPact] || c.AtWar("GER") || !c.Date.Before(1944, 1)
	}
	return false
}

// ThreatView summarises the danger from one power.
type ThreatView struct {
	Nation     string  `json:"nation"`
	Hostility  float64 `json:"hostility"`
	Force      float64 `json:"force"`
	Deterrence float64 `json:"deterrence"`
	Ratio      float64 `json:"ratio"`
	Tension    float64 `json:"tension"`
	Assessment string  `json:"assessment"`
}

// Threats lists the powers that could attack Poland.
func (c *Campaign) Threats() []ThreatView {
	var out []ThreatView
	for _, id := range c.pack().Threats {
		if c.Nations[id] == nil || c.controller(id) != id {
			continue
		}
		t := ThreatView{Nation: id, Hostility: c.Hostility(id), Force: c.attackForce(id),
			Deterrence: c.Deterrence(id), Tension: c.Tension[id]}
		t.Ratio = t.Force / math.Max(t.Deterrence, 1)
		switch {
		case t.Hostility < 20:
			t.Assessment = "No threat"
		case t.Tension >= 70:
			t.Assessment = "Preparing for war"
		case t.Tension >= 30:
			t.Assessment = "Rising danger"
		case t.Ratio > 1.5:
			t.Assessment = "Hostile and stronger"
		default:
			t.Assessment = "Hostile but deterred"
		}
		out = append(out, t)
	}
	return out
}

// warThreshold: a hostile power prepares for war when its force exceeds
// Poland's deterrence by this factor.
const warThreshold = 1.25

// truceMonths: how long a power keeps a peace it signed with the player
// before it may prepare a new war against them.
const truceMonths = 36

// inTruce: the power signed a peace with the player less than three years ago.
func (c *Campaign) inTruce(id string) bool { return c.Turn < c.Truce[id] }

// diplomacyTick runs AI diplomacy for one month: tension towards Poland.
func (c *Campaign) diplomacyTick() {
	if c.Tension == nil {
		c.Tension = map[string]float64{}
	}
	if c.Control == nil { // saves from before phase 5
		c.Control = map[string]string{}
		c.Treaties = initialTreaties()
	}
	for _, t := range c.Threats() {
		old := c.Tension[t.Nation]
		v := old
		// Moscow, having chosen to wait while Poland fights Germany, waits
		// for the collapse (war.go) rather than for an ultimatum.
		waits := t.Nation == "SOV" && c.Flags["stalin_waits"] && c.AtWar("GER")
		if c.ready(t.Nation) && t.Hostility >= 30 && t.Ratio > warThreshold && !c.inTruce(t.Nation) && !waits {
			v += math.Min(12, 6*(t.Ratio-warThreshold)+t.Hostility/12)
		} else {
			v -= 3
		}
		v = clamp(v, 0, 100)
		c.Tension[t.Nation] = v
		name := c.Nations[t.Nation].Name
		if old < 30 && v >= 30 {
			c.logf("warning", "%s is making threats: its press attacks Poland, troops move to the border.", name)
		}
		if old < 70 && v >= 70 {
			c.logf("warning", "%s is preparing for war. Allies or a much stronger army could still deter it.", name)
		}
	}
}

// DiplomacyResult is the answer to a diplomatic proposal.
type DiplomacyResult struct {
	Accepted bool   `json:"accepted"`
	Message  string `json:"message"`
}

// treatyScore is how willing partner is to sign a treaty of the given type.
func (c *Campaign) treatyScore(id, typ string) (float64, string) {
	n := c.Nations[id]
	prof := c.profile(id)
	p := c.Player()
	score := n.Relations

	// Shared enemies make allies.
	if n.Relations > -20 {
		score += c.sharedThreat(id)
	}
	// Weak partners are not worth an alliance for a great power.
	score += 20*math.Min(1, p.MilitaryStock/math.Max(n.MilitaryStock, 1)) - 10
	// Ideology: whether the two governments can stand each other.
	score += campAffinity(c.camp(c.me()), c.camp(id))
	if id == "SOV" && c.Flags[FlagSovietInfluence] {
		score += 15
	}
	// Conflicting commitments: no one allies with an ally of its enemy,
	// and an ally of its old rival makes it wary.
	if typ == TreatyAlliance {
		for _, other := range c.NationOrder {
			if other == id || other == c.me() || c.Nations[other] == nil || !c.allied(c.me(), other) {
				continue
			}
			if c.aiWarBetween(id, other) != nil || c.rivals(id, other) && prof.Great && c.profile(other).Great {
				return -100, fmt.Sprintf("%s will not ally with %s while %s is allied with %s.", n.Name, c.playerName(), c.playerName(), c.Nations[other].Name)
			}
			if c.rivals(id, other) {
				score -= 15
			}
		}
		if id == "GER" && c.polish() && !c.Flags[FlagGermanAligned] && n.Relations < 60 {
			return -100, "Germany wants Danzig and a road across the corridor before any alliance."
		}
		if id == "LTU" && c.polish() && !c.Flags[FlagWilnoCompromise] {
			return -100, "Lithuania will not even talk while Wilno is Polish. A compromise over Wilno is needed first."
		}
	}
	if typ == TreatyGuarantee && (!prof.Great || prof.Neighbour) {
		return -100, "Only great powers give guarantees."
	}
	return score, ""
}

// Willingness returns how willing id is to sign, the score it needs, and a
// reason if it refuses outright.
func (c *Campaign) Willingness(id, typ string) (score, need float64, reason string) {
	score, reason = c.treatyScore(id, typ)
	need = map[string]float64{TreatyNAP: 0, TreatyAlliance: 45, TreatyGuarantee: 50}[typ]
	if typ == TreatyGuarantee {
		danger := false
		for _, x := range c.NationOrder {
			if x != c.me() && x != id && c.Hostility(x) >= 40 && c.profile(x).Great {
				danger = true
			}
		}
		if !danger {
			need += 30 // no visible danger, no reason to commit
		}
	}
	if typ == TreatyNAP && c.Tension[id] >= 70 {
		reason = c.Nations[id].Name + " has already decided on war."
		score = -100
	}
	return score, need, reason
}

// ProposeTreaty asks an AI power for an alliance, a non-aggression pact or a guarantee.
func (c *Campaign) ProposeTreaty(id, typ string) (*DiplomacyResult, error) {
	n := c.Nations[id]
	if n == nil || n.IsPlayer {
		return nil, ErrUnknownNation
	}
	if c.controller(id) != id {
		return nil, &ActionError{n.Name + " no longer exists as an independent state."}
	}
	if typ != TreatyAlliance && typ != TreatyNAP && typ != TreatyGuarantee {
		return nil, &ActionError{"Unknown treaty type."}
	}
	old := c.treaty(c.me(), id, typ)
	if old != nil && (typ != TreatyAlliance || old.Against == "") {
		return nil, &ActionError{"That treaty is already in force."}
	}
	if c.Negotiations[id] >= maxNegotiationsPerTurn {
		return &DiplomacyResult{Message: fmt.Sprintf("The %s delegation needs time to consult its government. Try again next month.", n.Name)}, nil
	}
	c.Negotiations[id]++
	score, need, reason := c.Willingness(id, typ)
	if score < need {
		if reason == "" {
			reason = fmt.Sprintf("%s declines (willingness %.0f, needs %.0f). Better relations, a stronger army or a common enemy would help.", n.Name, score, need)
		}
		c.changeRelations(id, -1, 0)
		return &DiplomacyResult{Message: reason}, nil
	}
	if old != nil {
		c.removeTreaty(old) // a limited alliance becomes a full one
	}
	var name, against string
	switch typ {
	case TreatyNAP:
		name = fmt.Sprintf("%s-%s Non-Aggression Pact", c.playerAdj(), adjective(id))
	case TreatyGuarantee:
		name = fmt.Sprintf("%s guarantee of %s", adjective(id), c.playerName())
	default:
		name = fmt.Sprintf("%s-%s Alliance", c.playerAdj(), adjective(id))
	}
	t := c.addTreaty(typ, c.me(), id, name, against)
	if typ == TreatyGuarantee {
		t.A, t.B = id, c.me()
	}
	c.onTreatySigned(t)
	return &DiplomacyResult{Accepted: true, Message: name + " signed."}, nil
}

func adjective(id string) string {
	m := map[string]string{"POL": "Polish", "GER": "German", "SOV": "Soviet", "FRA": "French", "GBR": "British", "USA": "American",
		"ITA": "Italian", "CZE": "Czechoslovak", "ROU": "Romanian", "LTU": "Lithuanian", "LVA": "Latvian",
		"HUN": "Hungarian", "SWE": "Swedish", "JPN": "Japanese", "CHN": "Chinese"}
	if a, ok := m[id]; ok {
		return a
	}
	return id
}

// onTreatySigned applies the side effects of a new Polish treaty.
func (c *Campaign) onTreatySigned(t *Treaty) {
	partner := t.Other(c.me())
	c.changeRelations(partner, 10, 8)
	switch t.Type {
	case TreatyNAP:
		if partner == "GER" {
			c.Flags[FlagGermanPact] = true
		}
		if partner == "SOV" {
			c.Flags[FlagSovietPact] = true
		}
	case TreatyAlliance:
		// The partner's rivals take note.
		for _, x := range c.NationOrder {
			if x != partner && x != c.me() && c.Nations[x] != nil && c.rivals(partner, x) {
				c.changeRelations(x, -20, -15)
			}
		}
		switch partner {
		case "GER":
			c.Flags[FlagGermanAligned] = true
			c.changeRelations("GBR", -10, -5)
		case "SOV":
			c.Flags[FlagSovietAligned] = true
			c.Flags[FlagSovietInfluence] = true
			if c.polish() {
				c.Player().Stability -= 8
				c.logf("politics", "The Soviet alliance requires transit rights for the Red Army. The Church and the nationalists are outraged.")
			}
		}
	}
	c.logf("diplomacy", "%s signed.", t.Name)
}

// CancelTreaty denounces a Polish treaty.
func (c *Campaign) CancelTreaty(id string) error {
	for _, t := range c.Treaties {
		if t.ID != id {
			continue
		}
		if !t.Has(c.me()) {
			return &ActionError{c.playerName() + " is not a party to that treaty."}
		}
		partner := t.Other(c.me())
		c.removeTreaty(t)
		c.changeRelations(partner, -35, -20)
		for _, other := range c.NationOrder {
			if other != c.me() && other != partner {
				c.changeRelations(other, -3, -1) // the player's word is worth less
			}
		}
		switch {
		case t.Type == TreatyAlliance && partner == "GER":
			c.Flags[FlagGermanAligned] = false
		case t.Type == TreatyAlliance && partner == "SOV":
			c.Flags[FlagSovietAligned] = false
		case t.Type == TreatyNAP && partner == "GER":
			c.Flags[FlagGermanPact] = false
		case t.Type == TreatyNAP && partner == "SOV":
			c.Flags[FlagSovietPact] = false
		}
		c.logf("diplomacy", "%s denounces the %s.", c.playerName(), t.Name)
		return nil
	}
	return &ActionError{"Unknown treaty."}
}

// DiplomaticAction is a one-off diplomatic initiative.
func (c *Campaign) DiplomaticAction(action, id string) error {
	p := c.Player()
	switch action {
	case "mission":
		n := c.Nations[id]
		if n == nil || n.IsPlayer {
			return ErrUnknownNation
		}
		const cost = 10
		if p.Treasury < cost {
			return &ActionError{"A diplomatic mission costs 10 mln zł from the treasury."}
		}
		if c.Negotiations[id] >= maxNegotiationsPerTurn {
			return &ActionError{"Enough visits for this month."}
		}
		c.Negotiations[id]++
		p.Treasury -= cost
		c.changeRelations(id, 5, 1.5)
		c.logf("diplomacy", "A diplomatic mission to %s improves relations.", n.Name)
	case "wilno_compromise":
		if !c.polish() {
			return &ActionError{"Wilno is a quarrel between Poland and Lithuania."}
		}
		if c.Flags[FlagWilnoCompromise] {
			return &ActionError{"Already offered."}
		}
		c.Flags[FlagWilnoCompromise] = true
		c.changeRelations("LTU", 50, 45)
		p.Stability -= 6
		c.Politics.Support["endecja"] += 0.02
		for _, pr := range c.Provinces {
			if pr.Name == "Wilno Land" {
				pr.Loyalty -= 10
			}
		}
		c.logf("diplomacy", "Poland offers Lithuania autonomy for the Wilno region and free use of the Niemen. Kaunas opens relations.")
	default:
		return &ActionError{"Unknown action."}
	}
	p.Stability = clamp(p.Stability, 0, 100)
	return nil
}

// Alignment describes Poland's diplomatic camp.
func (c *Campaign) Alignment() string {
	switch {
	case c.allied(c.me(), "GER"):
		return "German bloc"
	case c.allied(c.me(), "SOV"):
		return "Soviet bloc"
	}
	members := 0
	for _, m := range IntermariumMembers {
		if t := c.treaty(c.me(), m, TreatyAlliance); t != nil && t.Against == "" && c.controller(m) == m {
			members++
		}
	}
	if members >= 3 {
		return "Intermarium"
	}
	if c.allied(c.me(), "FRA") {
		return "French alliance system"
	}
	return "Independent"
}

// IntermariumStrength is the combined military of Poland and its bloc.
func (c *Campaign) IntermariumStrength() float64 {
	s := c.Player().MilitaryStock
	for _, m := range IntermariumMembers {
		if c.allied(c.me(), m) && c.controller(m) == m {
			s += c.Nations[m].MilitaryStock
		}
	}
	return s
}

// annex hands a nation to another (Anschluss, Prague).
func (c *Campaign) annex(victim, by string, share float64) {
	c.Control[victim] = by
	v, a := c.Nations[victim], c.Nations[by]
	if v == nil || a == nil {
		return
	}
	a.BaseGDP += v.BaseGDP * share
	a.GDP += v.GDP * share
	a.Population += v.Population * share
	a.MilitaryStock += v.MilitaryStock * share * 0.5
	v.MilitaryStock = 0
	for _, t := range append([]*Treaty(nil), c.Treaties...) {
		if t.Has(victim) {
			c.removeTreaty(t)
		}
	}
	if v.Relations > 0 && victim != "AUT" {
		c.Player().Stability -= 3
	}
}

// TreatyList returns the treaties sorted with Polish ones first.
func (c *Campaign) TreatyList() []*Treaty {
	out := append([]*Treaty(nil), c.Treaties...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Has(c.me()) && !out[j].Has(c.me()) })
	return out
}
