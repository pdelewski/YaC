package campaign

import "fmt"

// Political camps, for any nation and any player. Diplomacy asks whether
// two governments can stand each other, not whether one of them is Poland.

const (
	CampDemocracy     = "democracy"
	CampAuthoritarian = "authoritarian"
	CampFascist       = "fascist"
	CampCommunist     = "communist"
)

// camp of a nation now: the player's follows its own regime, an AI
// nation's follows history (and the flags that changed it).
func (c *Campaign) camp(id string) string {
	if id == c.me() {
		switch {
		case id == "SOV" && !c.Flags[FlagSovietDefeated]:
			return CampCommunist
		case c.Politics.Regime == RegimeDemocracy:
			return CampDemocracy
		case c.Politics.Regime == RegimeDictatorship:
			return CampFascist
		}
		return CampAuthoritarian
	}
	switch id {
	case "SOV":
		if c.Flags[FlagSovietDefeated] {
			return CampAuthoritarian
		}
		return CampCommunist
	case "GER":
		if c.Flags[FlagNazi] && !c.Flags[FlagGermanyDefeated] {
			return CampFascist
		}
		if c.Flags[FlagGermanyDefeated] || c.Date.Before(1933, 1) {
			return CampDemocracy
		}
		return CampAuthoritarian
	case "ITA":
		if c.Date.Before(1922, 10) || c.Flags[FlagGermanyDefeated] {
			return CampDemocracy
		}
		return CampFascist
	case "JPN":
		if c.Flags[FlagJapanDefeated] {
			return CampDemocracy
		}
		if c.Flags[FlagJapanMilitarist] || !c.Date.Before(1936, 3) {
			return CampFascist
		}
		return CampDemocracy
	case "CHN":
		if c.Flags["fe_prc"] {
			return CampCommunist
		}
		return CampAuthoritarian
	case "POL":
		if c.Date.Before(1926, 5) {
			return CampDemocracy
		}
		return CampAuthoritarian
	case "HUN", "ROU", "LTU", "LVA":
		if c.Date.Before(1926, 1) && id != "HUN" {
			return CampDemocracy
		}
		return CampAuthoritarian
	}
	return CampDemocracy // France, Britain, America, Czechoslovakia, Sweden, the Netherlands
}

// campAffinity: how two camps get on, −20..+10.
func campAffinity(a, b string) float64 {
	switch {
	case a == b && a != CampAuthoritarian:
		return 10
	case a == CampCommunist || b == CampCommunist:
		return -20
	case a == CampDemocracy && b == CampFascist || a == CampFascist && b == CampDemocracy:
		return -15
	}
	return 0
}

// rivalPairs: the lasting quarrels of the interwar world.
var rivalPairs = [][2]string{
	{"GER", "FRA"}, {"GER", "SOV"}, {"GER", "CZE"}, {"GER", "POL"},
	{"SOV", "POL"}, {"SOV", "ROU"}, {"SOV", "JPN"},
	{"JPN", "CHN"}, {"JPN", "USA"},
	{"HUN", "CZE"}, {"HUN", "ROU"}, {"POL", "LTU"},
	{"ITA", "FRA"},
}

// rivals: a lasting quarrel, or a war being fought.
func (c *Campaign) rivals(a, b string) bool {
	for _, p := range rivalPairs {
		if p[0] == a && p[1] == b || p[0] == b && p[1] == a {
			return true
		}
	}
	if a == c.me() {
		return c.AtWar(b)
	}
	if b == c.me() {
		return c.AtWar(a)
	}
	return c.aiWarBetween(a, b) != nil
}

// nationsBorder: a land border between two nations' present territory.
func (c *Campaign) nationsBorder(a, b string) bool {
	for r := 1; r < len(c.Regions); r++ {
		if c.regionController(r) != a {
			continue
		}
		for _, nb := range c.Regions[r].Neighbours {
			if c.regionController(nb) == b {
				return true
			}
		}
	}
	return false
}

// sharedThreat: how much partner id also fears the player's enemies.
func (c *Campaign) sharedThreat(id string) float64 {
	shared := 0.0
	for _, x := range c.NationOrder {
		n := c.Nations[x]
		if x == id || x == c.me() || n == nil || c.controller(x) != x {
			continue
		}
		hostile := c.AtWar(x) || c.Hostility(x) > 30 && n.Relations < 0
		if !hostile || c.allied(id, x) {
			continue
		}
		switch {
		case c.rivals(id, x):
			shared += 15
		case c.profile(x).Great && campAffinity(c.camp(id), c.camp(x)) < 0:
			shared += 15 // the partner fears that power's creed
		case c.profile(x).Great && c.nationsBorder(id, x):
			shared += 10
		}
	}
	return shared
}

// treatyBinds: a treaty that obliges ally to defend victim against an attacker.
func (c *Campaign) treatyBinds(ally, victim string, attackers []string) bool {
	for _, t := range c.Treaties {
		if !t.Has(ally) || !t.Has(victim) {
			continue
		}
		if t.Type != TreatyAlliance && !(t.Type == TreatyGuarantee && t.B == victim) {
			continue
		}
		if t.Against == "" || contains(attackers, t.Against) {
			return true
		}
	}
	return false
}

// callToArms: when a new war starts between computer powers, their allies
// answer — whoever they are. An AI ally comes to the defence of a nation
// it is bound to (a great power reliably, a small one when it dares); the
// player is asked whenever a nation on either side is its ally.
func (c *Campaign) callToArms() {
	for _, w := range c.AIWars {
		if c.Flags["called:"+w.ID] {
			continue
		}
		c.Flags["called:"+w.ID] = true
		if w.Start != c.Date.String() {
			continue // an old war (or a save from before this rule)
		}
		// Computer allies defend.
		for _, victim := range append([]string(nil), w.SideB...) {
			for _, ally := range c.NationOrder {
				n := c.Nations[ally]
				if n == nil || ally == c.me() || ally == victim || contains(w.SideA, ally) || contains(w.SideB, ally) ||
					c.controller(ally) != ally || !c.treatyBinds(ally, victim, w.SideA) {
					continue
				}
				friendOfAttacker := false
				for _, a := range w.SideA {
					friendOfAttacker = friendOfAttacker || c.allied(ally, a)
				}
				if friendOfAttacker {
					continue
				}
				if !c.profile(ally).Great && c.rng().Float64() < 0.5 {
					c.logf("world", "%s does not come to the aid of %s.", n.Name, nationLabel(c, victim))
					continue
				}
				c.joinAIWar(w, ally, false)
			}
		}
		// The player's allies ask for help.
		if contains(w.SideA, c.me()) || contains(w.SideB, c.me()) {
			continue
		}
		for _, side := range []struct {
			ids, other []string
			a          bool
		}{{w.SideB, w.SideA, false}, {w.SideA, w.SideB, true}} {
			for _, x := range side.ids {
				if x == c.me() || c.controller(x) != x {
					continue
				}
				binds := c.treatyBinds(c.me(), x, side.other)
				if side.a {
					binds = c.allied(c.me(), x) // an ally that attacks asks, it cannot demand
				}
				enemyFriend, newEnemy := false, false
				for _, o := range side.other {
					enemyFriend = enemyFriend || c.allied(c.me(), o)
					newEnemy = newEnemy || c.Nations[o] != nil && c.controller(o) == o && !c.AtWar(o)
				}
				if !binds || enemyFriend || !newEnemy {
					continue // nothing to ask: already at war with them all
				}
				var text string
				if side.a {
					text = fmt.Sprintf("Our ally %s has gone to war: %s. It asks us to join. The treaty does not oblige us — but it will remember.", nationLabel(c, x), w.Name)
				} else {
					text = fmt.Sprintf("%s is attacked: %s. Our treaty binds us to its defence. Declare war, or stay out and lose an ally's trust.", nationLabel(c, x), w.Name)
				}
				c.offerJoin(w, side.a, text)
				break
			}
		}
	}
}
