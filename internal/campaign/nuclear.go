package campaign

import (
	"fmt"
	"math"
	"strings"
)

// Atomic bombs: the Nuclear Weapon technology gives Poland its first bomb;
// more are built one at a time. A bomb is dropped by a bomber squadron on an
// enemy army concentration or on the enemy capital. Two bombs, or one on the
// capital, break the enemy's will: it surrenders. The world never looks at
// Poland the same way again, and a nuclear enemy strikes back.

const (
	nukeCost   = 300 // mln zł from the treasury
	nukeMonths = 6
)

// capitals are the regions holding the enemy capitals.
var capitals = map[string]string{
	"GER": "Brandenburg & Berlin", "SOV": "Moscow", "CZE": "Bohemia", "LTU": "Lithuania",
}

// NukeTarget is a possible target of an atomic strike.
type NukeTarget struct {
	Region   int     `json:"region"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"` // army or capital
	Strength float64 `json:"strength,omitempty"`
}

// nuclearReady reports whether Poland can drop a bomb.
func (c *Campaign) nuclearReady() (bool, string) {
	switch {
	case !c.Tech.Researched["nuclear_weapon"]:
		return false, "Poland has no atomic bomb."
	case c.Military.Nukes < 1:
		return false, "No bomb is ready."
	case c.Military.Units["bomber"] < 1:
		return false, "A bomb needs a bomber squadron to carry it."
	}
	return true, ""
}

// BuildNuke starts building an atomic bomb.
func (c *Campaign) BuildNuke() error {
	p := c.Player()
	switch {
	case !c.Tech.Researched["nuclear_weapon"]:
		return &ActionError{"Research the Nuclear Weapon first."}
	case c.Military.NukeBuild > 0:
		return &ActionError{"A bomb is already being built."}
	case p.Treasury < nukeCost:
		return &ActionError{fmt.Sprintf("A bomb costs %d mln zł from the treasury.", nukeCost)}
	}
	p.Treasury -= nukeCost
	c.Military.NukeBuild = nukeMonths
	c.logf("military", "An atomic bomb is being built (%d mln zł, %d months).", nukeCost, nukeMonths)
	return nil
}

// nuclearTick advances bomb building.
func (c *Campaign) nuclearTick() {
	if c.Military.NukeBuild > 0 {
		c.Military.NukeBuild--
		if c.Military.NukeBuild == 0 {
			c.Military.Nukes++
			c.logf("military", "An atomic bomb is ready (%d in all).", c.Military.Nukes)
		}
	}
}

// firstBomb: the research ends with a working device.
func (c *Campaign) firstBomb() {
	c.Military.Nukes++
	c.logf("military", "Poland has an atomic bomb. The test in the Polesie marshes is heard of in every capital.")
	for id, n := range c.Nations {
		if id != PlayerNation && c.controller(id) == id {
			n.Relations = clamp(n.Relations-5, -100, 100)
		}
	}
}

// nukeTargets lists the targets on a front: the enemy concentrations and
// the capital.
func (c *Campaign) nukeTargets(w *War) []NukeTarget {
	out := []NukeTarget{}
	if w.forces == nil && len(c.Regions) > 0 {
		def, _ := c.regionDefence()
		c.deployEnemy(w, def, c.rng(), false)
	}
	for _, e := range c.enemyEstimates(w) {
		out = append(out, NukeTarget{e.Region, e.Name, "army", e.Strength})
	}
	if name, ok := capitals[w.Enemy]; ok {
		if r := c.regionByName(name); r > 0 && c.regionController(r) == w.Enemy {
			out = append(out, NukeTarget{Region: r, Name: name, Kind: "capital"})
		}
	}
	return out
}

// NuclearStrike drops a bomb on region r of the enemy.
func (c *Campaign) NuclearStrike(enemy string, r int) error {
	if ok, why := c.nuclearReady(); !ok {
		return &ActionError{why}
	}
	w := c.war(enemy)
	if w == nil {
		return &ActionError{"Poland is not at war with " + nationLabel(c, enemy) + "."}
	}
	var target *NukeTarget
	for _, t := range c.nukeTargets(w) {
		if t.Region == r {
			t := t
			target = &t
		}
	}
	if target == nil {
		return &ActionError{"Not a target: an enemy army on the front or the enemy capital."}
	}
	e := c.Nations[enemy]
	p := c.Player()
	c.Military.Nukes--
	w.Nuked++
	first := !c.Flags[FlagPolishNuclearUse]
	c.Flags[FlagPolishNuclearUse] = true
	if c.Nuked == nil {
		c.Nuked = map[int]string{}
	}
	c.Nuked[r] = c.Date.String()
	if target.Kind == "capital" {
		w.CapitalHit = true
		lost := e.MilitaryStock * 0.1
		e.MilitaryStock -= lost
		w.EnemyLoss += lost
		e.GDP *= 0.92
		e.BaseGDP *= 0.95
		e.Population = math.Max(0, e.Population-0.4)
		e.Stability = math.Max(0, e.Stability-30)
		c.logf("war", "ATOMIC STRIKE on %s. The centre of the city is gone; the dead are counted in hundreds of thousands. The government of %s has lost control of its capital.",
			c.Regions[r].Name, e.Name)
	} else {
		destroyed := w.forces[r] * 0.85
		w.forces[r] -= destroyed
		e.MilitaryStock = math.Max(0, e.MilitaryStock-destroyed)
		w.EnemyLoss += destroyed
		e.Population = math.Max(0, e.Population-0.08)
		c.logf("war", "ATOMIC STRIKE on the army of %s in %s: about %.0f of its strength is destroyed in a single flash. Tens of thousands of soldiers and civilians are dead.",
			e.Name, c.Regions[r].Name, destroyed)
	}
	// The world's answer.
	for id, n := range c.Nations {
		if id == PlayerNation || c.controller(id) != id {
			continue
		}
		d := -25.0
		switch {
		case id == enemy:
			d = -50
		case id == "USA" || id == "GBR":
			d = -35
		}
		n.Relations = clamp(n.Relations+d, -100, 100)
	}
	p.Stability = math.Max(0, p.Stability-3)
	if first {
		c.logf("world", "The world recoils: Poland is the first nation to use the atomic bomb in war. Every government, friend or foe, reconsiders its relations with Warsaw.")
	}
	if c.nuclearPower(enemy) {
		c.retaliation(enemy)
	}
	if w.Nuked >= 2 || w.CapitalHit {
		c.nuclearSurrender(w)
	}
	return nil
}

// retaliation: a nuclear enemy answers in kind.
func (c *Campaign) retaliation(enemy string) {
	p := c.Player()
	p.GDP *= 0.85
	p.Capital *= 0.9
	p.Population *= 0.97
	p.Stability = math.Max(0, p.Stability-25)
	c.logf("war", "%s strikes back with its own bombs. Polish cities burn; a tenth of the country's industry is gone.", nationLabel(c, enemy))
}

// nuclearSurrender ends the war: the enemy gives up the borderlands and
// leaves every war it is fighting.
func (c *Campaign) nuclearSurrender(w *War) {
	enemy := w.Enemy
	name := c.Nations[enemy].Name
	c.logf("war", "%s surrenders unconditionally. The atomic bomb has ended the war.", name)
	for r, reg := range c.Regions {
		if reg.Owner == enemy && c.regionController(r) == enemy && c.annexable(r) && c.Nuked[r] == "" {
			c.setRegionController(r, PlayerNation)
		}
	}
	// Every war it fights ends first, so the peace with Poland is not a
	// separate peace behind the allies' backs.
	var fallen []string
	for _, aw := range append([]*AIWar(nil), c.AIWars...) {
		switch {
		case contains(aw.SideA, enemy):
			c.endAIWar(aw, false)
			fallen = append(fallen, aw.Name)
		case contains(aw.SideB, enemy):
			c.endAIWar(aw, true)
			fallen = append(fallen, aw.Name)
		}
	}
	if len(fallen) > 0 {
		c.logf("world", "%s ends: %s lays down its arms on every front.", strings.Join(fallen, ", "), name)
	}
	c.makePeace(w, "annex")
}
