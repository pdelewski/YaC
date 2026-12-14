package campaign

import (
	"fmt"
	"strings"
)

// The war across the sea in the walkthroughs: fleets formed in our ports,
// sent to win the sea off the next beach, and armies landed there when the
// odds are fair — following the historical order of the operations, never
// before their month.

// landingOp: one operation of a walkthrough's sea war.
type landingOp struct {
	region string // the beach
	from   Date   // not before
	name   string // its historical name
	why    string // why there
	text   string // the narration once ashore
	fleet  string // the fleet that covers it (its name)
}

// seaPlan: a nation's fleets and operations.
type seaPlan struct {
	fleets []seaFleet
	ops    []landingOp
	ready  func(c *Campaign) bool // when the sea war begins (default: at war)
	strike *strikeOp              // a carrier strike at the outset
}

// strikeOp: a surprise strike on an enemy fleet base.
type strikeOp struct {
	fleet, zone, name, why string
}

// seaFleet: a fleet the walkthrough forms after the war begins.
type seaFleet struct {
	name, port string
	share      map[string]float64 // of each ship type in port
	why        string
}

var usSea = &seaPlan{
	fleets: []seaFleet{
		{name: "Pacific Fleet", port: "hawaii", share: map[string]float64{"carrier": 0.65, "destroyer": 0.5, "submarine": 0.8},
			why: "Two thirds of the carriers go to Pearl Harbor: the Pacific is a war of carriers and islands, against the whole Japanese navy."},
		{name: "Atlantic Fleet", port: "atlantic_w", share: map[string]float64{"carrier": 1, "destroyer": 1, "submarine": 1},
			why: "The rest guard the Atlantic convoys and will carry the armies to Africa and Europe."},
	},
	ops: []landingOp{
		{region: "Malaya", from: Date{1942, 8}, name: "the first counter-offensive", fleet: "Pacific Fleet",
			why:  "The first blow back at Japan's conquests, as at Guadalcanal in August 1942: a beach far from Japan, where its army is thin.",
			text: "The first landing of the Pacific war holds. Japan's ring of conquests has its first breach."},
		{region: "Morocco", from: Date{1942, 11}, name: "Operation Torch", fleet: "Atlantic Fleet",
			why:  "North Africa first, as in November 1942: German-held French Africa, far from the Wehrmacht's main force, is where an army without battle experience learns its trade.",
			text: "Operation Torch: the Americans are ashore in North Africa. The Mediterranean opens; Europe's soft underbelly is next."},
		{region: "Algeria", from: Date{1942, 11}, name: "Operation Torch (Algiers)", fleet: "Atlantic Fleet",
			why:  "Algiers and Oran, the other half of Torch.",
			text: "Algeria is taken: North Africa is in Allied hands."},
		{region: "Sicily", from: Date{1943, 7}, name: "Operation Husky", fleet: "Atlantic Fleet",
			why:  "From Africa to Sicily, as in July 1943: Italy is the weaker Axis partner, and its fall would knock it out of the war.",
			text: "Operation Husky: Sicily is taken. In Rome, the King and the Fascist Grand Council turn against Mussolini."},
		{region: "Southern Italy", from: Date{1943, 9}, name: "Salerno", fleet: "Atlantic Fleet",
			why:  "Onto the Italian mainland, as at Salerno in September 1943.",
			text: "Salerno: the Allies are on the Italian mainland."},
		{region: "Formosa", from: Date{1943, 11}, name: "island-hopping", fleet: "Pacific Fleet",
			why:  "Across the Pacific towards Japan, island by island, as from Tarawa in November 1943: Formosa cuts Japan off from the oil of the south.",
			text: "Formosa is taken: Japan's tankers from the Indies must run past American aircraft."},
		{region: "Normandy & Brittany", from: Date{1944, 6}, name: "Operation Overlord — D-Day", fleet: "Atlantic Fleet",
			why:  "The second front Stalin has demanded since 1942: Normandy, on 6 June 1944, the largest landing in history.",
			text: "D-Day: the beaches of Normandy are taken. The second front is open; the road to Paris and the Rhine runs from here."},
		{region: "Western Japan", from: Date{1944, 3}, name: "the landings in Japan", fleet: "Pacific Fleet",
			why:  "Okinawa and Kyushu: the home islands themselves. Japan's whole reserve will meet the landing.",
			text: "American troops stand on the soil of Japan itself."},
	},
}

var japanSea = &seaPlan{
	ready: func(c *Campaign) bool { return c.Flags[FlagPearlHarbor] },
	fleets: []seaFleet{
		{name: "Southern Force", port: "e_china", share: map[string]float64{"carrier": 0.3, "destroyer": 0.5, "submarine": 0.5},
			why: "A third of the carriers and half the escorts go south: the Southern Force covers the landings in Malaya, the Philippines and Burma — the road to the oil."},
		{name: "Kidō Butai", port: "pacific_w", share: map[string]float64{"carrier": 1, "destroyer": 1, "submarine": 1},
			why: "The rest is the carrier striking force that hit Pearl Harbor. It must finish the American fleet before America's shipyards replace it."},
	},
	strike: &strikeOp{fleet: "Kidō Butai", zone: "hawaii", name: "Pearl Harbor",
		why: "Six carriers, 400 aircraft: the American battle line lies at anchor in Pearl Harbor. Struck in the first month of the war, before it is on alert, it can be sunk in the harbour — and America will need a year and more to come back across the Pacific. Japan has that year to take the south."},
	ops: []landingOp{
		{region: "Malaya", from: Date{1941, 12}, name: "the landings in Malaya", fleet: "Southern Force",
			why:  "Kota Bharu, as on 8 December 1941: Malaya leads to Singapore, Britain's fortress in the East, and to the oil and rubber of the south.",
			text: "Malaya is taken. Singapore, the 'Gibraltar of the East', has fallen with it: the worst disaster in British military history."},
		{region: "Mindanao", from: Date{1942, 1}, name: "the southern Philippines", fleet: "Southern Force",
			why:  "Mindanao, the last American stronghold in the islands: with it, the sea route to the Indies is ours.",
			text: "The Philippines are Japan's. MacArthur has left for Australia, promising to return."},
		{region: "Burma", from: Date{1942, 1}, name: "the invasion of Burma", fleet: "Southern Force",
			why:  "Burma, as in January 1942: it closes the Burma Road, China's last supply line, and guards the conquests against India.",
			text: "Burma is taken and the Burma Road is cut: China is alone."},
		{region: "Hawaii", from: Date{1942, 6}, name: "Operation MI — Hawaii", fleet: "Kidō Butai",
			why:  "Yamamoto's gamble of June 1942 — Midway, then Hawaii: draw out and sink what is left of the American fleet before its new carriers arrive. History says it failed; the forecast tells whether it fails here.",
			text: "Hawaii is Japanese: America has lost its base in the middle of the Pacific, and its fleet must fight from California."},
	},
}

// landingOdds: the odds the walkthrough waits for — a landing is one
// throw: at 1.8:1 it gets ashore more often than not, and a failure costs
// a sixth of the army.
const landingOdds = 1.8

// seaOps: the month's work of the sea war — fleets, then landings.
func (r *recorder) seaOps(p *seaPlan) {
	c := r.c
	if p == nil || len(c.Wars) == 0 || r.quick || p.ready != nil && !p.ready(c) {
		return
	}
	r.reportLandings(p)
	r.handOver()
	r.formFleets(p)
	r.carrierStrikeOp(p)
	busy := map[string]bool{} // one operation at a time for each fleet
	for _, op := range p.ops {
		if busy[op.fleet] {
			continue
		}
		t := c.regionByName(op.region)
		if t <= 0 || c.Date.Before(op.from.Year, op.from.Month) || !c.AtWar(c.regionController(t)) || r.done["op:"+op.region] {
			continue
		}
		f := r.fleetNamed(op.fleet)
		if f == nil {
			continue
		}
		zone := r.beachZone(f, t)
		if zone == "" {
			continue
		}
		if f.Zone != zone && f.Target != zone {
			pre := r.capture()
			if c.OrderFleet(f.ID, FleetMove, zone, 0) == nil {
				r.click(pre, "Military tab · Navy · "+f.Name, "military", "", WalkClick{Target: fmt.Sprintf(`#tab-military [data-fleet-edit="%s"]`, f.ID),
					Action: fmt.Sprintf("Click <b>Command</b> on the %s, choose <b>Sail</b> to the <b>%s</b> and <b>Give the order</b>", htmlEsc(f.Name), zoneName(zone)),
					Why:    fmt.Sprintf("%s The troops can go ashore only where our warships hold the sea: first the %s must be won.", op.why, zoneName(zone))})
				r.decided("%s sails for the %s (%s).", f.Name, zoneName(zone), op.name)
			}
			busy[op.fleet] = true
			continue
		}
		busy[op.fleet] = true
		if !c.seaHeld(zone) {
			continue // still fighting for the sea
		}
		a := r.landingArmy(t, op)
		if a == nil {
			a = r.raiseArmy(t, op)
		}
		if a == nil {
			continue
		}
		if r.shipToFront(a, t, op) {
			continue
		}
		fc := c.landingForecast(a, t)
		if fc.Odds < landingOdds && fc.Odds >= 0.5 && !strings.Contains(strings.Join(fc.Factors, " "), "first wave") {
			r.reinforce(a, op)
			fc = c.landingForecast(a, t)
		}
		if fc.Odds < landingOdds {
			if r.done["wait:"+op.region+":"+fmt.Sprint(c.Date.Year*12+c.Date.Month-6)] {
				r.done["op:"+op.region] = true // half a year without a chance: the plan is shelved
				r.decided("%s is called off: half a year on, the odds for %s are still %.2f:1.", titleCase(op.name), op.region, fc.Odds)
				continue
			}
			r.done["wait:"+op.region+":"+fmt.Sprint(c.Date.Year*12+c.Date.Month)] = true
			r.decided("%s waits: the odds for %s are %.2f:1.", op.name, op.region, fc.Odds)
			continue
		}
		pre := r.capture()
		if c.OrderArmy(a.ID, OrderLand, t, false) == nil {
			r.click(pre, "Map → "+a.Name, "map", op.region, WalkClick{Target: "#map-canvas",
				Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> (🚢 land here)", htmlEsc(a.Name), op.region),
				Why:    fmt.Sprintf("%s The %s holds the %s; the forecast gives %.1f:1, a %.0f%% chance of getting ashore.", op.why, f.Name, zoneName(zone), fc.Odds, fc.Chance*100)})
			r.decided("%s: %s lands in %s.", op.name, a.Name, op.region)
			r.done["landing:"+a.ID] = true
			r.landing[a.ID] = op
		}
	}
}

// reportLandings: last month's landings, told — and the armies ashore
// handed to the general staff.
func (r *recorder) reportLandings(p *seaPlan) {
	c := r.c
	for id, op := range r.landing {
		a := c.army(id)
		t := c.regionByName(op.region)
		if a == nil {
			delete(r.landing, id)
			continue
		}
		if a.Location == t {
			delete(r.landing, id)
			r.done["op:"+op.region] = true
			r.snapAt(WalkStep{ID: "op-" + strings.ToLower(strings.ReplaceAll(op.region, " ", "-")), Title: titleCase(op.name), Tab: "map", MapMode: "political", Region: op.region,
				Text: "<p>" + op.text + "</p>" + r.nationWarText("")})
			pre := r.capture()
			if c.OrderArmy(a.ID, "", 0, true) == nil {
				r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-auto="%s"]`, a.ID),
					Action: fmt.Sprintf("Hand <b>%s</b> to the general staff", htmlEsc(a.Name)),
					Why:    "Ashore, the army fights like any other on a land front: the staff holds the beachhead and attacks where the odds allow."})
			}
		} else if a.Order != OrderLand {
			delete(r.landing, id) // thrown back: the next month tries again
		}
	}
}

// formFleets: once at war, the ships in port become the walkthrough's
// fleets.
func (r *recorder) formFleets(p *seaPlan) {
	c := r.c
	for _, sf := range p.fleets {
		if r.fleetNamed(sf.name) != nil || r.done["fleet:"+sf.name] || !c.isPortZone(sf.port) {
			continue
		}
		port := c.portShips()
		if len(port) == 0 {
			return
		}
		pre := r.capture()
		f, err := c.CreateFleet(sf.name, sf.port)
		if err != nil {
			continue
		}
		r.done["fleet:"+sf.name] = true
		// Keep the fleet's share; the rest returns to port for the next.
		var back []string
		for _, id := range sortedKeys(port) {
			if keep := sf.share[id]; keep < 1 && port[id]*(1-keep) >= 0.5 {
				c.AssignShips(f.ID, id, -port[id]*(1-keep))
				back = append(back, fmt.Sprintf("%.0f %s", port[id]*(1-keep), strings.ToLower(unitTypeByID[id].Name)+"s"))
			}
		}
		action := fmt.Sprintf("In <b>Navy</b>, name the fleet <b>%s</b>, choose the port on the <b>%s</b> and click <b>Form a fleet</b>", sf.name, zoneName(sf.port))
		if len(back) > 0 {
			action += fmt.Sprintf(". It takes every ship in port: click <b>Command</b> on it and send back <b>%s</b> with the −10 and −1 buttons, for the next fleet", strings.Join(back, ", "))
		}
		r.click(pre, "Military tab · Navy", "military", "", WalkClick{Target: "#fleet-create",
			Fill:   map[string]string{"#fleet-name": sf.name, "#fleet-zone": sf.port},
			Action: action,
			Why:    sf.why})
		r.decided("%s formed in the %s: %s.", sf.name, zoneName(sf.port), shipList(f.Ships))
	}
}

func shipList(ships map[string]float64) string {
	var parts []string
	for _, id := range sortedKeys(ships) {
		if ships[id] >= 0.5 {
			parts = append(parts, fmt.Sprintf("%.0f %s", ships[id], strings.ToLower(unitTypeByID[id].Name)+"s"))
		}
	}
	return strings.Join(parts, ", ")
}

func (r *recorder) fleetNamed(name string) *Fleet {
	for _, f := range r.c.Fleets {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// beachZone: the sea off the beach the fleet reaches soonest.
func (r *recorder) beachZone(f *Fleet, t int) string {
	best, bl := "", 0
	for _, z := range r.c.Regions[t].Zones {
		p := zonePath(f.Zone, z)
		if p == nil && f.Zone != z {
			continue
		}
		if best == "" || len(p) < bl {
			best, bl = z, len(p)
		}
	}
	return best
}

// landingArmy: the strongest army at home in a port and not already on
// its way somewhere, near the fleet's port — the one to send ashore.
func (r *recorder) landingArmy(t int, op landingOp) *Army {
	c := r.c
	var best *Army
	for _, a := range c.Armies {
		if a.Order == OrderLand || a.Order == OrderShip || r.landing[a.ID] != (landingOp{}) {
			continue
		}
		if o, ok := r.opArmy[a.ID]; ok && o != op.region || r.portDist(a.Location, op) > 1 {
			continue // raised for another operation, or on the wrong ocean
		}
		if !containsInt(c.landingOptions(a), t) || c.Regions[a.Location].Owner != c.me() {
			continue
		}
		if best == nil || a.Strength > best.Strength {
			best = a
		}
	}
	return best
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// raiseArmy: no army is free for the next landing — a new one is formed in
// a home port from a third of the divisions at home.
func (r *recorder) raiseArmy(t int, op landingOp) *Army {
	c := r.c
	// The port of the fleet that carries it: Torch sails from Virginia, not
	// San Diego.
	loc, best := 0, 0
	for _, p := range c.Provinces {
		reg := p.Region
		if !c.isPort(p) || c.Regions[reg].Owner != c.me() || !containsInt(c.landingOptions(&Army{Location: reg}), t) {
			continue
		}
		d := r.portDist(reg, op)
		if loc == 0 || d < best || d == best && c.Regions[reg].Value > c.Regions[loc].Value {
			loc, best = reg, d
		}
	}
	if loc == 0 {
		return nil
	}
	name := ordinal(len(r.opArmy)+7) + " Army" // after the regular armies
	pre := r.capture()
	a, err := c.CreateArmy(name, loc)
	if err != nil {
		return nil
	}
	var parts []string
	for _, u := range []string{"infantry", "armour", "motorised", "artillery", "aa", "paratroopers"} {
		if k := c.pool(u) / 3; k >= 0.5 && c.AssignUnits(a.ID, u, k) == nil {
			parts = append(parts, fmt.Sprintf("%.0f %s", k, strings.ToLower(unitTypeByID[u].Name)))
		}
	}
	if len(parts) == 0 {
		c.DisbandArmy(a.ID)
		return nil
	}
	a.Strength = c.armyStrength(a)
	r.opArmy[a.ID] = op.region
	r.click(pre, "War tab", "war", "", WalkClick{Target: "#army-create", Fill: map[string]string{"#army-name": name, "#army-loc": fmt.Sprint(loc)},
		Action: fmt.Sprintf("Form <b>%s</b> in <b>%s</b>, then assign it a third of the garrison: %s (<b>Formations</b>)", name, c.Regions[loc].Name, strings.Join(parts, ", ")),
		Why:    fmt.Sprintf("Every army is already fighting overseas; %s needs a new one, trained at home and shipped from a port.", op.name)})
	r.decided("%s formed in %s for %s: %s.", name, c.Regions[loc].Name, op.name, strings.Join(parts, ", "))
	return a
}

// reinforce: the odds are too low — half of what the factories delivered
// to the garrison joins the army waiting in port.
func (r *recorder) reinforce(a *Army, op landingOp) {
	c := r.c
	var parts []string
	for _, u := range []string{"infantry", "armour", "motorised", "artillery", "aa", "paratroopers"} {
		if k := c.pool(u) / 2; k >= 1 && c.AssignUnits(a.ID, u, k) == nil {
			parts = append(parts, fmt.Sprintf("%.0f %s", k, strings.ToLower(unitTypeByID[u].Name)))
		}
	}
	if len(parts) == 0 {
		return
	}
	a.Strength = c.armyStrength(a)
	pre := r.capture()
	r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-edit="%s"]`, a.ID),
		Action: fmt.Sprintf("Click <b>Formations</b> on %s and assign <b>%s</b> from the garrison", htmlEsc(a.Name), strings.Join(parts, ", ")),
		Why:    fmt.Sprintf("The forecast for %s is too low: a landing that fails loses most of the first wave. The divisions just trained go to the army waiting in port.", op.name)})
	r.decided("%s reinforced for %s: %s.", a.Name, op.name, strings.Join(parts, ", "))
}

// portDist: sea zones from a province to the port of the fleet that
// carries the operation (to the beach, if the fleet is unknown).
func (r *recorder) portDist(reg int, op landingOp) int {
	c := r.c
	home := c.Regions[c.regionByName(op.region)].Zones
	for _, sf := range r.nw().sea.fleets {
		if sf.name == op.fleet {
			home = []string{sf.port}
		}
	}
	d := 1 << 30
	for _, z := range c.Regions[reg].Zones {
		for _, tz := range home {
			if z == tz {
				d = 0
			} else if pz := zonePath(z, tz); pz != nil && len(pz) < d {
				d = len(pz)
			}
		}
	}
	return d
}

// shipToFront: we already hold land next to the beach — the army sails to
// the beachhead and joins the land front instead of storming another shore.
func (r *recorder) shipToFront(a *Army, t int, op landingOp) bool {
	c := r.c
	for _, nb := range c.Regions[t].Neighbours {
		if c.regionController(nb) != c.me() || !containsInt(c.shipOptions(a), nb) {
			continue
		}
		pre := r.capture()
		if c.OrderArmy(a.ID, OrderShip, nb, false) != nil {
			continue
		}
		r.click(pre, "Map → "+a.Name, "map", c.Regions[nb].Name, WalkClick{Target: "#map-canvas",
			Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> (⛴ ship the army here by sea)", htmlEsc(a.Name), c.Regions[nb].Name),
			Why: fmt.Sprintf("We already hold %s, next to %s: the enemy's whole army in the theatre now stands on that front, and a second landing would meet it on the beaches. The army sails to our port there and attacks overland.",
				c.Regions[nb].Name, op.region)})
		r.decided("%s: %s sails to %s to attack %s overland.", op.name, a.Name, c.Regions[nb].Name, op.region)
		r.done["op:"+op.region] = true
		r.ferried = append(r.ferried, a.ID)
		return true
	}
	return false
}

// handOver: armies ferried to a beachhead go to the general staff once
// they arrive.
func (r *recorder) handOver() {
	c := r.c
	var keep []string
	for _, id := range r.ferried {
		a := c.army(id)
		if a == nil {
			continue
		}
		if a.Order == OrderShip {
			keep = append(keep, id)
			continue
		}
		pre := r.capture()
		if c.OrderArmy(a.ID, "", 0, true) == nil {
			r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-auto="%s"]`, a.ID),
				Action: fmt.Sprintf("Hand <b>%s</b> to the general staff", htmlEsc(a.Name)),
				Why:    fmt.Sprintf("%s has come ashore in %s; the staff throws it into the fighting where the odds allow.", a.Name, c.Regions[a.Location].Name)})
		}
	}
	r.ferried = keep
}

// carrierStrikeOp: the plan's carrier strike, ordered once.
func (r *recorder) carrierStrikeOp(p *seaPlan) {
	c := r.c
	s := p.strike
	if s == nil || r.done["strike:"+s.zone] {
		return
	}
	f := r.fleetNamed(s.fleet)
	if f == nil {
		return
	}
	r.done["strike:"+s.zone] = true
	pre := r.capture()
	if err := c.OrderFleet(f.ID, FleetStrike, s.zone, 0); err != nil {
		r.decided("%s cannot strike: %s", s.fleet, err.Error())
		return
	}
	r.click(pre, "Military tab · Navy · "+f.Name, "military", "", WalkClick{Target: fmt.Sprintf(`#tab-military [data-fleet-edit="%s"]`, f.ID),
		Action: fmt.Sprintf("Click <b>Command</b> on the %s, choose <b>Strike</b>, the sea <b>%s</b>, and <b>Give the order</b>", htmlEsc(f.Name), zoneName(s.zone)),
		Why:    s.why})
	r.decided("%s: the %s sails to strike the %s.", s.name, f.Name, zoneName(s.zone))
}
