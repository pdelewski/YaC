package campaign

import (
	"fmt"
	"math"
	"math/rand"
)

// The carrier strike: Pearl Harbor, Taranto, a blow at Scapa Flow. A fleet
// with aircraft carriers sails to an enemy's fleet base and its aircraft
// attack the ships there. Struck as the act that starts a war — or in the
// first month of a war we started — it catches the ships at anchor; later
// the enemy is on alert and it is an ordinary battle.

const FleetStrike = "strike"

// strikeOrder: the checks for a carrier strike on a zone; the navy struck
// is the strongest foreign one based there.
func (c *Campaign) strikeOrder(f *Fleet, zone string) error {
	if _, ok := seaZoneIdx[zone]; !ok {
		return &ActionError{"Unknown sea zone."}
	}
	if f.Ships["carrier"] < 1 {
		return &ActionError{"A strike needs aircraft carriers in the fleet."}
	}
	victim, best := "", 0.0
	for _, id := range c.NationOrder {
		if id == c.me() || c.controller(id) != id || c.allied(c.me(), id) {
			continue
		}
		if p := c.presence(id, zone); p > best {
			victim, best = id, p
		}
	}
	if victim == "" || best < 1 {
		return &ActionError{"No foreign fleet is based in the " + zoneName(zone) + "."}
	}
	if zonePath(f.Zone, zone) == nil && f.Zone != zone {
		return &ActionError{"The " + zoneName(zone) + " cannot be reached from here."}
	}
	f.Victim, f.From = victim, f.Zone
	f.Target, f.Region = zone, 0
	if f.Zone == zone {
		f.Target = ""
	}
	return nil
}

// strikeSurprise: whether a strike on victim's fleet would come as a
// surprise.
func (c *Campaign) strikeSurprise(victim string) bool {
	if !c.AtWar(victim) {
		return true // the strike starts the war
	}
	w := c.war(victim)
	return w != nil && w.Aggressor && w.Weeks < 4
}

// carrierStrikes: fleets that have reached the base they were sent to
// strike attack it (in navalMonth, after the fleets sail).
func (c *Campaign) carrierStrikes(rng *rand.Rand) map[*Fleet]bool {
	struck := map[*Fleet]bool{}
	for _, f := range c.Fleets {
		if f.Order != FleetStrike || f.Target != "" {
			continue
		}
		if c.strikeBase(f, rng) {
			struck[f] = true // the striking force does not fight a battle too
		}
	}
	return struck
}

func (c *Campaign) strikeBase(f *Fleet, rng *rand.Rand) bool {
	v, zone := f.Victim, f.Zone
	back := func() {
		f.Order, f.Target = FleetHold, ""
		if f.From != "" && f.From != zone {
			f.Order, f.Target = FleetMove, f.From // the striking force turns for home
		}
		f.Victim, f.From = "", ""
	}
	if v == "" || c.Nations[v] == nil || c.controller(v) != v || c.allied(c.me(), v) {
		f.Report = "The strike was called off."
		back()
		return false
	}
	surprise := c.strikeSurprise(v)
	if !c.AtWar(v) {
		// The strike is the declaration of war.
		c.logf("war", "Without a declaration of war, our carriers' aircraft strike the %s fleet in the %s.", adjective(v), zoneName(zone))
		if c.me() == "JPN" && v == "USA" && c.Flags[FlagEmbargo] && !c.Flags[FlagPearlHarbor] {
			c.japanStrikesSouth() // and the south: Malaya, the Philippines, the Indies
			c.dropPending("jpn_hull_note")
		} else {
			c.goToWar(v)
		}
	}
	E := c.presence(v, zone)
	if E < 1 {
		f.Report = "The enemy fleet had left the " + zoneName(zone) + "."
		back()
		return false
	}
	air := c.fleetPower(f, true) * c.fleetCarrierShare([]*Fleet{f})
	luck := 0.8 + 0.4*rng.Float64()
	w := c.war(v)
	if !surprise {
		// The enemy is on alert: fighters up, ships at sea — a battle.
		f.Order, f.Victim = FleetHold, ""
		f.Report = "No surprise: the enemy was ready, and the strike became a battle."
		c.logf("war", "Our carriers strike the %s fleet in the %s, but it is on alert: no surprise, a battle.", adjective(v), zoneName(zone))
		return false
	}
	// Ships at anchor: the aircraft can sink at most the battle line in
	// harbour; the carriers, if any, are at sea.
	hit := math.Min(0.6, air*0.5*luck/E)
	d := hit * E
	key := v + ":" + zone
	if v == "USA" && pacificZones[zone] {
		key = "USA:pacific" // the Pacific Fleet: its battle line lies at Pearl Harbor
	}
	if c.Struck == nil {
		c.Struck = map[string]float64{}
	}
	c.Struck[key] = 1 - (1-c.Struck[key])*(1-hit)
	if w != nil {
		c.enemyLoss(w, d)
	}
	// Our losses: aircraft shot down, a few ships hit by the guns ashore.
	lost := 0.0
	frac := clamp(0.02/luck+0.03*(1-hit), 0.01, 0.06)
	for id, n := range f.Ships {
		x := n * frac * 0.5
		if id == "carrier" {
			x = n * frac * 0.2
		}
		f.Ships[id] = n - x
		c.Military.Units[id] = math.Max(0, c.Military.Units[id]-x)
		lost += x
	}
	result := "a heavy blow"
	switch {
	case hit >= 0.45:
		result = "the battle line is sunk or burning in the harbour"
	case hit < 0.2:
		result = "too few aircraft: most of the ships survive"
	}
	text := fmt.Sprintf("Surprise attack on the %s fleet in the %s: %s. About %.0f%% of its ships there are sunk or crippled; we lose %.1f ships' worth of aircraft and crews.",
		adjective(v), zoneName(zone), result, hit*100, lost)
	c.logf("war", "%s", text)
	z := seaZones[seaZoneIdx[zone]]
	c.SeaBattles = append(c.SeaBattles, SeaBattle{Zone: zone, Name: z.Name, X: z.X, Y: z.Y, Won: true, Text: text, Kind: "strike"})
	f.Report = fmt.Sprintf("Struck the %s fleet in the %s: %.0f%% of its ships hit.", adjective(v), zoneName(zone), hit*100)
	back()
	return true
}

// struck: the share of a navy's ships in a zone still out of action after
// a carrier strike.
func (c *Campaign) struck(id, zone string) float64 {
	if id == "USA" && pacificZones[zone] {
		return 0 // usPacificFleet counts it, with the American recovery
	}
	return c.Struck[id+":"+zone]
}

// repairs: struck ships are raised and repaired, or replaced.
func (c *Campaign) repairs() {
	for k, v := range c.Struck {
		if k == "USA:pacific" {
			continue
		}
		if v *= 0.93; v < 0.02 {
			delete(c.Struck, k)
		} else {
			c.Struck[k] = v
		}
	}
}

// dropPending removes a pending event that no longer applies.
func (c *Campaign) dropPending(id string) {
	out := c.PendingEvents[:0]
	for _, pe := range c.PendingEvents {
		if pe.ID != id {
			out = append(out, pe)
		}
	}
	c.PendingEvents = out
}
