package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// Free history: the player may fight any nation, join any war between the
// powers and keep every conquest. A war with a nation that has no land
// front with Poland is fought at sea, in the air and with money.

// reachWeight: how much a unit counts in a war without a land front.
var reachWeight = map[string]float64{
	"destroyer": 1, "submarine": 1, "carrier": 1.3, "bomber": 1, "fighter": 0.4, "jet_fighter": 0.5,
	"helicopter": 0.2, "missile": 1.2,
}

// polishReach: Polish forces that can strike a distant enemy, plus the help
// of allied powers fighting it.
func (c *Campaign) polishReach(w *War) float64 {
	p := 0.0
	port := c.portShips() // ships in fleets fight their own battles
	for id, n := range c.Military.Units {
		if isShip(id) {
			n = port[id]
		}
		if ut := unitTypeByID[id]; ut != nil && reachWeight[id] > 0 {
			p += n * ut.Power * c.unitQuality(ut) * reachWeight[id]
		}
	}
	for _, a := range w.Allies {
		if an := c.Nations[a]; an != nil && c.controller(a) == a {
			p += an.MilitaryStock * enemyReachShare(a) * 0.5
		}
	}
	return p
}

// seaDependence: how much an economy lives on shipping, and so how much a
// blockade and the raids on its trade hurt it. Britain and Japan import
// their food, oil and ore; Germany and Russia live mostly off the
// continent (Germany's output grew until 1944 under the blockade).
func seaDependence(id string) float64 {
	switch id {
	case "GBR", "JPN":
		return 1
	case "ITA":
		return 0.8
	case "FRA", "NLD":
		return 0.6
	case "GER", "POL":
		return 0.4
	case "USA", "SOV", "CHN":
		return 0.25
	}
	return 0.6
}

// enemyReachShare: the part of a nation's forces that can fight far away.
func enemyReachShare(id string) float64 {
	switch {
	case id == "GBR":
		return 0.3 // the Royal Navy
	case id == "USA":
		return 0.2
	case powerProfiles[id].Great:
		return 0.12
	}
	return 0.06
}

func (c *Campaign) enemyReach(w *War) float64 {
	e := c.Nations[w.Enemy]
	return e.MilitaryStock * enemyReachShare(w.Enemy)
}

// distantMonth: a month of a war without a land front. Fleets and air
// forces fight; each side raids the other's trade; the side that cannot
// reach the other tires of a war it cannot win.
func (c *Campaign) distantMonth(w *War, rng *rand.Rand) {
	if len(c.Regions) > 0 {
		ours, theirs := c.frontRegions(w.Enemy)
		w.Distant = len(ours) == 0 && len(theirs) == 0
	}
	if !w.Distant {
		return
	}
	e, p := c.Nations[w.Enemy], c.Player()
	w.Months++
	pol, enemy := c.polishReach(w), c.enemyReach(w)
	ratio := pol / math.Max(enemy, 1)
	luck := 0.8 + 0.4*rng.Float64()

	// Sea and air battles: losses fall on the fleet and the air force.
	// The weaker side loses more, but not without limit: a fleet and an air
	// force that are outmatched avoid battle (a fleet in being, fighters kept
	// back to defend the homeland) rather than being destroyed.
	frac := 0.04 * clamp(1/math.Max(ratio, 0.01), 0.3, 1.5) / luck
	lost := 0.0
	port := c.portShips()
	airWar := c.inReach(w.Enemy) // the air forces fight it out in the air war (air.go)
	for id, n := range c.Military.Units {
		if isShip(id) {
			n = port[id] // fleets at sea fight their own battles
		}
		if ut := unitTypeByID[id]; ut != nil && reachWeight[id] > 0 {
			if airWar && ut.Branch == "air" {
				continue // counted once, not twice
			}
			d := n * frac
			c.Military.Units[id] -= d
			lost += d * ut.Power * c.unitQuality(ut)
		}
	}
	w.PolLoss += lost
	dealt := math.Min(pol*0.06*luck, e.MilitaryStock*0.05)
	e.MilitaryStock = math.Max(0, e.MilitaryStock-dealt)
	w.EnemyLoss += dealt

	// Trade war: raids on shipping and, later, bombing.
	era := 0.5
	if !c.Date.Before(1936, 1) {
		era = 1
	}
	e.GDP *= 1 - 0.004*clamp(ratio, 0, 3)*seaDependence(w.Enemy)
	p.GDP *= 1 - 0.006*clamp(1/math.Max(ratio, 0.01), 0, 3)*era*seaDependence(c.me())
	p.Stability = clamp(p.Stability-0.5*c.warWeariness(), 0, 100)

	// Pressure: who is winning; distance tires both sides.
	w.Pressure += clamp(3*math.Log(math.Max(ratio, 0.01)), -6, 6) + 1.5
	w.PolFront, w.EnemyFront = pol, enemy
	w.Report = fmt.Sprintf("no land front; at sea and in the air our %.0f vs their %.0f (%s)", pol, enemy, balanceText(enemy/math.Max(pol, 1)))

	if c.hasPendingPeace(w.Enemy) || w.PeaceOffered > 0 && w.Weeks-w.PeaceOffered < 12 {
		return
	}
	// Land taken by landings: a nation that has lost most of it gives up.
	held, total := 0.0, 0.0
	for r, reg := range c.Regions {
		if reg.Owner == w.Enemy {
			total += reg.Value
			if c.regionController(r) == c.me() {
				held += reg.Value
			}
		}
	}
	if total > 0 && held/total > 0.5 {
		w.PeaceOffered = w.Weeks
		c.offerPeace(w, "annex")
		return
	}
	if w.Months < 6 {
		return
	}
	terms := ""
	switch {
	case w.Pressure > 30:
		terms = "reparations"
	case w.Pressure < -30:
		terms = "indemnity"
	case w.Months >= 9 && !c.noCompromise(w.Enemy):
		terms = "white"
	}
	if terms != "" {
		w.PeaceOffered = w.Weeks
		c.offerPeace(w, terms)
	}
}

// noCompromise: a democratic great power makes no compromise peace with a
// fascist aggressor — Britain in 1940 did not.
func (c *Campaign) noCompromise(id string) bool {
	return c.camp(c.me()) == CampFascist && c.camp(id) == CampDemocracy && c.profile(id).Great
}

// indemnity: what a beaten Poland pays, 4% of a year's GDP.
func (c *Campaign) indemnity(w *War) float64 {
	return math.Round(c.Player().GDP * 0.04)
}

// reparations: what a beaten enemy pays Poland.
func (c *Campaign) reparations(w *War) float64 {
	return math.Round(math.Min(c.Player().GDP*0.04, c.Nations[w.Enemy].GDP*0.03))
}

// checkTotalConquest: a nation all of whose land Poland holds at the peace
// ceases to exist as an independent state.
func (c *Campaign) checkTotalConquest(id string) {
	n, have := 0, false
	for r, reg := range c.Regions {
		if reg.Owner != id {
			continue
		}
		have = true
		if c.regionController(r) == id {
			n++
		}
	}
	if !have || n > 0 || c.controller(id) != id {
		return
	}
	e := c.Nations[id]
	for _, t := range append([]*Treaty(nil), c.Treaties...) {
		if t.Has(id) {
			c.removeTreaty(t)
		}
	}
	c.Control[id] = c.me()
	e.MilitaryStock = 0
	c.Tension[id] = 0
	c.logf("world", "%s ceases to exist as an independent state: all its land is Polish.", e.Name)
}

// JoinAIWar: Poland enters a war between other powers on one side.
func (c *Campaign) JoinAIWar(warID string, sideA bool) error {
	if !c.Free && c.polish() {
		return &ActionError{"Joining the wars of others is part of free history (start a new game with it)."}
	}
	var aw *AIWar
	for _, x := range c.AIWars {
		if x.ID == warID {
			aw = x
		}
	}
	if aw == nil {
		return &ActionError{"No such war."}
	}
	side, opp := aw.SideA, aw.SideB
	if !sideA {
		side, opp = aw.SideB, aw.SideA
	}
	var targets []string
	for _, id := range opp {
		if id == c.me() || c.controller(id) != id || c.AtWar(id) || c.Nations[id] == nil {
			continue
		}
		if c.allied(c.me(), id) {
			return &ActionError{c.playerName() + " is allied with " + c.Nations[id].Name + ": denounce the alliance first."}
		}
		targets = append(targets, id)
	}
	if len(targets) == 0 {
		return &ActionError{c.playerName() + " is already fighting everyone on that side."}
	}
	var names []string
	for _, id := range side {
		names = append(names, nationLabel(c, id))
	}
	c.logf("war", "%s enters the %s on the side of %s.", c.playerName(), aw.Name, strings.Join(names, ", "))
	for _, id := range targets {
		c.goToWar(id)
		if w := c.war(id); w != nil {
			for _, a := range side {
				if c.controller(a) == a && c.Nations[a] != nil && !contains(w.Allies, a) {
					w.Allies = append(w.Allies, a)
				}
			}
		}
	}
	for _, a := range side {
		if c.controller(a) == a {
			c.changeRelations(a, 20, 10)
		}
	}
	return nil
}
