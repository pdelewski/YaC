package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// Invasions from the sea: the computer's answer to a player it cannot reach
// by land. An enemy at war with the player chooses a coast each month and
// gathers a quarter of its fleet in the sea off it; once that sea is its
// own, an expeditionary force goes ashore where the coast is weakest and
// worth most. A beachhead is a land front like any other — Normandy,
// Sicily, Leyte, Okinawa. Poland's campaign is calibrated without it.

// invasionFleetShare: the part of a navy gathered for a landing.
const invasionFleetShare = 0.25

// invasionFleet: a navy concentrated in the sea of its planned landing.
func (c *Campaign) invasionFleet(id, zone string, p float64) float64 {
	w := c.war(id)
	if w == nil || w.Invasion == "" {
		return p
	}
	p *= 1 - invasionFleetShare
	if zone == w.Invasion {
		p += c.navy(id) * invasionFleetShare
	}
	return p
}

// landingForce: what an enemy can put ashore — an expeditionary army that
// is larger when it has no other front.
func (c *Campaign) landingForce(w *War, zone string) float64 {
	e := c.Nations[w.Enemy]
	if e == nil {
		return 0
	}
	share := 0.1
	if w.Distant {
		share = 0.25
	}
	return e.MilitaryStock * share * c.enemyEdge(w) * c.carrierCoverFor(w.Enemy, zone)
}

// jointLandingForce: the landing, with what the enemy's co-belligerents
// without a land front of their own send along (Overlord was British and
// Canadian as well as American).
func (c *Campaign) jointLandingForce(w *War, zone string) float64 {
	f := c.landingForce(w, zone)
	for _, o := range c.Wars {
		if o != w && o.Distant && c.canInvade(o) {
			f += 0.5 * c.landingForce(o, zone)
		}
	}
	return f
}

// landingReady: the staff lands only with a force that beats the coast's
// defenders and can hold a beachhead against a quarter of our army.
func (c *Campaign) landingReady(force, def float64) bool {
	att := force * 0.6
	return att >= math.Max(def, 1) && att >= 0.25*c.warPowerNow()
}

// carrierCoverFor: carriers over the beaches, for any navy.
func (c *Campaign) carrierCoverFor(id, zone string) float64 {
	return 1 + 0.4*clamp(c.aiCarrierShare(id)/0.35, 0, 1)
}

// canInvade: is this enemy able to land on the player's coasts at all?
func (c *Campaign) canInvade(w *War) bool {
	if c.polish() || len(c.Regions) == 0 || c.Nations[w.Enemy] == nil || c.controller(w.Enemy) != w.Enemy {
		return false
	}
	return c.navy(w.Enemy) > 0.03*c.Nations[w.Enemy].MilitaryStock
}

// landingTargets: our coastal provinces on a sea, with the attraction of
// each for an invader (worth over defence; next to a beachhead or its own
// land, better still).
func (c *Campaign) landingTargets(w *War, zone string, def map[int]float64) map[int]float64 {
	out := map[int]float64{}
	cap := c.Regions[c.capitalRegion()]
	for _, r := range c.polishRegions() {
		if !containsStr(c.Regions[r].Zones, zone) || !c.frontInTheatreFor(w.Enemy, r) {
			continue
		}
		v := 0.5 + 3*c.Regions[r].Value
		// The road to the capital: a landing far from the heart of the
		// enemy decides nothing.
		g := c.Regions[r]
		lat := 75 - (g.Y+cap.Y)/2*0.25
		d := math.Hypot((g.X-cap.X)*0.4*math.Cos(lat*math.Pi/180), (g.Y-cap.Y)*0.25)
		v /= 1 + d/8
		if g.Owner == c.me() {
			v *= 2 // the homeland itself
		}
		for _, nb := range c.Regions[r].Neighbours {
			if c.regionController(nb) == w.Enemy {
				v *= 1.5 // joins a beachhead or its own land
				break
			}
		}
		out[r] = v / math.Max(def[r], 1)
	}
	return out
}

// frontInTheatreFor: a province an enemy may land on — the theatres of the
// war, as for land fronts, or its own lost land.
func (c *Campaign) frontInTheatreFor(id string, r int) bool {
	if c.Regions[r].Owner == id {
		return true
	}
	lon := -180 + c.Regions[r].X*0.4
	lat := 75 - c.Regions[r].Y*0.25
	if lon > -30 && lon < 60 && lat > 25 {
		return true
	}
	return (id == "JPN" || c.me() == "JPN") && (lon > 88 || lon < -130)
}

// planInvasion: at the start of the month the enemy chooses the sea of its
// next landing — where the prize is greatest and our fleets weakest.
func (c *Campaign) planInvasion(w *War, def map[int]float64) {
	prev := w.Invasion
	defer func() {
		if w.Invasion != "" && w.Invasion != prev {
			c.logf("warning", "%s gathers warships and transports in the %s: a landing on our coast is coming. Man the coast (%s) or send a fleet.",
				c.Nations[w.Enemy].Name, zoneName(w.Invasion), c.threatenedCoast(w.Invasion))
		}
	}()
	w.Invasion = ""
	if !c.canInvade(w) {
		return
	}
	best, bv := "", 0.0
	for _, z := range seaZones {
		if !c.seaReachable(w.Enemy, z.ID) {
			continue
		}
		ours := c.homeFleet(z.ID)
		for _, f := range c.Fleets {
			if f.Zone == z.ID && f.Order != FleetRaid {
				ours += c.fleetPower(f, true)
			}
		}
		theirs := c.presence(w.Enemy, z.ID)/(1-invasionFleetShare) + c.navy(w.Enemy)*invasionFleetShare
		if ours > 0.5*theirs {
			continue // our fleet guards this sea: go where it is not
		}
		f := c.jointLandingForce(w, z.ID)
		for r, v := range c.landingTargets(w, z.ID, def) {
			if !c.landingReady(f, def[r]) {
				continue // not yet strong enough to land here
			}
			if v > bv {
				best, bv = z.ID, v
			}
		}
	}
	w.Invasion = best
}

// enemyLandings: an enemy that holds the sea of its planned landing goes
// ashore once a month.
func (c *Campaign) enemyLandings(rng *rand.Rand, week int, enemies map[string]*War, polLossByWar map[string]float64) {
	def, contrib := c.regionDefence()
	supply := c.supplyNetwork()
	for _, w := range c.Wars {
		z := w.Invasion
		if z == "" || !c.canInvade(w) {
			continue
		}
		if o := c.SeaControl[z]; o != w.Enemy && !(o != "" && enemies[o] != nil) {
			continue // our ships still hold the sea
		}
		if home := c.homeFleet(z); home > 0 {
			theirs := c.presence(w.Enemy, z)/(1-invasionFleetShare) + c.navy(w.Enemy)*invasionFleetShare
			if home*(0.8+0.4*rng.Float64()) > 0.5*theirs {
				c.logf("war", "The fleet sorties from its harbours against the invasion force of %s in the %s: the transports turn back.",
					c.Nations[w.Enemy].Name, seaZones[seaZoneIdx[z]].Name)
				w.Invasion = ""
				continue
			}
		}
		t, tv := 0, 0.0
		for r, v := range c.landingTargets(w, z, def) {
			if v > tv || v == tv && r < t {
				t, tv = r, v
			}
		}
		if t == 0 {
			continue
		}
		f := c.jointLandingForce(w, z)
		if !c.landingReady(f, def[t]) {
			continue // the staff waits for a better chance
		}
		att := f * 0.6 // landing craft and beaches
		D := math.Max(def[t], 1)
		ratio := att / D
		var here []*Army
		for _, a := range c.Armies {
			if a.Location == t {
				here = append(here, a)
				a.tire(fatigueDefend)
			}
		}
		n1, n2 := 0.8+0.4*rng.Float64(), 0.8+0.4*rng.Float64()
		ourLoss, theirLoss := att*0.012*n1, D*0.02*n2 // the beaches cost the attacker
		for id, s := range contrib[t] {
			frac := ourLoss * s / D
			if id == "" {
				if g := c.garrisonPower(); g > 0 {
					c.garrisonLoss(frac / g)
				}
			} else if a := c.army(id); a != nil && a.Strength > 0 {
				c.armyLoss(a, frac/a.Strength)
			}
		}
		c.enemyLoss(w, theirLoss)
		polLossByWar[w.Enemy] += ourLoss
		name, e := c.Regions[t].Name, c.Nations[w.Enemy]
		b := c.newBattle(week, t, w.Enemy, "defence", false, here)
		b.Attack, b.Defence, b.OurLoss, b.EnemyLoss = att, D, ourLoss, theirLoss
		p := math.Min(0.85, (ratio-1)*0.6+0.15)
		b.Chance = p
		if rng.Float64() < p {
			b.Result = "lost"
			b.Note = fmt.Sprintf("A landing from the %s: at %s (a %s chance for the enemy) the beaches fell.", zoneName(z), oddsText(att, D), pctText(p))
			w.MonthLost = append(w.MonthLost, name)
			c.setRegionController(t, w.Enemy)
			for _, a := range here {
				c.retreat(a, supply)
			}
			c.logf("war", "%s lands in %s from the %s: the beachhead holds, and a new front opens.", e.Name, name, zoneName(z))
		} else {
			b.Result = "repulsed"
			b.Note = fmt.Sprintf("A landing from the %s: at %s (a %s chance for the enemy) it was thrown back into the sea.", zoneName(z), oddsText(att, D), pctText(p))
			c.logf("war", "%s tries to land in %s from the %s and is thrown back into the sea.", e.Name, name, zoneName(z))
		}
	}
}

// coastThreatened: a coast of ours on a sea the enemy holds or means to
// cross.
func (c *Campaign) coastThreatened(r int) bool {
	if c.polish() {
		return false
	}
	for _, z := range c.Regions[r].Zones {
		if o := c.SeaControl[z]; o != "" && o != c.me() && c.AtWar(o) {
			return true
		}
		for _, w := range c.Wars {
			if w.Invasion == z {
				return true
			}
		}
	}
	return false
}

// seaReachable: can this navy sail from its bases to the zone, through
// waters our fleets do not hold? The Black Sea lies behind the Turkish
// straits, closed to warships: only a navy based there can use it.
func (c *Campaign) seaReachable(id, zone string) bool {
	bases := navalBases[id]
	if pb := c.pacificBases(id); pb != nil {
		bases = pb
	}
	var from []string
	if bases != nil {
		for _, z := range sortedKeys(bases) {
			if bases[z] > 0 {
				from = append(from, z)
			}
		}
	} else {
		seen := map[string]bool{}
		for _, r := range c.Regions {
			if r.Owner == id {
				for _, z := range r.Zones {
					if !seen[z] {
						seen[z] = true
						from = append(from, z)
					}
				}
			}
		}
	}
	seen := map[string]bool{}
	queue := []string{}
	for _, z := range from {
		if !seen[z] {
			seen[z] = true
			queue = append(queue, z)
		}
	}
	for len(queue) > 0 {
		z := queue[0]
		queue = queue[1:]
		if z == zone {
			return true
		}
		if c.SeaControl[z] == c.me() {
			continue // blocked by our fleet
		}
		for _, nb := range seaZones[seaZoneIdx[z]].Adj {
			if seen[nb] || nb == "black" || c.strait(nb) && c.holdsShore(nb) {
				continue
			}
			seen[nb] = true
			queue = append(queue, nb)
		}
	}
	return false
}

// threatenedCoast: our provinces on a sea, for the warning.
func (c *Campaign) threatenedCoast(zone string) string {
	var names []string
	for _, r := range c.polishRegions() {
		if containsStr(c.Regions[r].Zones, zone) {
			names = append(names, c.Regions[r].Name)
		}
	}
	if len(names) > 4 {
		names = append(names[:4], "…")
	}
	return strings.Join(names, ", ")
}

// strait: a narrow sea that mines, coastal guns and aircraft can close.
func (c *Campaign) strait(zone string) bool {
	return zone == "straits"
}

// holdsShore: the player holds land on this sea — through a narrow
// strait no invasion fleet passes under its guns (the Allies never sent
// one into the Baltic).
func (c *Campaign) holdsShore(zone string) bool {
	for r, g := range c.Regions {
		if r > 0 && c.regionController(r) == c.me() && containsStr(g.Zones, zone) {
			return true
		}
	}
	return false
}

// homeFleet: the warships in port, which sortie against an invasion of the
// home waters — the seas of our naval bases, or of our coasts when no
// bases are listed. A navy does not need to be at sea to defend its coast.
func (c *Campaign) homeFleet(zone string) float64 {
	// The main base gets the whole fleet in time; a minor one a part of it.
	weight := 0.0
	if bases := navalBases[c.me()]; bases != nil {
		top := 0.0
		for _, v := range bases {
			top = math.Max(top, v)
		}
		if top > 0 {
			weight = bases[zone] / top
		}
	} else if c.holdsShore(zone) {
		weight = 1
	}
	if weight <= 0 {
		return 0
	}
	p := 0.0
	for id, n := range c.portShips() {
		if ut := unitTypeByID[id]; ut != nil {
			p += n * ut.Power * c.unitQuality(ut)
		}
	}
	return p * weight
}
