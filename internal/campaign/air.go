package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// The air force: no counters, but missions. Fighters fight for the sky over
// the fronts or defend Polish cities; bombers support the army, bomb the
// enemy's industry or strike its fleets. Enemy air forces do the same to
// Poland. Who holds the sky over a front tips the fighting there.

// Air missions.
const (
	AirFront     = "front"     // fighters: air superiority over the fronts
	AirDefend    = "defend"    // fighters: protect Polish cities and factories
	AirSupport   = "support"   // bombers: support the army, landings and airdrops
	AirStrategic = "strategic" // bombers: bomb the enemy's industry
	AirNaval     = "naval"     // bombers: strike enemy fleets
	AirReserve   = "reserve"   // bombers: kept back
)

// AirMissions describes the missions for the UI.
var AirMissions = map[string]string{
	AirFront:     "Fight for the sky over the fronts: whoever holds it fights better on the ground. Enemy bombers get through to Polish cities more easily.",
	AirDefend:    "Defend Polish cities and factories against enemy bombers; a third still flies over the fronts.",
	AirSupport:   "Bomb enemy troops: Polish attacks, defence, landings and airdrops are stronger, the more so with the sky held.",
	AirStrategic: "Bomb the enemy's factories and cities: its GDP and arms production fall; heavy losses without fighter cover, and the world disapproves.",
	AirNaval:     "Strike enemy warships off the Polish coast and wherever Polish fleets fight.",
	AirReserve:   "Keep the bombers back: no losses, no effect (an atomic bomb still needs one to carry it).",
}

// AirState is the air force's missions and last month's results.
type AirState struct {
	Fighters string    `json:"fighters"`
	Bombers  string    `json:"bombers"`
	Target   string    `json:"target,omitempty"` // strategic bombing target nation
	Raids    []AirRaid `json:"raids,omitempty"`  // this month's bombing raids (for the map)
	Report   []string  `json:"report,omitempty"`
	sea      float64   // bomber strength against ships this month
	skyByWar map[string]float64
}

// AirRaid is a bombing raid this month.
type AirRaid struct {
	From   int    `json:"from"` // region the bombers come from
	To     int    `json:"to"`   // region bombed
	Polish bool   `json:"polish"`
	Text   string `json:"text"`
}

var fighterWeight = map[string]float64{"fighter": 1, "jet_fighter": 1}
var bomberWeight = map[string]float64{"bomber": 1, "helicopter": 0.5}

func (c *Campaign) airPower(weights map[string]float64) float64 {
	p := 0.0
	for id, w := range weights {
		if ut := unitTypeByID[id]; ut != nil {
			p += c.Military.Units[id] * ut.Power * c.unitQuality(ut) * w
		}
	}
	return p
}

// airShare: the part of a nation's forces in the air, growing with the era.
func (c *Campaign) airShare(id string) float64 {
	s := 0.05
	switch {
	case !c.Date.Before(1939, 1):
		s = 0.12
	case !c.Date.Before(1930, 1):
		s = 0.08
	}
	switch {
	case id == "GER" && c.Flags[FlagNazi], id == "GBR", id == "USA":
		s *= 1.4
	case !c.profile(id).Great:
		s *= 0.7
	}
	return s
}

// airLoss destroys a share of the given air units, in armies and garrison.
func (c *Campaign) airLoss(weights map[string]float64, frac float64) float64 {
	frac = clamp(frac, 0, 0.5)
	lost := 0.0
	for id := range weights {
		n := c.Military.Units[id]
		if n <= 0 {
			continue
		}
		d := n * frac
		c.Military.Units[id] = n - d
		lost += d
		for _, a := range c.Armies {
			if a.Units[id] > 0 {
				a.Units[id] *= 1 - frac
			}
		}
	}
	return lost
}

// inReach: the enemy holds land within reach of bombers from Polish land
// (and the other way round).
func (c *Campaign) inReach(enemy string) bool {
	if len(c.Regions) == 0 {
		return true
	}
	d := map[int]int{}
	var queue []int
	for _, r := range c.polishRegions() {
		d[r] = 0
		queue = append(queue, r)
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if c.regionController(r) == enemy {
			return true
		}
		if d[r] >= 8 {
			continue
		}
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := d[nb]; !seen {
				d[nb] = d[r] + 1
				queue = append(queue, nb)
			}
		}
	}
	return false
}

// airMonth: a month of the air war, before the fighting on land and sea.
func (c *Campaign) airMonth() {
	air := &c.Air
	if air.Fighters == "" {
		air.Fighters = AirFront
	}
	if air.Bombers == "" {
		air.Bombers = AirSupport
	}
	air.Raids, air.Report = nil, nil
	air.sea = 0
	air.skyByWar = map[string]float64{}
	for _, w := range c.Wars {
		w.Sky, w.AirReport, w.AirSupport = 0, "", 0
	}
	if len(c.Wars) == 0 {
		return
	}
	rng := rand.New(rand.NewSource(c.Seed + int64(c.Turn)*7919 + 57))
	F, B := c.airPower(fighterWeight), c.airPower(bomberWeight)
	// Enemy air forces, and the share of the Polish one each front gets.
	type front struct {
		w      *War
		ef, eb float64
	}
	var fronts []front
	totalEA := 0.0
	for _, w := range c.Wars {
		if !c.inReach(w.Enemy) {
			continue
		}
		ea := c.Nations[w.Enemy].MilitaryStock * c.airShare(w.Enemy)
		if !c.polish() && w.Aggressor && w.Weeks < 24 {
			ea *= 0.5 // surprise: the enemy's aircraft are destroyed on the ground, and it takes months to replace them
		}
		fronts = append(fronts, front{w, ea * 0.6, ea * 0.4})
		totalEA += ea
	}
	if len(fronts) == 0 {
		return
	}
	frontF, homeF := F, 0.0
	if air.Fighters == AirDefend {
		frontF, homeF = F/3, F*2/3
	}
	aa := 0.0
	if ut := unitTypeByID["aa"]; ut != nil {
		aa = c.pool("aa") * ut.Power * c.unitQuality(ut)
	}
	fLost, bLost := 0.0, 0.0
	for _, f := range fronts {
		w, e := f.w, c.Nations[f.w.Enemy]
		share := (f.ef + f.eb) / math.Max(totalEA, 1)
		pf := frontF * share
		// Allied air forces help.
		for _, a := range w.Allies {
			if an := c.Nations[a]; an != nil && c.controller(a) == a {
				pf += an.MilitaryStock * c.airShare(a) * 0.6 * c.reliability(a) * 0.3
			}
		}
		luck := 0.85 + 0.3*rng.Float64()
		ratio := pf * luck / math.Max(f.ef, 1)
		sky := clamp(math.Log(math.Max(ratio, 0.01))/math.Log(3), -1, 1)
		w.Sky = sky
		air.skyByWar[w.Enemy] = sky
		// Dogfights.
		if pf > 0 && f.ef > 0 {
			// An outmatched fighter arm husbands itself: losses grow with the
			// odds only up to a point.
			fLost += c.airLoss(fighterWeight, 0.03*clamp(f.ef/math.Max(pf, 1), 0.3, 2)*share)
			c.enemyLoss(w, math.Min(f.ef*0.1, pf*0.05*luck))
		}
		parts := []string{skyText(sky)}
		// Polish bombers.
		pb := B * share
		cover := 0.5 + 0.5*math.Max(sky, 0) // escorts and a held sky protect them
		if pb > 0 && air.Bombers != AirReserve {
			bLost += c.airLoss(bomberWeight, 0.04*clamp(f.ef/math.Max(pf+1, 1), 0.2, 3)*(1.2-cover)*share)
		}
		switch air.Bombers {
		case AirSupport:
			if pb > 0 {
				s := clamp(pb*cover/math.Max(e.MilitaryStock*0.08, 1), 0, 1)
				w.AirSupport = s
				parts = append(parts, fmt.Sprintf("bombers support the army (%+.0f%%)", s*10))
			}
		case AirStrategic:
			if pb > 0 && (air.Target == "" || air.Target == w.Enemy) {
				d := math.Min(e.GDP*0.02, pb*0.7*cover*luck)
				e.GDP -= d
				e.MilitaryStock = math.Max(0, e.MilitaryStock-d*0.05)
				w.EnemyLoss += d * 0.05
				w.Pressure += d / math.Max(e.GDP, 1) * 300
				for _, id := range []string{"GBR", "USA", "SWE"} {
					if id != w.Enemy && c.Nations[id] != nil {
						c.Nations[id].Relations = clamp(c.Nations[id].Relations-1, -100, 100)
					}
				}
				if r := c.bombingTarget(w.Enemy); r > 0 {
					text := fmt.Sprintf("Polish bombers over %s: %.0f mln zł of %s's industry destroyed.", c.Regions[r].Name, d, e.Name)
					air.Raids = append(air.Raids, AirRaid{From: c.capitalRegion(), To: r, Polish: true, Text: text})
					parts = append(parts, fmt.Sprintf("bombing %s (%.0f mln zł)", c.Regions[r].Name, d))
				}
			}
		case AirNaval:
			air.sea += pb * cover
		}
		// Enemy bombers over Poland.
		eb := f.eb * luck
		defence := homeF*share + aa*share + pf*0.3
		if eb > 1 {
			hit := eb * 0.5 / (1 + defence/eb)
			target := c.polishIndustrialRegion()
			if !c.polish() {
				// A large country: only the industry near the front is in reach.
				var exposed float64
				exposed, target = c.exposedIndustry(w.Enemy)
				hit *= exposed * c.bomberReach(w.Enemy)
			}
			p := c.Player()
			hit = math.Min(hit, p.Capital*0.02) // a month of raids burns a part of a country, not all of it
			p.Capital = math.Max(0, p.Capital-hit*2)
			p.Stability = clamp(p.Stability-math.Min(1.5, hit/200)*c.warWeariness(), 0, 100)
			c.enemyLoss(w, math.Min(eb*0.2, defence*0.04))
			if r := target; r > 0 && hit >= 5 {
				text := fmt.Sprintf("%s bombs %s: %.0f %s of capital destroyed.", e.Name, c.Regions[r].Name, hit*2, c.mlnUnit())
				air.Raids = append(air.Raids, AirRaid{From: c.bombingTarget(w.Enemy), To: r, Text: text})
				parts = append(parts, fmt.Sprintf("enemy raids on %s (%.0f %s)", c.Regions[r].Name, hit*2, c.mlnUnit()))
			}
		}
		w.AirReport = strings.Join(parts, "; ")
		air.Report = append(air.Report, fmt.Sprintf("%s: %s.", w.Name, w.AirReport))
	}
	if fLost >= 0.05 || bLost >= 0.05 {
		c.logf("war", "Air war: we lose %.1f fighter and %.1f bomber squadrons. %s", fLost, bLost, strings.Join(air.Report, " "))
	} else {
		c.logf("war", "Air war: %s", strings.Join(air.Report, " "))
	}
}

func skyText(sky float64) string {
	switch {
	case sky > 0.5:
		return "the sky is ours"
	case sky > 0.15:
		return "we have the upper hand in the air"
	case sky < -0.5:
		return "the enemy rules the sky"
	case sky < -0.15:
		return "the enemy has the upper hand in the air"
	}
	return "the sky is contested"
}

// airEdge: how the air war changes the enemy's strength on a front.
func (c *Campaign) airEdge(w *War) float64 {
	return clamp(1-0.12*w.Sky-0.1*w.AirSupport, 0.7, 1.3)
}

// bombingTarget: the enemy's most valuable province it still holds.
func (c *Campaign) bombingTarget(id string) int {
	best, bv := 0, -1.0
	for r, reg := range c.Regions {
		if r > 0 && c.regionController(r) == id && reg.Value > bv {
			best, bv = r, reg.Value
		}
	}
	return best
}

// polishIndustrialRegion: the Polish province enemy bombers go for.
// exposedIndustry: the share of the player's industry within bomber range
// (two provinces) of land the enemy holds, and its most industrial
// province there.
func (c *Campaign) exposedIndustry(enemy string) (float64, int) {
	d := map[int]int{}
	var queue []int
	for r := range c.Regions {
		if r > 0 && c.regionController(r) == enemy {
			d[r] = 0
			queue = append(queue, r)
		}
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if d[r] >= 2 {
			continue
		}
		for _, nb := range c.Regions[r].Neighbours {
			if _, seen := d[nb]; !seen {
				d[nb] = d[r] + 1
				queue = append(queue, nb)
			}
		}
	}
	share, best, bi := 0.0, 0, -1.0
	for _, p := range c.Provinces {
		if p.Ceded || c.regionController(p.Region) != c.me() {
			continue
		}
		if _, ok := d[p.Region]; ok {
			share += p.Industry
			if p.Industry > bi {
				best, bi = p.Region, p.Industry
			}
		}
	}
	return math.Min(1, share), best
}

func (c *Campaign) polishIndustrialRegion() int {
	ps := append([]*Province(nil), c.Provinces...)
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].Industry > ps[j].Industry })
	for _, p := range ps {
		if !p.Ceded && c.regionController(p.Region) == c.me() {
			return p.Region
		}
	}
	return 0
}

// SetAirMissions sets the missions of fighters and bombers.
func (c *Campaign) SetAirMissions(fighters, bombers, target string) error {
	if fighters != AirFront && fighters != AirDefend {
		return &ActionError{"Fighters fly over the front or defend the country."}
	}
	switch bombers {
	case AirSupport, AirStrategic, AirNaval, AirReserve:
	default:
		return &ActionError{"Unknown bomber mission."}
	}
	if target != "" && c.Nations[target] == nil {
		return ErrUnknownNation
	}
	c.Air.Fighters, c.Air.Bombers, c.Air.Target = fighters, bombers, target
	return nil
}

// AirView summarises the air force for the UI.
type AirView struct {
	Fighters float64           `json:"fighters"`
	Bombers  float64           `json:"bombers"`
	AA       float64           `json:"aa"`
	Missions map[string]string `json:"missions"`
}

func (c *Campaign) airView() AirView {
	aa := 0.0
	if ut := unitTypeByID["aa"]; ut != nil {
		aa = c.Military.Units["aa"] * ut.Power * c.unitQuality(ut)
	}
	return AirView{Fighters: c.airPower(fighterWeight), Bombers: c.airPower(bomberWeight), AA: aa, Missions: AirMissions}
}
