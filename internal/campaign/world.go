package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// Flags for the world after 1939.
const (
	FlagGermanyDefeated  = "germany_defeated"
	FlagSovietDefeated   = "soviet_union_defeated"
	FlagFoughtGermany    = "fought_germany"
	FlagUSBomb           = "us_bomb"
	FlagPolishNuclearUse = "polish_nuclear_use"
	FlagSovietBomb       = "soviet_bomb"
	FlagNATO             = "nato_member"
	FlagMarshall         = "marshall_plan"
	FlagEEC              = "european_community"
	FlagColdWar          = "cold_war"
	FlagSovietCollapse   = "soviet_collapse"
)

// AIWar is a war between AI powers (Poland may fight the same enemy in its own War).
type AIWar struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	SideA    []string `json:"side_a"` // aggressor side, leader first
	SideB    []string `json:"side_b"`
	Start    string   `json:"start"`
	Months   int      `json:"months"`
	Progress float64  `json:"progress"` // +100: side A wins, −100: side B wins
	// The map: this month's attacks (from, to) and changes of hands.
	Attacks [][2]int `json:"attacks,omitempty"`
	Taken   []string `json:"taken,omitempty"`
	// Theatre: "asia" for the wars of the Far East (fronts east of the
	// Urals, across narrow seas); empty for the others.
	Theatre string `json:"theatre,omitempty"`
}

// remote powers cannot be occupied by a land campaign in this model.
var remote = map[string]bool{"GBR": true, "USA": true, "SWE": false, "JPN": true}

// reliability is how much an alliance with id is worth in practice, by era.
func (c *Campaign) reliability(id string) float64 {
	r := c.profile(id).Reliability
	if !c.Date.Before(1945, 6) {
		switch id {
		case "USA":
			r = 0.7 // the post-war superpower keeps its commitments
		case "GBR":
			r = 0.4
		case "FRA":
			r = 0.4
		}
	}
	return r
}

// aiAtWar reports whether an AI nation is fighting anywhere.
func (c *Campaign) aiAtWar(id string) bool {
	if c.AtWar(id) {
		return true
	}
	for _, w := range c.AIWars {
		if contains(w.SideA, id) || contains(w.SideB, id) {
			return true
		}
	}
	for _, w := range c.Wars {
		if contains(w.Allies, id) {
			return true
		}
	}
	return false
}

// aiMilitaryShareNow adjusts the historical baseline for wars and the post-war order.
func (c *Campaign) aiMilitaryShareNow(id string) float64 {
	if c.controller(id) != id {
		return 0
	}
	if !c.polish() && c.AtWar(id) && c.profile(id).Great {
		if w := c.war("SOV"); id == "SOV" && w != nil && w.Weeks >= 26 {
			return 0.22 // "everything for the front": the evacuated factories produce again in the Urals
		}
		return 0.14 // total war against the player
	}
	if c.aiAtWar(id) {
		switch id {
		case "GER", "SOV":
			return 0.09 // total war
		case "JPN":
			if c.pacificWar() != nil {
				return 0.06
			}
			return 0.045 // the "China incident"
		case "CHN":
			return 0.025
		case "USA", "GBR", "FRA", "ITA", "CZE", "ROU", "HUN":
			return 0.06
		}
		return 0.04
	}
	y := c.Date.Year
	if y >= 1946 {
		switch {
		case id == "GER" && c.Flags[FlagGermanyDefeated]:
			return 0.006
		case id == "SOV" && c.Flags[FlagSovietCollapse]:
			return 0.01
		case id == "SOV":
			return 0.03
		case id == "USA" && c.Flags[FlagColdWar]:
			return 0.02
		case id == "USA":
			return 0.012
		case id == "GBR" || id == "FRA":
			return 0.015
		}
		return 0.01
	}
	return c.armsRace(id, aiMilitaryShare(id, c.Date))
}

// armsRace: a power facing a much stronger player rearms (only when
// Poland is not the player: the Polish campaign is calibrated without it).
func (c *Campaign) armsRace(id string, share float64) float64 {
	if c.polish() || id == c.me() {
		return share
	}
	pr := c.profile(id)
	if !pr.Great && !pr.Neighbour {
		return share
	}
	n := c.Nations[id]
	if n.Relations >= 30 && !(c.me() == "GER" && c.Flags[FlagNazi]) {
		return share
	}
	ratio := c.warPowerNow() / math.Max(n.MilitaryStock, 1)
	if ratio <= 1 {
		return share
	}
	return math.Min(share*math.Min(1+0.6*(ratio-1), 2.5), math.Max(share, 0.10))
}

// aiGrowth adds historical spurts, war damage and the post-war boom.
func (c *Campaign) aiGrowth(id string) float64 {
	if c.controller(id) != id {
		return -0.03
	}
	g := aiGrowthBonus(id, c.Date)
	if c.aiAtWar(id) && id != "USA" {
		g -= 0.04
	}
	y := c.Date.Year
	switch {
	case y >= 1947 && y < 1974:
		g += 0.02 // reconstruction and the golden age
		if id == "SOV" {
			g -= 0.01
		}
	case y >= 1974 && y < 1990 && id == "SOV":
		g -= 0.025 // stagnation
	case y >= 1990 && y < 1999 && id == "SOV" && c.Flags[FlagSovietCollapse]:
		g -= 0.05
	}
	if y >= 1980 && id != "SOV" {
		g -= 0.008 // maturing economies
	}
	return g
}

// warEconomyLeft: the share of a nation's arms production still in its
// hands when an enemy holds part of its land. The Soviet Union moved its
// factories beyond the Urals in 1941 and keeps half of what it loses.
func (c *Campaign) warEconomyLeft(id string) float64 {
	lost, total := 0.0, 0.0
	for r, o := range c.RegionControl {
		if r > 0 && r < len(c.Regions) && c.Regions[r].Owner == id && o != c.controller(id) {
			lost += c.Regions[r].Value
		}
	}
	if lost == 0 {
		return 1
	}
	for i, r := range c.Regions {
		if i > 0 && r.Owner == id {
			total += r.Value
		}
	}
	share := lost / math.Max(total, 0.01)
	if id == "SOV" {
		share *= 0.5
	}
	return clamp(1-share, 0.1, 1)
}

func (c *Campaign) aiWarBetween(a, b string) *AIWar {
	for _, w := range c.AIWars {
		if contains(w.SideA, a) && contains(w.SideB, b) || contains(w.SideA, b) && contains(w.SideB, a) {
			return w
		}
	}
	return nil
}

// startAIWar opens a war between AI powers (or joins an existing one).
func (c *Campaign) startAIWar(name string, a, b []string) *AIWar {
	for _, x := range a {
		for _, y := range b {
			if w := c.aiWarBetween(x, y); w != nil {
				return w
			}
		}
	}
	w := &AIWar{ID: c.newID("aw"), Name: name, SideA: a, SideB: b, Start: c.Date.String()}
	c.AIWars = append(c.AIWars, w)
	names := func(ids []string) string {
		var out []string
		for _, id := range ids {
			out = append(out, nationLabel(c, id))
		}
		return strings.Join(out, ", ")
	}
	c.logf("world", "%s: %s against %s.", name, names(a), names(b))
	return w
}

// joinAIWar adds a nation to a side.
func (c *Campaign) joinAIWar(w *AIWar, id string, sideA bool) {
	if id == c.me() {
		return // the player decides for itself
	}
	if contains(w.SideA, id) || contains(w.SideB, id) || c.controller(id) != id {
		return
	}
	if sideA {
		w.SideA = append(w.SideA, id)
	} else {
		w.SideB = append(w.SideB, id)
	}
	c.logf("world", "%s enters the %s.", c.Nations[id].Name, w.Name)
}

// sideStrength sums the forces a side can use in this war.
func (c *Campaign) sideStrength(w *AIWar, side []string) float64 {
	s := 0.0
	for _, id := range side {
		n := c.Nations[id]
		if n == nil || c.controller(id) != id {
			continue
		}
		f := n.MilitaryStock
		if pw := c.war(id); pw != nil {
			f *= 1 - c.enemyCommitment(pw) // the rest is fighting Poland
		}
		f *= c.theatreShare(id, w)
		switch id {
		case "USA":
			f *= 0.6 // across an ocean
		case "GBR":
			f *= 0.7
		}
		s += f * c.fightingQuality(id)
	}
	return s
}

// greatPowerSurrenders: a great power at war with the player (other than
// Poland) gives up —
// and is occupied, as a power beaten in an AI war is — when its capital
// and most of its land are lost, when its army is a tenth of what it went
// to war with, or (Japan, fighting an American player) after the bomb.
func (c *Campaign) greatPowerSurrenders() {
	if c.polish() {
		return // Poland's wars end by the Polish campaign's own peace rules
	}
	for _, w := range append([]*War(nil), c.Wars...) {
		id := w.Enemy
		e := c.Nations[id]
		if e == nil || !c.profile(id).Great || id == "CHN" || c.controller(id) != id ||
			id == "GER" && c.Flags[FlagGermanyDefeated] || id == "SOV" && c.Flags[FlagSovietDefeated] || id == "JPN" && c.Flags[FlagJapanDefeated] {
			continue
		}
		held, total := 0, 0
		for r, reg := range c.Regions {
			if r > 0 && reg.Owner == id {
				total++
				if c.regionController(r) == id {
					held++
				}
			}
		}
		capitalLost := false
		if pk := nationPacks[id]; pk != nil {
			if r := c.regionByName(pk.Capital); r > 0 {
				capitalLost = c.regionController(r) != id
			}
		}
		depth := 0.5
		if id == "SOV" {
			depth = 0.3 // Russia fights on from beyond the Volga and the Urals
		}
		why := ""
		switch {
		case total > 0 && capitalLost && float64(held) < depth*float64(total):
			why = fmt.Sprintf("its capital and %d of its %d provinces are in our hands", total-held, total)
		case w.EnemyStart > 0 && e.MilitaryStock < 0.1*w.EnemyStart && w.Weeks > 26:
			why = "its army is broken"
		case id == "JPN" && c.me() == "USA" && c.Flags[FlagUSBomb] && !c.Date.Before(1945, 8):
			why = "atomic bombs have destroyed Hiroshima and Nagasaki"
		default:
			continue
		}
		winners := []string{c.me()}
		for _, a := range w.Allies {
			if c.Nations[a] != nil && c.controller(a) == a && (c.aiWarBetween(id, a) != nil || c.allied(c.me(), a)) {
				winners = append(winners, a)
			}
		}
		c.logf("war", "%s surrenders unconditionally: %s.", e.Name, why)
		c.endAIWar(&AIWar{Name: w.Name, SideA: winners, SideB: []string{id}}, true)
		if pw := c.war(id); pw != nil {
			c.makePeace(pw, "annex") // a remote power is not occupied, but its war with us is over
		}
	}
}

// worldTick runs AI wars and the scripted-but-conditional world after 1939.
func (c *Campaign) worldTick() {
	c.greatPowerSurrenders()
	c.farEastTick()
	c.triggerAIWars()
	c.opportunists()
	c.callToArms()
	c.italyEntersWar()
	rng := c.rng()
	for _, w := range append([]*AIWar(nil), c.AIWars...) {
		w.Months++
		a, b := c.sideStrength(w, w.SideA), c.sideStrength(w, w.SideB)
		if a <= 0 || b <= 0 {
			c.endAIWar(w, a > b)
			continue
		}
		pa, pb := c.distantPlayerFront(w, w.SideB), c.distantPlayerFront(w, w.SideA)
		a0, b0 := a, b
		a, b = a+pa, b+pb
		ratio := a / b
		// The weaker side loses ground as fast as the stronger would gain it.
		gain := ratio - 1
		if ratio < 1 {
			gain = 1 - 1/ratio
		}
		delta := clamp(9*gain, -12, 12) + (rng.Float64()-0.5)*4
		// Russia's depth: a war against the USSR goes slowly for the attacker.
		if delta > 0 && contains(w.SideB, "SOV") || delta < 0 && contains(w.SideA, "SOV") {
			delta *= 0.5
		}
		delta = c.farEastWarDelta(w, delta)
		reach := 1.0
		if w.Theatre != TheatreAsia && !c.landContact(w) {
			reach = 0.25 // no front between them: a war at sea and in the air
		}
		w.Progress += delta * reach
		// Attrition, spread over members by size.
		// The player's distant help turns the war more than it kills.
		la, lb := c.farEastAttrition(w, (b0+pb/3)*0.02*reach, (a0+pa/3)*0.02*reach)
		c.attrition(w.SideA, la, a)
		c.attrition(w.SideB, lb, b)
		// The front on the map follows the war, week by week.
		w.Attacks, w.Taken = nil, nil
		frng := rand.New(rand.NewSource(c.Seed + int64(c.Turn)*7919 + 91))
		for week := 0; week < 4; week++ {
			c.aiFrontWeek(w, frng)
		}
		c.aiWarNews(w)
		if w.Progress >= 100 || w.Progress <= -100 {
			c.endAIWar(w, w.Progress > 0)
		}
	}
}

// landContact: do the two sides of an AI war meet on land in its theatre?
func (c *Campaign) landContact(w *AIWar) bool {
	if len(c.Regions) == 0 {
		return true
	}
	inA, inB := map[string]bool{}, map[string]bool{}
	for _, id := range w.SideA {
		inA[id] = true
	}
	for _, id := range w.SideB {
		inB[id] = true
	}
	// The player fighting one side on land is a road for those of the
	// other side that border the player: Germany can march on Russia
	// through Poland; France, beyond Germany, cannot.
	road := func(enemies, friends []string) bool {
		front := false
		for _, id := range enemies {
			front = front || c.AtWar(id) && c.borders(id)
		}
		if !front {
			return false
		}
		for _, id := range friends {
			if c.borders(id) {
				return true
			}
		}
		return false
	}
	if road(w.SideA, w.SideB) || road(w.SideB, w.SideA) {
		return true
	}
	for r := 1; r < len(c.Regions); r++ {
		if !inA[c.regionController(r)] || !c.inTheatre(w, r) {
			continue
		}
		for _, nb := range c.Regions[r].Neighbours {
			if inB[c.regionController(nb)] && c.inTheatre(w, nb) {
				return true
			}
		}
	}
	return false
}

// distantPlayerFront: a player at war with this side without a land front
// still draws on it — the bombing, the convoys, the armies it lands, the
// supplies it sends to those who fight on land.
func (c *Campaign) distantPlayerFront(aw *AIWar, side []string) float64 {
	for _, id := range side {
		if w := c.war(id); w != nil && w.Distant && c.controller(id) == id {
			// An army shipped overseas builds up year by year; a power at
			// war in Europe too puts Germany first.
			share := clamp(0.1*float64(w.Weeks)/52, 0.05, 0.3)
			europe := false
			for _, o := range c.Wars {
				europe = europe || o.Enemy != "JPN" && o.Enemy != "CHN"
			}
			if aw.Theatre == TheatreAsia && europe {
				share *= 0.35 * 0.6 // the Pacific: a third of the effort, across an ocean
			}
			return share * c.warPower()
		}
	}
	return 0
}

func (c *Campaign) attrition(side []string, loss, total float64) {
	for _, id := range side {
		n := c.Nations[id]
		if n == nil || total <= 0 || c.controller(id) != id {
			continue
		}
		n.MilitaryStock = math.Max(0, n.MilitaryStock-loss*n.MilitaryStock/total)
	}
}

// endAIWar: the losers are occupied, unless they are out of reach.
func (c *Campaign) endAIWar(w *AIWar, aWins bool) {
	winners, losers := w.SideA, w.SideB
	if !aWins {
		winners, losers = w.SideB, w.SideA
	}
	leader := winners[0]
	var fallen, peace []string
	occupied := map[string]bool{}
	stillFighting := false
	for _, id := range losers {
		if c.controller(id) != id || c.Nations[id] == nil {
			continue
		}
		if remote[id] && !(id == "JPN" && contains(winners, "USA")) {
			peace = append(peace, c.Nations[id].Name)
			continue
		}
		fallen = append(fallen, c.Nations[id].Name)
		occupied[id] = true
		c.occupy(id, winners)
	}
	c.settleAIWarMap(winners, losers, occupied)
	_ = stillFighting
	c.removeAIWar(w)
	msg := fmt.Sprintf("The %s ends: %s prevails", w.Name, nationLabel(c, leader))
	if len(fallen) > 0 {
		msg += "; " + strings.Join(fallen, ", ") + " defeated and occupied"
	}
	if len(peace) > 0 {
		msg += "; " + strings.Join(peace, ", ") + " make peace"
	}
	c.logf("world", "%s.", msg)
	// The defeated drop out of their other wars too.
	for _, id := range losers {
		if c.controller(id) == id && !(id == "GER" && c.Flags[FlagGermanyDefeated]) && !(id == "SOV" && c.Flags[FlagSovietDefeated]) {
			continue
		}
		for _, o := range append([]*AIWar(nil), c.AIWars...) {
			o.SideA = without(o.SideA, id)
			o.SideB = without(o.SideB, id)
			if len(o.SideA) == 0 || len(o.SideB) == 0 {
				c.removeAIWar(o)
				c.logf("world", "The %s is over.", o.Name)
			}
		}
	}
	// Poland's own war with a defeated power ends with it.
	for _, id := range losers {
		if pw := c.war(id); pw != nil && (c.controller(id) != id || id == "GER" && c.Flags[FlagGermanyDefeated] || id == "SOV" && c.Flags[FlagSovietDefeated]) {
			c.makePeace(pw, "annex")
		}
	}
	// A defeated aggressor gives back what it occupied.
	for victim, by := range c.Control {
		if contains(losers, by) {
			delete(c.Control, victim)
			c.logf("world", "%s is liberated.", nationLabel(c, victim))
		}
	}
}

// occupy hands a defeated nation to the winners. Germany and the USSR are
// split between the victors; smaller states go to the leader.
func (c *Campaign) occupy(id string, winners []string) {
	n := c.Nations[id]
	for _, t := range append([]*Treaty(nil), c.Treaties...) {
		if t.Has(id) {
			c.removeTreaty(t)
		}
	}
	if id == "GER" {
		c.Flags[FlagGermanyDefeated] = true
		c.Flags[FlagNazi] = false
		n.MilitaryStock *= 0.05
		n.BaseGDP *= 0.6
		c.Tension["GER"] = 0
		c.RelationsReset("GER", 0)
		// Eastern Germany to the Soviet zone if the USSR won with the others.
		east := contains(winners, "SOV")
		for i, r := range c.Regions {
			if r.Owner != "GER" || c.RegionControl[i] != "" {
				continue
			}
			if east && r.X > 0 && r.X > c.berlinX()+0.5 {
				c.RegionControl[i] = "SOV"
			}
		}
		if !contains(winners, "SOV") && contains(winners, c.me()) {
			c.Control["GER"] = winners[0]
		}
		return
	}
	if id == "JPN" {
		c.japanOccupied(winners)
		return
	}
	if id == "SOV" {
		c.Flags[FlagSovietDefeated] = true
		n.MilitaryStock *= 0.2
		n.BaseGDP *= 0.7
		c.Tension["SOV"] = 0
		// The victors take the western borderlands; Russia survives east of
		// them. Poland, if it fought alongside, gets the lands bordering it.
		alliedWinner := false
		for _, w := range winners {
			alliedWinner = alliedWinner || c.allied(c.me(), w)
		}
		cobelligerent := c.AtWar("SOV") || c.wasAtWarWith("SOV") && alliedWinner
		ours := map[int]bool{}
		for i := range c.Regions {
			ours[i] = cobelligerent && c.annexable(i)
		}
		for i, r := range c.Regions {
			if r.Owner == "SOV" && c.RegionControl[i] == "" && (r.Name == "Minsk" || r.Name == "Kiev" || r.Name == "Odessa" || r.Name == "Smolensk") {
				if ours[i] {
					c.annexRegion(i)
					c.logf("diplomacy", "%s becomes part of Poland.", r.Name)
					continue
				}
				c.RegionControl[i] = winners[0]
			}
		}
		return
	}
	c.Control[id] = winners[0]
	n.MilitaryStock = 0
}

func (c *Campaign) berlinX() float64 {
	for _, r := range c.Regions {
		if r.Name == "Brandenburg & Berlin" {
			return r.X
		}
	}
	return 0
}

// RelationsReset sets current and baseline relations.
func (c *Campaign) RelationsReset(id string, v float64) {
	if n := c.Nations[id]; n != nil {
		n.Relations, n.RelationsBase = v, v
	}
}

// triggerAIWars starts the great wars when their conditions are met.
func (c *Campaign) triggerAIWars() {
	ger := c.controller("GER") == "GER" && c.Flags[FlagNazi] && c.me() != "GER"
	c.invadePoland()
	// Poland's great-power allies are at war with its enemy.
	for _, w := range c.Wars {
		var greats []string
		for _, a := range w.Allies {
			if c.controller(a) == a && c.profile(a).Great && !c.profile(a).Neighbour {
				greats = append(greats, a)
			}
		}
		if len(greats) > 0 && c.aiWarBetween(w.Enemy, greats[0]) == nil {
			side := []string{w.Enemy}
			if w.Enemy == "GER" && c.allied("GER", "ITA") {
				side = append(side, "ITA")
			}
			c.startAIWar("Second World War", side, greats)
			if w.Enemy == "GER" {
				c.Flags[FlagFoughtGermany] = true
			}
		}
	}
	// Germany turns west once its eastern flank is quiet.
	if ger && !c.Date.Before(1940, 5) && c.aiWarBetween("GER", "FRA") == nil && !c.AtWar("GER") && c.controller("FRA") == "FRA" {
		side := []string{"GER"}
		if c.allied("GER", "ITA") {
			side = append(side, "ITA")
		}
		c.powerWar("Second World War", side, []string{"FRA", "GBR"})
	}
	// Barbarossa.
	if ger && !c.Date.Before(1941, 6) && c.aiWarBetween("GER", "SOV") == nil && c.controller("SOV") == "SOV" && !c.Flags[FlagSovietDefeated] {
		west := c.aiWarBetween("GER", "FRA")
		if west == nil || west.Progress > 50 || c.controller("FRA") != "FRA" {
			c.barbarossa()
		}
	}
	// The United States enters the war.
	if c.me() == "USA" && c.usEntersEurope() && c.Flags[FlagNazi] && !c.Flags["pearl_harbor"] {
		for _, w := range c.AIWars {
			if contains(w.SideA, "GER") && (contains(w.SideB, "GBR") || contains(w.SideB, "SOV")) {
				c.Flags["pearl_harbor"] = true
				text := "Japanese carriers have struck Pearl Harbor, and Germany declares war on the United States. " +
					"Congress waits for the President: enter the war in Europe against Germany and its allies?"
				if !c.Flags[FlagPearlHarbor] || !c.allied("GER", "JPN") {
					text = "U-boats sink American ships in the Atlantic, and Britain and Russia are bleeding. " +
						"Congress waits for the President: enter the war in Europe against Germany and its allies?"
				}
				c.offerJoin(w, false, text)
				break
			}
		}
	}
	// …and against a fascist player fighting Britain or Russia.
	if c.me() != "USA" && !c.polish() && c.me() != "JPN" && c.camp(c.me()) == CampFascist && c.usEntersEurope() &&
		!c.AtWar("USA") && c.controller("USA") == "USA" && !c.Flags["us_against_player"] &&
		(c.AtWar("GBR") && c.controller("GBR") == "GBR" || c.AtWar("SOV") && c.controller("SOV") == "SOV") {
		c.Flags["us_against_player"] = true
		c.logf("war", "The United States declares war on %s: American armies and bombers are coming to Europe.", c.Player().Name)
		c.startWar("USA", false)
	}
	if c.me() != "USA" && c.usEntersEurope() && c.Flags[FlagNazi] {
		for _, w := range c.AIWars {
			if contains(w.SideA, "GER") && !contains(w.SideB, "USA") && (contains(w.SideB, "GBR") || contains(w.SideB, "SOV")) {
				c.joinAIWar(w, "USA", false)
				if contains(w.SideB, "SOV") && !contains(w.SideB, "GBR") {
					c.joinAIWar(w, "GBR", false)
				}
			}
		}
		if pw := c.war("GER"); pw != nil && !contains(pw.Allies, "USA") {
			pw.Allies = append(pw.Allies, "USA")
		}
	}
}

// opportunists: a rival great power strikes a player who is losing a war
// with another great power — Stalin, watching a Germany bled white in the
// West, would not have kept the pact for ever. Once per rival; a pact is
// broken only from mid-1942.
func (c *Campaign) opportunists() {
	if c.polish() || c.Date.Before(1939, 9) || len(c.Regions) == 0 {
		return
	}
	busy := ""
	for _, w := range c.Wars {
		// Only a war that is going badly: a front where the enemy is
		// stronger, after half a year of fighting.
		if c.profile(w.Enemy).Great && c.controller(w.Enemy) == w.Enemy && w.Weeks >= 26 &&
			w.EnemyFront > 1.25*w.PolFront {
			busy = w.Enemy
		}
	}
	if busy == "" || !c.homelandInvaded() {
		return
	}
	for _, p := range rivalPairs {
		id := ""
		switch c.me() {
		case p[0]:
			id = p[1]
		case p[1]:
			id = p[0]
		}
		n := c.Nations[id]
		if id == "" || n == nil || id == busy || !c.profile(id).Great || c.controller(id) != id || c.AtWar(id) ||
			c.allied(c.me(), id) || c.Flags["opportunist:"+id] || c.aiAtWar(id) {
			continue
		}
		if c.treaty(c.me(), id, TreatyNAP) != nil && c.Date.Before(1942, 6) {
			continue
		}
		theirs := n.MilitaryStock * c.fightingQuality(id)
		ours := 0.6 * c.warPowerNow() * c.fightingQuality(c.me()) // the rest is busy
		if theirs < ours {
			continue
		}
		c.Flags["opportunist:"+id] = true
		if t := c.treaty(c.me(), id, TreatyNAP); t != nil {
			c.removeTreaty(t)
		}
		c.logf("war", "%s sees %s bled by the war with %s and strikes: its armies cross the border.", n.Name, c.playerName(), c.Nations[busy].Name)
		c.startWar(id, false)
	}
}

// homelandInvaded: an enemy holds a province of the player's own homeland.
// (Colonies far from the capital do not count.)
func (c *Campaign) homelandInvaded() bool {
	pk := nationPacks[c.me()]
	if pk == nil {
		return false
	}
	home := c.regionByName(pk.Capital)
	if home <= 0 {
		return false
	}
	h := c.Regions[home]
	for r, g := range c.Regions {
		if g.Owner != c.me() || c.regionController(r) == c.me() {
			continue
		}
		lat := 75 - (g.Y+h.Y)/2*0.25
		if math.Hypot((g.X-h.X)*0.4*math.Cos(lat*math.Pi/180), (g.Y-h.Y)*0.25) < 12 {
			return true
		}
	}
	return false
}

// usEntersEurope: the United States comes into the European war — after
// Pearl Harbor, when Germany stands by Japan; without it, half a year later,
// drawn in by the war in the Atlantic.
func (c *Campaign) usEntersEurope() bool {
	if !c.hasFarEast() {
		return !c.Date.Before(1941, 12)
	}
	if c.Flags[FlagPearlHarbor] && c.allied("GER", "JPN") {
		return true
	}
	return !c.Date.Before(1942, 6)
}

// barbarossa: Germany attacks the Soviet Union, through or with Poland.
func (c *Campaign) barbarossa() {
	if c.me() == "SOV" {
		c.barbarossaAgainstPlayer()
		return
	}
	if !c.polish() {
		// Poland is no longer in the way.
		if c.me() != "GER" {
			c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
		}
		return
	}
	switch {
	case c.allied(c.me(), "GER"):
		w := c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
		if !c.AtWar("SOV") {
			c.logf("war", "Germany invades the Soviet Union; as its ally Poland is at war too.")
			c.startWar("SOV", true).Allies = []string{"GER"}
		}
		_ = w
	case c.AtWar("GER"):
		// Already at war with Poland: the Soviet front opens later in the war.
		if !c.AtWar("SOV") {
			w := c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
			_ = w
		}
	default:
		// Poland stands in the way. A Germany bound by a recent peace, or
		// clearly weaker than what Poland and its allies could field, goes
		// for the Soviet Union around Poland instead of through it.
		ratio := c.attackForce("GER") / math.Max(c.Deterrence("GER"), 1)
		if c.inTruce("GER") || ratio < 1 {
			c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
			c.logf("world", "Germany will not risk a war with Poland: it attacks the Soviet Union from East Prussia and the Baltic, around Poland.")
			break
		}
		if c.allied(c.me(), "SOV") || c.Hostility("GER") > 30 {
			c.Tension["GER"] = 100
			c.logf("warning", "Germany masses its armies on the Polish border: the road to Moscow runs through Warsaw.")
			return
		}
		c.startAIWar("German-Soviet War", []string{"GER"}, []string{"SOV"})
		c.changeRelations("SOV", -10, -5)
		c.logf("world", "German armies cross Polish territory towards the Soviet border under a transit agreement.")
	}
	if pw := c.war("SOV"); pw != nil && !contains(pw.Allies, "GER") && c.allied(c.me(), "GER") {
		pw.Allies = append(pw.Allies, "GER")
	}
}

// AIWarView for the UI.
type AIWarView struct {
	*AIWar
	StrengthA float64 `json:"strength_a"`
	StrengthB float64 `json:"strength_b"`
	Front     []int   `json:"front"` // provinces on the front line
}

// WorldWars summarises AI wars.
func (c *Campaign) WorldWars() []AIWarView {
	out := []AIWarView{}
	for _, w := range c.AIWars {
		out = append(out, AIWarView{w, c.sideStrength(w, w.SideA), c.sideStrength(w, w.SideB), c.aiFront(w)})
	}
	return out
}

// worldCycleLate extends the business cycle beyond 1939.
var lateCycle = []struct {
	y, m int
	v    float64
}{
	{1939, 6, 1.00}, {1940, 6, 0.94}, {1945, 6, 0.88}, {1947, 6, 0.96}, {1950, 1, 1.02},
	{1973, 9, 1.04}, {1975, 6, 0.97}, {1979, 1, 1.01}, {1981, 6, 0.96}, {1984, 1, 1.01},
	{1990, 1, 1.02}, {1991, 6, 0.98}, {1997, 1, 1.02}, {2000, 6, 1.03}, {2002, 1, 0.99},
	{2007, 6, 1.03}, {2009, 6, 0.94}, {2012, 1, 1.0}, {2019, 12, 1.01}, {2020, 6, 0.92},
	{2021, 12, 1.02}, {2024, 1, 1.0},
}

// annexByName gives Poland the named (non-Polish) regions.
func (c *Campaign) annexByName(names ...string) {
	for _, n := range names {
		for i, r := range c.Regions {
			if r.Name == n && r.Owner != c.me() && c.regionController(i) != c.me() {
				c.annexRegion(i)
				if r.Owner == "DAN" {
					delete(c.Control, "DAN")
				}
				c.logf("diplomacy", "%s becomes part of Poland.", n)
			}
		}
	}
}

func nationLabel(c *Campaign, id string) string {
	if n := c.Nations[id]; n != nil {
		return n.Name
	}
	return map[string]string{"DAN": "Danzig", "AUT": "Austria", "NLD": "the Netherlands"}[id]
}

func (c *Campaign) removeAIWar(w *AIWar) {
	for i, x := range c.AIWars {
		if x == w {
			c.AIWars = append(c.AIWars[:i], c.AIWars[i+1:]...)
			return
		}
	}
}

func without(list []string, id string) []string {
	var out []string
	for _, x := range list {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

// fightingQuality: doctrine and leadership by era (Blitzkrieg early in the
// war, the Red Army's recovery after 1942).
func (c *Campaign) fightingQuality(id string) float64 {
	early := c.Date.Before(1943, 1)
	switch id {
	case "GER":
		if early {
			return 1.6
		}
		return 1.1
	case "SOV":
		if c.Date.Before(1942, 6) {
			return 0.8
		}
		return 1.25
	case "FRA":
		if early {
			return 0.8
		}
	case "ITA":
		return 0.7
	case "JPN":
		switch {
		case c.Date.Before(1942, 7):
			return 1.4 // the carriers and the jungle-trained divisions of 1941
		case c.Date.Before(1944, 1):
			return 1.05
		}
		return 0.85
	case "CHN":
		return 0.45
	}
	return 1
}
