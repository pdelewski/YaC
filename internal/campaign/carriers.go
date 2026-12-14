package campaign

import "math"

// Carriers and naval air power. A carrier's aircraft strike first and far:
// in a battle at sea each side's ships count for more in proportion to the
// air power over them (the carriers' share of the fleet, against the
// enemy's); they cover a landing from the air and raid the coast beyond
// the guns' range. The computer's navies have carriers in the share their
// country built them.

// fleetCarrierShare: the part of a fleet's power that flies.
func (c *Campaign) fleetCarrierShare(fleets []*Fleet) float64 {
	air, all := 0.0, 0.0
	for _, f := range fleets {
		for id, n := range f.Ships {
			ut := unitTypeByID[id]
			if ut == nil {
				continue
			}
			v := n * ut.Power * c.unitQuality(ut)
			all += v
			if id == "carrier" {
				air += v
			}
		}
	}
	if all == 0 {
		return 0
	}
	return air / all
}

// aiCarrierShare: the carriers' part of a computer navy, by the year.
func (c *Campaign) aiCarrierShare(id string) float64 {
	y := float64(c.Date.Year) + float64(c.Date.Month-1)/12
	ramp := func(from, to, a, b float64) float64 {
		return a + (b-a)*clamp((y-from)/(to-from), 0, 1)
	}
	switch id {
	case "JPN":
		s := ramp(1922, 1941, 0.05, 0.35)
		if y > 1942.5 {
			s *= 0.7 // Midway: four fleet carriers and their crews lost
		}
		return s
	case "USA":
		return ramp(1925, 1944, 0.05, 0.45) // the Essex class from 1943
	case "GBR":
		return ramp(1922, 1944, 0.05, 0.2)
	case "FRA", "ITA", "GER", "SOV":
		return 0.02
	}
	return 0
}

// navalAirEdge: how much more each side's ships are worth for the air
// power over them: the side with more carriers sees and strikes first.
func navalAirEdge(ours, theirs float64) (float64, float64) {
	d := ours - theirs
	return 1 + math.Max(0, d)*1.5, 1 + math.Max(0, -d)*1.5
}

// enemyCarrierShare: the carriers' part of the enemy navies in a zone.
func (c *Campaign) enemyCarrierShare(enemies map[string]float64) float64 {
	air, all := 0.0, 0.0
	for id, p := range enemies {
		air += p * c.aiCarrierShare(id)
		all += p
	}
	if all == 0 {
		return 0
	}
	return air / all
}

// carrierCover: air cover a fleet's carriers give a landing in this zone
// (a multiplier on the assault, up to +40%).
func (c *Campaign) carrierCover(zone string) float64 {
	var here []*Fleet
	for _, f := range c.Fleets {
		if f.Zone == zone && f.Order != FleetRaid {
			here = append(here, f)
		}
	}
	return 1 + 0.4*math.Min(1, 2*c.fleetCarrierShare(here))
}

// carrierStrike: what a bombarding fleet's aircraft add to its guns
// against a coast (power of its carriers).
func (c *Campaign) carrierStrike(f *Fleet) float64 {
	n := f.Ships["carrier"]
	if n <= 0 {
		return 0
	}
	ut := unitTypeByID["carrier"]
	return n * ut.Power * c.unitQuality(ut) * 0.12
}

// pacificBases: where the Allied navies fight a Japan the player governs,
// after Pearl Harbor: America comes west across the Pacific year by year —
// the Coral Sea and Hawaii in 1942, the Solomons and the Gilberts in 1943,
// the Marianas and Leyte in 1944, Okinawa in 1945; Britain's Far Eastern
// fleet is gone with the Prince of Wales and the Repulse.
func (c *Campaign) pacificBases(id string) map[string]float64 {
	if !c.japanPlayed() || !c.Flags[FlagPearlHarbor] {
		return nil
	}
	y := float64(c.Date.Year) + float64(c.Date.Month-1)/12
	switch id {
	case "USA":
		switch {
		case y < 1943:
			return map[string]float64{"atlantic_w": 0.5, "pacific_e": 0.1, "hawaii": 0.25, "s_pacific": 0.08, "c_pacific": 0.02}
		case y < 1944:
			return map[string]float64{"atlantic_w": 0.5, "pacific_e": 0.05, "hawaii": 0.12, "s_pacific": 0.12, "c_pacific": 0.13, "pacific_w": 0.03}
		case y < 1945:
			return map[string]float64{"atlantic_w": 0.5, "hawaii": 0.05, "c_pacific": 0.1, "s_pacific": 0.05, "pacific_w": 0.18, "s_china": 0.05, "java": 0.02}
		}
		return map[string]float64{"atlantic_w": 0.5, "c_pacific": 0.03, "pacific_w": 0.2, "e_china": 0.12, "s_china": 0.08, "java": 0.03}
	case "GBR":
		pb := map[string]float64{}
		for z, v := range navalBases["GBR"] {
			pb[z] = v
		}
		pb["indian"] += pb["s_china"]
		delete(pb, "s_china")
		if y >= 1944.5 {
			pb["java"] = 0.03 // the British Pacific Fleet
		}
		return pb
	}
	return nil
}

// pacificZones: the waters of the war in the Pacific.
var pacificZones = map[string]bool{
	"pacific_w": true, "pacific_n": true, "pacific_e": true, "s_china": true, "japan_sea": true,
	"e_china": true, "java": true, "s_pacific": true, "c_pacific": true, "hawaii": true,
}

// usPacificFleet: after Pearl Harbor the Pacific Fleet is a wreck of
// battleships and three carriers; the new carriers come from 1943.
func (c *Campaign) usPacificFleet(zone string) float64 {
	if !pacificZones[zone] || !c.Flags[FlagPearlHarbor] || !c.japanPlayed() {
		return 1
	}
	// What the Japanese carriers left of the battle line at Pearl Harbor
	// (nothing struck, nothing lost), then the shipyards' recovery.
	left := 1 - c.Struck["USA:pacific"]
	y := float64(c.Date.Year) + float64(c.Date.Month-1)/12
	return clamp(left+0.45*math.Max(0, y-1942), left, 1.4)
}
