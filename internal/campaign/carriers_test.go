package campaign

import "testing"

// Carriers win battles at sea: the same weight of ships does more harm to
// the enemy and suffers less when a third of it flies.
func TestCarriersWinAtSea(t *testing.T) {
	base := autopilotWorld(t, "JPN", 1942, 2, nil)
	if !base.AtWar("USA") {
		t.Fatal("Japan should be at war with America in 1942")
	}
	fight := func(ships map[string]float64) (usLost, ourLost float64) {
		c := autopilotWorld(t, "JPN", 1942, 2, nil)
		c.Fleets = nil
		for id := range c.Military.Units {
			if isShip(id) {
				c.Military.Units[id] = 0
			}
		}
		for id, n := range ships {
			c.Military.Units[id] = n
		}
		c.Fleets = []*Fleet{{ID: "kb", Name: "Kidō Butai", Zone: "hawaii", Ships: copyMap(ships), Order: FleetHold}}
		before, ours := c.navy("USA"), 0.0
		for _, n := range ships {
			ours += n
		}
		c.navalMonth()
		left := 0.0
		for _, n := range c.Fleets[0].Ships {
			left += n
		}
		return before - c.navy("USA"), ours - left
	}
	airUS, airOurs := fight(map[string]float64{"carrier": 10, "destroyer": 40})
	gunUS, gunOurs := fight(map[string]float64{"destroyer": 120})
	if airUS <= gunUS {
		t.Errorf("carriers should sink more: %.0f with carriers, %.0f with destroyers only", airUS, gunUS)
	}
	if airOurs/50 >= gunOurs/120 {
		t.Errorf("carriers should lose a smaller share: %.2f vs %.2f", airOurs/50, gunOurs/120)
	}
}

// A carrier fleet covers a landing; the American fleet comes west as the
// war goes on.
func TestCarrierCoverAndTheAmericanAdvance(t *testing.T) {
	c := autopilotWorld(t, "JPN", 1942, 2, nil)
	c.Fleets = []*Fleet{{ID: "kb", Zone: "s_china", Ships: map[string]float64{"carrier": 6, "destroyer": 20}, Order: FleetHold}}
	if cv := c.carrierCover("s_china"); cv < 1.3 {
		t.Errorf("a carrier fleet should cover a landing, got ×%.2f", cv)
	}
	if cv := c.carrierCover("java"); cv != 1 {
		t.Errorf("no cover where no carriers sail, got ×%.2f", cv)
	}
	early := c.presence("USA", "pacific_w")
	c.Date = Date{1944, 8}
	if late := c.presence("USA", "pacific_w"); late <= 2*early {
		t.Errorf("the American fleet should be in the Philippine Sea by 1944: %.0f, was %.0f", late, early)
	}
}

func copyMap(m map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for k, v := range m {
		out[k] = v
	}
	return out
}
