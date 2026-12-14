package campaign

import (
	"fmt"
	"math"
	"sort"
)

// Sea lift: the war across the oceans. A power that cannot reach its enemy
// by land carries its armies by sea — Guadalcanal, Torch, Sicily, Normandy,
// Leyte, Okinawa. Fleets form in any of its ports; an army in a port can be
// shipped to another of our coasts (a beachhead too) through seas the enemy
// does not hold; a landing puts ashore what the warships off the beach can
// cover; and a front across the sea is fought by the armies shipped to it,
// not by the divisions at home.

// OrderShip: carried by sea to one of our coasts.
const OrderShip = "ship"

// liftShare: the part of the warships' strength in the zone that a first
// wave can match — transports, landing craft and the guns that cover them.
const liftShare = 1.0

// portZones: the seas our ports open on, where fleets form and take ships.
func (c *Campaign) portZones() []string {
	seen := map[string]bool{}
	var out []string
	add := func(r int) {
		for _, z := range c.Regions[r].Zones {
			if !seen[z] {
				seen[z] = true
				out = append(out, z)
			}
		}
	}
	for _, p := range c.Provinces {
		if c.isPort(p) {
			add(p.Region)
		}
	}
	if len(out) == 0 {
		if r, _ := c.homePort(); r > 0 {
			add(r)
		}
	}
	sort.Strings(out)
	return out
}

// isPortZone: ships join and leave fleets here.
func (c *Campaign) isPortZone(zone string) bool {
	return containsStr(c.portZones(), zone)
}

// mainBaseZone: the sea of the navy's main base, if it has one listed and
// a port of ours opens on it (Norfolk, not Alaska).
func (c *Campaign) mainBaseZone() string {
	best, bv := "", 0.0
	for z, v := range navalBases[c.me()] {
		if v > bv || v == bv && z < best {
			best, bv = z, v
		}
	}
	if best == "" {
		return ""
	}
	for _, p := range c.Provinces {
		if c.isPort(p) && containsStr(c.Regions[p.Region].Zones, best) {
			return best
		}
	}
	return ""
}

// isPort: a harbour of ours — a port built in the province, or for a great
// power any coast of its own (Norfolk, San Diego, Pearl Harbor).
func (c *Campaign) isPort(p *Province) bool {
	r := p.Region
	if p.Ceded || r <= 0 || r >= len(c.Regions) || c.regionController(r) != c.me() || len(c.Regions[r].Zones) == 0 {
		return false
	}
	return p.Port || !c.polish() && c.Regions[r].Owner == c.me()
}

// overseas: a province we hold that no road of ours joins to the capital —
// a beachhead, an island taken from the sea. The home garrison does not
// stand there: only the armies shipped to it.
func (c *Campaign) overseasSet() map[int]bool {
	// Our own roads only, from any province of our own (East Prussia too):
	// an ally's railways do not make Libya home.
	home := map[int]bool{}
	var queue []int
	for r := 1; r < len(c.Regions); r++ {
		if c.Regions[r].Owner == c.me() && c.regionController(r) == c.me() {
			home[r] = true
			queue = append(queue, r)
		}
	}
	{
		for len(queue) > 0 {
			r := queue[0]
			queue = queue[1:]
			for _, nb := range c.Regions[r].Neighbours {
				if !home[nb] && c.regionController(nb) == c.me() {
					home[nb] = true
					queue = append(queue, nb)
				}
			}
		}
	}
	out := map[int]bool{}
	for _, r := range c.polishRegions() {
		if !home[r] && c.Regions[r].Owner != c.me() {
			out[r] = true
		}
	}
	for _, r := range c.stagingRegions() {
		out[r] = true // an expeditionary force in an ally's land
	}
	return out
}

// shipOptions: our coasts an army in a port can be shipped to.
func (c *Campaign) shipOptions(a *Army) []int {
	out := []int{}
	if a.Location <= 0 || a.Location >= len(c.Regions) || len(c.Regions[a.Location].Zones) == 0 || len(c.Wars) == 0 {
		return out
	}
	over := c.overseasSet()
	for r := 1; r < len(c.Regions); r++ {
		if r == a.Location || len(c.Regions[r].Zones) == 0 || !c.passable(r) || c.path(a.Location, r) != nil && !over[r] {
			continue // marching is quicker
		}
		if c.sailWeeks(a.Location, r) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// sailWeeks: the voyage from one coast to another through seas the enemy
// does not hold — about a week a zone; 0 when there is no way.
func (c *Campaign) sailWeeks(from, to int) int {
	best := 0
	for _, a := range c.Regions[from].Zones {
		for _, b := range c.Regions[to].Zones {
			if a != b && !c.seaRoute(a, b) {
				continue
			}
			if o := c.SeaControl[b]; o != "" && o != c.me() && c.AtWar(o) && !c.alliedHold(b) {
				continue // the enemy holds the sea off the coast
			}
			n := 1 + len(zonePath(a, b))
			if best == 0 || n < best {
				best = n
			}
		}
	}
	return best
}

// sailing: armies at sea arrive, or wait for the way to clear.
func (c *Campaign) sailing() {
	for _, a := range c.Armies {
		if a.Order != OrderShip {
			continue
		}
		t := a.Target
		if t <= 0 || t >= len(c.Regions) || !c.passable(t) {
			a.Order, a.Target, a.Sail = OrderHold, 0, 0
			a.Report = "The voyage was called off: the destination is lost."
			continue
		}
		if a.Sail <= 0 {
			// Not yet under way: sail if the seas are clear.
			n := c.sailWeeks(a.Location, t)
			if n == 0 {
				a.Report = fmt.Sprintf("Waiting in port: the way to %s is held by the enemy.", c.Regions[t].Name)
				continue
			}
			a.Sail = n
		}
		a.Sail--
		if a.Sail > 0 {
			a.Report = fmt.Sprintf("At sea, bound for %s (%d more week(s)).", c.Regions[t].Name, a.Sail)
			continue
		}
		a.From, a.Moved = a.Location, "sea"
		a.Location, a.Order, a.Target = t, OrderHold, 0
		a.Report = "Shipped to " + c.Regions[t].Name + "."
	}
}

// liftIn: what the first wave of a landing can put ashore from a zone —
// the cover of our warships there.
func (c *Campaign) liftIn(zone string) float64 {
	p := 0.0
	if !c.polish() {
		p += c.alliedPresence(zone) // the allies' warships escort and land too
	}
	for _, f := range c.Fleets {
		if f.Zone == zone && f.Order != FleetRaid {
			p += c.fleetPower(f, true)
		}
	}
	return p * liftShare
}

// homelandDefence: a great power without a land front keeps its army at
// home, and its reserves meet a landing on its own coast.
func (c *Campaign) homelandDefence(w *War, t int) float64 {
	e := c.Nations[w.Enemy]
	if e == nil || c.Regions[t].Owner != w.Enemy || c.polish() {
		return 0
	}
	share := 0.7
	for _, aw := range c.AIWars {
		if (containsStr(aw.SideA, w.Enemy) || containsStr(aw.SideB, w.Enemy)) && c.landContact(aw) {
			share = 0.4 // most of it is fighting elsewhere
			break
		}
	}
	if !w.Distant {
		share = math.Min(share, 1-c.enemyCommitment(w))
	}
	coasts := 0
	for r, reg := range c.Regions {
		if r > 0 && reg.Owner == w.Enemy && len(reg.Zones) > 0 && c.regionController(r) == w.Enemy {
			coasts++
		}
	}
	spread := 2 / (1 + float64(coasts)/2) // the reserves move to the threatened beach
	return e.MilitaryStock * share * spread * c.enemyEdge(w) * c.Regions[t].Defence
}

// overseasFront: on a front across the sea only the armies standing there
// fight; nil-safe for a war with no front.
func (c *Campaign) overseasFront(w *War) (float64, bool) {
	ours, _ := c.frontRegions(w.Enemy)
	if len(ours) == 0 {
		return 0, false
	}
	over := c.overseasSet()
	near := map[int]bool{}
	for _, r := range ours {
		if !over[r] {
			return 0, false // the front touches the homeland's roads
		}
		near[r] = true
		for _, nb := range c.Regions[r].Neighbours {
			if over[nb] {
				near[nb] = true
			}
		}
	}
	s := 0.0
	for _, a := range c.Armies {
		if near[a.Location] && a.Order != OrderShip {
			s += a.Strength
		}
	}
	return s, true
}

// pearlHarborBlow: the strike on an American player's fleet — the
// battleships and much of what lay in harbour at Pearl are lost (counted
// here as a quarter of the destroyers and submarines in port, and of any
// fleet in Hawaiian waters); the carriers were at sea.
func (c *Campaign) pearlHarborBlow() {
	lost := 0.0
	port := c.portShips()
	for _, id := range []string{"destroyer", "submarine"} {
		if n := port[id]; n > 0 {
			c.Military.Units[id] -= n * 0.25
			lost += n * 0.25
		}
	}
	for _, f := range c.Fleets {
		if f.Zone != "hawaii" {
			continue
		}
		for id, n := range f.Ships {
			if id != "carrier" {
				f.Ships[id] = n * 0.6
				c.Military.Units[id] -= n * 0.4
				lost += n * 0.4
			}
		}
	}
	text := fmt.Sprintf("Pearl Harbor: the battle line of the Pacific Fleet is sunk or burning in the harbour — some %.0f warships lost. The carriers were at sea and are spared.", lost)
	c.logf("war", "%s", text)
	z := seaZones[seaZoneIdx["hawaii"]]
	c.SeaBattles = append(c.SeaBattles, SeaBattle{Zone: "hawaii", Name: z.Name, X: z.X, Y: z.Y, Won: false, Text: text, Kind: "strike"})
}

// friendly: a power whose land our armies may cross and stand on — an ally,
// or one fighting the same enemy (Italy for the Afrika Korps, Britain for
// the Americans before Normandy). Poland's campaign keeps to its own land.
func (c *Campaign) friendly(id string) bool {
	if c.polish() || id == "" || id == c.me() || c.Nations[id] == nil || c.AtWar(id) {
		return false
	}
	if c.allied(c.me(), id) {
		return true
	}
	for _, w := range c.Wars {
		if containsStr(w.Allies, id) || c.aiWarBetween(id, w.Enemy) != nil {
			return true
		}
	}
	return false
}

// passable: a province our armies can stand on and march through.
func (c *Campaign) passable(r int) bool {
	o := c.regionController(r)
	return o == c.me() || !c.ownRoads && c.friendly(o)
}

// stagingRegions: friendly provinces where our armies stand — the fronts
// they open there are ours to fight.
func (c *Campaign) stagingRegions() []int {
	seen := map[int]bool{}
	var out []int
	for _, a := range c.Armies {
		r := a.Location
		if r > 0 && r < len(c.Regions) && !seen[r] && c.regionController(r) != c.me() && c.passable(r) {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Ints(out)
	return out
}

// friendlySea: a sea no enemy of ours holds — an ally's convoys keep its
// coasts, and ours there, supplied.
func (c *Campaign) friendlySea(z string) bool {
	o := c.SeaControl[z]
	return o == "" || o == c.me() || c.friendly(o)
}

// alliedHold: our allies' warships outnumber the enemy's in a zone — the
// Italian navy running convoys to Tripoli, the Americans' to Britain.
func (c *Campaign) alliedHold(z string) bool {
	if c.polish() {
		return false
	}
	a := c.alliedPresence(z)
	e, _ := c.enemyPresence(z)
	return a > 0 && a > e
}

// jointArmistice: a peace we win covers the allies fighting at our side —
// Compiègne ended Italy's war with France too. Each ally gets back what
// the enemy held of its land and keeps what it took.
func (c *Campaign) jointArmistice(w *War) {
	for _, a := range w.Allies {
		aw := c.aiWarBetween(w.Enemy, a)
		if aw == nil || c.controller(a) != a || !c.allied(c.me(), a) {
			continue // only allies: the Soviet share of Poland is its own affair
		}
		aw.SideA = without(aw.SideA, w.Enemy)
		aw.SideB = without(aw.SideB, w.Enemy)
		for r := 1; r < len(c.Regions); r++ {
			if c.Regions[r].Owner == a && c.regionController(r) == w.Enemy {
				c.setRegionController(r, a)
			}
		}
		c.logf("world", "The armistice with %s covers %s: its war with %s ends too.", nationLabel(c, w.Enemy), nationLabel(c, a), nationLabel(c, w.Enemy))
		if len(aw.SideA) == 0 || len(aw.SideB) == 0 {
			c.removeAIWar(aw)
		}
	}
}

// landingForecast: the odds of a landing as the staff sees them — the
// first wave the warships off the beach can carry against the coast's
// defenders (an estimate, ±20%).
func (c *Campaign) landingForecast(a *Army, t int) AttackForecast {
	w := c.war(c.regionController(t))
	f := AttackForecast{Target: t, Name: c.Regions[t].Name, Factors: []string{}}
	if w == nil {
		return f
	}
	zone, lift := "", 0.0
	for _, z := range c.Regions[t].Zones {
		if (c.seaHeld(z) && c.fleetIn(z) || c.alliedHold(z)) && c.liftIn(z) >= lift {
			zone, lift = z, c.liftIn(z)
		}
	}
	if zone == "" {
		f.Advice = fmt.Sprintf("No fleet of ours holds the %s yet: send one there and win the sea before the troops can go ashore.", zoneNames(c.Regions[t].Zones))
		return f
	}
	cover := c.carrierCover(zone)
	full := c.attackStrength([]*Army{a}, w) * cover
	att := math.Min(full, lift*cover)
	if att < full {
		f.Factors = append(f.Factors, fmt.Sprintf("first wave: only %s of the army's %s — the warships off the beach can cover no more", fmtNum(att), fmtNum(full)))
	}
	att = att*0.6*(1+0.2*w.AirSupport) + c.bombard[t]
	f.Factors = append(f.Factors, "landing craft and beaches −40%")
	if cover > 1.01 {
		f.Factors = append(f.Factors, fmt.Sprintf("carriers over the beaches %+.0f%%", (cover-1)*100))
	}
	def := c.landingDefence(w, t)
	if h := c.homelandDefence(w, t); h > 0 && h >= def*0.99 {
		f.Factors = append(f.Factors, "the enemy's homeland: its reserves move to the threatened coast")
	}
	noise := 0.8 + 0.4*float64((t*7919+c.Turn*104729)%1000)/1000
	def *= noise
	f.Attack, f.Defence = math.Round(att), math.Round(def)
	f.Odds = att / math.Max(def, 1)
	if r := 1 / math.Max(f.Odds, 0.01); r < 0.9 {
		f.Chance = math.Min(0.9, (1/r-1)*0.7)
	}
	if a.Strength > 0 {
		f.Loss = def * 0.02 / a.Strength
	}
	f.OrgAfter = 100 - clamp(a.Fatigue, 0, 100)
	switch {
	case f.Odds >= 2:
		f.Advice = "Good odds: the beachhead should hold."
	case f.Odds >= 1.7:
		f.Advice = "Better than even: one landing in two or more gets ashore. A failure costs a sixth of the army."
	case f.Odds >= 1.2:
		f.Advice = "A gamble: a failed landing costs a sixth of the army. More warships off the beach, or carriers, would carry a stronger first wave."
	default:
		f.Advice = "Hopeless: the troops would be thrown back into the sea. Bring more warships, bombard the coast, or land where the enemy is weaker."
	}
	return f
}
