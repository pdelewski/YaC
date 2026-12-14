package campaign

import (
	"fmt"
	"math"
	"strings"
)

// The war across the sea in the walkthroughs: fleets formed in our ports,
// sent to win the sea off the next beach, and armies landed there when the
// odds are fair — following the historical order of the operations, never
// before their month.

// landingOp: one operation of a walkthrough's sea war.
type landingOp struct {
	region string   // the beach
	from   Date     // not before
	name   string   // its historical name
	why    string   // why there
	text   string   // the narration once ashore
	fleet  string   // the fleet that covers it (its name)
	alts   []string // other beaches: the least defended one is chosen
}

// seaPlan: a nation's fleets and operations.
type seaPlan struct {
	fleets []seaFleet
	ops    []landingOp
	ready  func(c *Campaign) bool // when the sea war begins (default: at war)
	strike *strikeOp              // a carrier strike at the outset
	build  []string               // what the factories build once the fleets are formed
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
	r.manFleets(p)
	busy := map[string]bool{} // one operation at a time for each fleet
	for _, op := range p.ops {
		if busy[op.fleet] {
			continue
		}
		op = r.pickBeach(op)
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
		short := strings.Contains(strings.Join(fc.Factors, " "), "first wave")
		if fc.Odds < landingOdds && short {
			// Too few warships to carry the army: the build-up is the plan.
			r.decided("%s waits for the fleet: the warships off %s can carry only part of the army (%.2f:1).", op.name, op.region, fc.Odds)
			continue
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
		if a.Order == OrderLand || a.Order == OrderShip || r.landing[a.ID].region != "" {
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
	r.snapAt(WalkStep{ID: "strike-course:" + s.zone, Title: s.name + ": the course", Tab: "map", Sea: s.zone, Fleet: f.ID, Text: fmt.Sprintf(`
<p>The map. The %s is selected: the line from its port to the <b>%s</b> is its course. At sea the carriers sail unseen, three seas a month; the strike falls when they arrive. Then the aircraft attack the ships at anchor, and the force turns for home.</p>
<p>The same order can be followed from the map: click a fleet to select it and see its orders in the panel; click a sea to sail there.</p>`, htmlEsc(f.Name), zoneName(s.zone))})
}

// strikeNews: a carrier strike fought last month — ours, or one against
// us — shown on the map where it fell.
func (r *recorder) strikeNews() {
	c := r.c
	for _, b := range c.SeaBattles {
		if b.Kind != "strike" || r.done["strike-news:"+b.Zone] {
			continue
		}
		title := "Carrier strike: " + b.Name
		if s := r.planStrike(); s != nil && s.zone == b.Zone {
			title = s.name
		} else if b.Zone == "hawaii" {
			title = "Pearl Harbor"
		}
		after := "The struck ships are out of action for months, repaired a little each month; the Navy panel of the enemy's sea zones shows the fleet they can still put to sea."
		if !b.Won {
			after = "Enemy carriers came unseen and caught our ships at anchor. What is left of the fleet is in the Military tab's Navy section; the shipyards will need a year to make up the loss."
		}
		r.snapAt(WalkStep{ID: "strike-news:" + b.Zone, Title: title, Tab: "map", Sea: b.Zone, Text: fmt.Sprintf(`
<p>The map, at the <b>%s</b>: the ✈ marks the strike. %s</p>
<p>%s</p>`, b.Name, htmlEsc(b.Text), after)})
	}
}

// planStrike: the carrier strike of the walkthrough's sea plan, if any.
func (r *recorder) planStrike() *strikeOp {
	if w := r.nw(); w != nil && w.sea != nil {
		return w.sea.strike
	}
	return nil
}

// --- Land operations ------------------------------------------------------

// landOp: an army taken from the general staff for an operation — it is
// reinforced from the garrison, attacks its objectives one by one when the
// odds are fair, and goes back to the staff when they are taken, or when
// it has waited too long.
type landOp struct {
	name      string   // its name, as history knows it
	enemy     string   // the nation fought
	from      Date     // not before
	army      string   // the army that carries it out (by name; "" the nearest)
	targets   []string // the objectives, in order
	reinforce float64  // share of the garrison's divisions it receives
	patience  int      // months it waits for fair odds (0: three)
	why, text string   // why, and the narration once the first objective falls
}

// landRun: an operation under way.
type landRun struct {
	army    string   // ID
	waited  int      // months without fair odds
	taken   int      // objectives taken
	ordered int      // the objective attacked this month (region), 0 none
	helpers []string // neighbouring armies attacking with it
}

// attackOdds: what the walkthrough waits for before an attack on land.
const attackOdds = 1.5

func (r *recorder) landOps(ops []landOp) {
	c := r.c
	if r.quick {
		return
	}
	if r.runs == nil {
		r.runs = map[string]*landRun{}
	}
	used := map[string]bool{}
	for _, op := range ops {
		key := "land:" + op.name
		if r.done[key] || c.Date.Before(op.from.Year, op.from.Month) {
			continue
		}
		run := r.runs[op.name]
		if !c.AtWar(op.enemy) {
			if run != nil {
				r.finishLand(op, run, "the war is over")
			}
			continue
		}
		// The objective: the first one the enemy still holds.
		t := 0
		for _, n := range op.targets {
			if x := c.regionByName(n); x > 0 && c.regionController(x) == op.enemy {
				t = x
				break
			}
		}
		if run != nil && run.ordered > 0 && c.regionController(run.ordered) == c.me() {
			run.taken++
			if run.taken == 1 && op.text != "" {
				r.snapAt(WalkStep{ID: "land-" + strings.ToLower(strings.ReplaceAll(op.name, " ", "-")), Title: titleCase(op.name), Tab: "map", MapMode: "political",
					Region: c.Regions[run.ordered].Name, Text: "<p>" + op.text + "</p>" + r.nationWarText("")})
			}
		}
		if run != nil {
			run.ordered = 0
		}
		if t == 0 {
			if run != nil {
				r.finishLand(op, run, "every objective is taken")
			}
			continue
		}
		var a *Army
		if run != nil {
			if a = c.army(run.army); a == nil {
				r.done[key] = true // destroyed
				r.decided("%s: the army is lost.", titleCase(op.name))
				continue
			}
		} else {
			if a = r.opArmyFor(op, t, used); a == nil {
				continue
			}
			run = &landRun{army: a.ID}
			r.runs[op.name] = run
			r.takeCommand(a, op, t)
		}
		used[a.ID] = true
		r.pushOn(a, op, run, t)
	}
}

// opArmyFor: the army named in the plan, or the one nearest the objective.
func (r *recorder) opArmyFor(op landOp, t int, used map[string]bool) *Army {
	c := r.c
	var best *Army
	bd := 1 << 30
	for _, a := range c.Armies {
		if used[a.ID] || a.Order == OrderLand || a.Order == OrderShip || r.landing[a.ID].region != "" || r.busyArmy(a.ID) {
			continue
		}
		if a.Name == op.army && r.marchTo(a, t) < 6 {
			return a
		}
		if d := r.marchTo(a, t); d < bd {
			best, bd = a, d
		}
	}
	return best
}

// busyArmy: an army already carrying out another operation.
func (r *recorder) busyArmy(id string) bool {
	for _, run := range r.runs {
		if run.army == id {
			return true
		}
	}
	return false
}

// takeCommand: the army leaves the general staff and gets its divisions.
func (r *recorder) takeCommand(a *Army, op landOp, t int) {
	c := r.c
	pre := r.capture()
	if op.reinforce > 0 {
		var parts []string
		for _, u := range []string{"armour", "motorised", "infantry", "artillery", "cavalry", "aa"} {
			if k := math.Floor(c.pool(u)*op.reinforce*10) / 10; k >= 0.5 && c.AssignUnits(a.ID, u, k) == nil {
				parts = append(parts, fmt.Sprintf("%.0f %s", k, strings.ToLower(unitTypeByID[u].Name)))
			}
		}
		if len(parts) > 0 {
			a.Strength = c.armyStrength(a)
			r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-edit="%s"]`, a.ID),
				Action: fmt.Sprintf("Click <b>Formations</b> on <b>%s</b> and assign <b>%s</b> from the garrison (the +5, +1 buttons)", htmlEsc(a.Name), strings.Join(parts, ", ")),
				Why:    fmt.Sprintf("%s %s gets the divisions in reserve for it.", op.why, a.Name)})
			r.decided("%s: %s gets %s.", titleCase(op.name), a.Name, strings.Join(parts, ", "))
		}
	}
	_ = t
}

// pushOn: attack the objective if it is next door and the odds are fair;
// otherwise march up to it, or wait for reinforcements.
func (r *recorder) pushOn(a *Army, op landOp, run *landRun, t int) {
	c := r.c
	name := c.Regions[t].Name
	if !containsInt(c.Regions[t].Neighbours, a.Location) {
		// March to the province of ours next to the objective nearest the army.
		dest, dl := 0, 1<<30
		for _, nb := range c.Regions[t].Neighbours {
			if c.regionController(nb) != c.me() {
				continue
			}
			if p := c.path(a.Location, nb); p != nil && len(p) < dl {
				dest, dl = nb, len(p)
			}
		}
		if dest == 0 || a.Order == OrderMove && a.Target == dest {
			return
		}
		pre := r.capture()
		if c.OrderArmy(a.ID, OrderMove, dest, false) == nil {
			r.click(pre, "Map → "+a.Name, "map", c.Regions[dest].Name, WalkClick{Target: "#map-canvas",
				Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> (move here)", htmlEsc(a.Name), c.Regions[dest].Name),
				Why:    fmt.Sprintf("%s First the army marches up to %s, next to %s; ordered by hand, it no longer follows the general staff.", op.why, c.Regions[dest].Name, name)})
			r.decided("%s: %s marches to %s.", titleCase(op.name), a.Name, c.Regions[dest].Name)
		}
		return
	}
	fc := c.forecast(a, t, c.depthFromPoland())
	if a.Fatigue > 40 {
		fc.Odds = math.Min(fc.Odds, attackOdds-0.01) // worn out: rest first, whatever the odds
	}
	if fc.Odds < attackOdds && a.Fatigue <= 40 {
		if helpers := r.concentrate(a, t); len(helpers) > 0 {
			// The army attacks first; the neighbours join it, and the odds
			// grow with each.
			alone := fc.Odds
			pre := r.capture()
			if c.OrderArmy(a.ID, OrderAttack, t, false) != nil {
				return
			}
			var names []string
			for _, h := range helpers {
				names = append(names, h.Name)
			}
			for _, h := range helpers {
				h.Order, h.Target = OrderAttack, t // for the forecast of the whole attack
			}
			full := c.forecast(a, t, c.depthFromPoland())
			for _, h := range helpers {
				h.Order, h.Target = OrderHold, 0
			}
			r.click(pre, "Map → "+a.Name, "map", name, WalkClick{Target: "#map-canvas",
				Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> to attack", htmlEsc(a.Name), name),
				Why: fmt.Sprintf("%s Alone, %s would attack at %.2f:1 — not enough. Armies ordered against the same province attack together: %s will join in, and the odds count them all (%.1f:1 together).",
					op.why, a.Name, alone, andList(names), full.Odds)})
			for _, h := range helpers {
				pre := r.capture()
				h.Order, h.Target = OrderHold, 0
				if c.OrderArmy(h.ID, OrderAttack, t, false) == nil {
					now := c.forecast(h, t, c.depthFromPoland())
					r.click(pre, "Map → "+h.Name, "map", name, WalkClick{Target: "#map-canvas",
						Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> to attack", htmlEsc(h.Name), name),
						Why:    fmt.Sprintf("%s joins %s's attack on %s: together the odds are %.1f:1.", h.Name, a.Name, name, now.Odds)})
					run.helpers = append(run.helpers, h.ID)
				}
			}
			r.decided("%s: %s attacks %s with %s (%.2f:1).", titleCase(op.name), a.Name, name, strings.Join(names, ", "), full.Odds)
			run.ordered = t
			return
		}
	}
	if fc.Odds < attackOdds {
		run.waited++
		patience := op.patience
		if patience == 0 {
			patience = 3
		}
		if run.waited > patience {
			r.finishLand(op, run, fmt.Sprintf("the odds for %s stay at %.2f:1", name, fc.Odds))
			return
		}
		r.restHelpers(run)
		if a.Order != OrderHold || a.Auto {
			pre := r.capture()
			if c.OrderArmy(a.ID, OrderHold, 0, false) == nil {
				r.click(pre, "Map → "+a.Name, "map", c.Regions[a.Location].Name, WalkClick{Target: "#map-canvas",
					Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b>, where it stands (hold here)", htmlEsc(a.Name), c.Regions[a.Location].Name),
					Why:    fmt.Sprintf("%s %s is worn out or the forecast for %s is too low (%.2f:1) — not yet. The army holds: it rests (attacking week after week wears an army down) and waits for reinforcements.", op.why, a.Name, name, fc.Odds)})
			}
		}
		r.decided("%s waits: %.2f:1 against %s.", titleCase(op.name), fc.Odds, name)
		return
	}
	pre := r.capture()
	if c.OrderArmy(a.ID, OrderAttack, t, false) == nil {
		why := op.why
		if run.taken > 0 {
			why = fmt.Sprintf("%s is taken; the next objective is %s.", c.Regions[a.Location].Name, name)
		}
		r.click(pre, "Map → "+a.Name, "map", name, WalkClick{Target: "#map-canvas",
			Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> to attack", htmlEsc(a.Name), name),
			Why:    fmt.Sprintf("%s The forecast gives %.1f:1, a %.0f%% chance a week; an army that wins advances into the province.", why, fc.Odds, fc.Chance*100)})
		r.decided("%s: %s attacks %s (%.2f:1).", titleCase(op.name), a.Name, name, fc.Odds)
		run.ordered = t
	}
}

// finishLand: the operation is over; the army goes back to the staff.
func (r *recorder) finishLand(op landOp, run *landRun, why string) {
	c := r.c
	r.done["land:"+op.name] = true
	delete(r.runs, op.name)
	r.releaseHelpers(run)
	a := c.army(run.army)
	if a == nil {
		return
	}
	pre := r.capture()
	if c.OrderArmy(a.ID, "", 0, true) == nil {
		r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-auto="%s"]`, a.ID),
			Action: fmt.Sprintf("Set <b>%s</b> back to <b>Auto</b>", htmlEsc(a.Name)),
			Why:    fmt.Sprintf("%s ends: %s. The general staff takes the army back and uses it where the front needs it.", titleCase(op.name), why)})
		r.decided("%s ends (%s); %s goes back to the general staff.", titleCase(op.name), why, a.Name)
	}
}

// marchTo: provinces an army must march to stand next to t (0: it does).
func (r *recorder) marchTo(a *Army, t int) int {
	c := r.c
	if containsInt(c.Regions[t].Neighbours, a.Location) {
		return 0
	}
	d := 1 << 30
	for _, nb := range c.Regions[t].Neighbours {
		if c.regionController(nb) == c.me() {
			if p := c.path(a.Location, nb); p != nil && len(p) < d {
				d = len(p)
			}
		}
	}
	return d
}

// The land operations of the walkthroughs.

var polishOps = []landOp{
	{name: "the Silesian offensive", enemy: "GER", from: Date{1939, 9}, army: "1st Army", targets: []string{"Silesia"}, reinforce: 0.4,
		why:  "Silesia is Germany's second Ruhr — coal, steel and the arms works of Gleiwitz and Breslau, a day's march from Polish Upper Silesia. Taking it cuts German war production and shortens the front.",
		text: "Silesia is Polish: the mines and steel mills of Gleiwitz and Hindenburg change hands, and the Oder is the new front."},
	{name: "the East Prussian operation", enemy: "GER", from: Date{1939, 9}, army: "2nd Army", targets: []string{"East Prussia"}, reinforce: 0.3,
		why:  "East Prussia is the German salient pointing at Warsaw, a hundred kilometres from the capital. Cutting it off removes the threat from the north.",
		text: "East Prussia falls: Königsberg is in Polish hands and Warsaw is safe from the north."},
	{name: "the offensive of 1942", enemy: "GER", from: Date{1942, 3}, targets: []string{"Silesia", "East Prussia", "Pomerania"}, reinforce: 0.5, patience: 6,
		why:  "Two years of war have worn the Wehrmacht down in the East and in France. With every division trained since, Poland tries again — and this time the neighbouring armies attack with it.",
		text: "The Polish army breaks through: the German front in the East gives way."},
}

var sovietOps = []landOp{
	{name: "the march into eastern Poland", enemy: "POL", from: Date{1939, 9}, targets: []string{"Wołyń Voivodeship", "Lwów Voivodeship"}, reinforce: 0.2,
		why:  "The secret protocol of the pact gives the Soviet Union Poland's east: the Ukrainian and Belorussian lands beyond the Bug. Wołyń and Lwów first.",
		text: "The Red Army stands on the Bug. In Łuck and Lwów the NKVD arrives with its lists."},
	{name: "the Vistula offensive", enemy: "GER", from: Date{1941, 12}, targets: []string{"Kielce Voivodeship", "Warsaw Voivodeship", "Lublin Voivodeship"}, reinforce: 0.3,
		why:  "The German offensive has spent itself; winter is the Red Army's season. The counter-offensive drives for the Vistula and Warsaw.",
		text: "The Red Army is on the Vistula: the Germans are thrown back across Poland."},
	{name: "the East Prussian offensive", enemy: "GER", from: Date{1942, 6}, targets: []string{"East Prussia"}, reinforce: 0.3, patience: 6,
		why:  "East Prussia, the cradle of Prussian militarism, guards the flank of any drive on Berlin.",
		text: "Königsberg has fallen: East Prussia, Germany's eastern bastion, is Soviet."},
	{name: "the Berlin operation", enemy: "GER", from: Date{1942, 10}, targets: []string{"Pomerania", "Brandenburg & Berlin"}, reinforce: 0.4, patience: 6,
		why:  "The last offensive: across the Oder to Berlin. Every division in reserve goes to it.",
		text: "The red flag flies over the Reichstag."},
}

var frenchOps = []landOp{
	{name: "the Saar offensive", enemy: "GER", from: Date{1939, 9}, army: "Army of the Rhine", targets: []string{"Rhineland"}, reinforce: 0.3,
		why:  "The Wehrmacht is in Poland, and only a thin screen holds the West Wall. In 1939 Gamelin's Saar offensive went eight kilometres and stopped; the recorded player presses on into the Rhineland.",
		text: "The French are on the Rhine: the Rhineland, Germany's western industry and the door to the Ruhr, is taken."},
	{name: "the Alpine offensive", enemy: "ITA", from: Date{1939, 9}, army: "Army of the Alps", targets: []string{"Northern Italy"}, reinforce: 0.15,
		why:  "Italy has joined Germany. The Army of the Alps strikes at Turin and Milan before Mussolini's divisions are ready.",
		text: "Northern Italy is taken: Turin and Milan, the heart of Italian industry, are in French hands."},
	{name: "the Rhine offensive", enemy: "GER", from: Date{1941, 6}, army: "Army of the Rhine", targets: []string{"Rhineland", "Württemberg & Baden"}, reinforce: 0.3, patience: 9,
		why:  "The German offensive has been held. Now the counter-stroke: across the Rhine into Germany.",
		text: "French armies are across the Rhine."},
}

var britishOps = []landOp{
	{name: "the East African campaign", enemy: "ITA", from: Date{1939, 9}, army: "Army of India", targets: []string{"Eritrea", "Italian Somaliland"}, reinforce: 0.2,
		why:  "Italy is at war with us. Its East African empire is cut off from home by our fleets at Suez and Gibraltar: from the Sudan and Kenya the army can take it.",
		text: "Eritrea is taken: Italy's East African empire is collapsing."},
}

var britishSea = &seaPlan{
	ready: func(c *Campaign) bool { return !c.Date.Before(1942, 6) },
	build: []string{"carrier", "carrier", "infantry", "destroyer", "armour", "infantry"},
	fleets: []seaFleet{
		{name: "Home Fleet", port: "north_sea", share: map[string]float64{"carrier": 1, "destroyer": 1, "submarine": 1},
			why: "Two years before the invasion of France, the Home Fleet forms from the ships in port and the shipyards turn to carriers: only a fleet that can cover a whole army off the beaches can carry it back to France."},
	},
	ops: []landingOp{
		{region: "Normandy & Brittany", from: Date{1944, 6}, name: "Operation Overlord — D-Day", fleet: "Home Fleet",
			alts: []string{"Aquitaine", "Nord", "Languedoc", "Provence"},
			why:  "The second front: four years after Dunkirk the army goes back to France — where the Germans are weakest along the coast they hold.",
			text: "D-Day: the army is ashore in France. The road to Paris is open."},
	},
}

// manFleets: new ships in port join the plan's fleets lying in one of our
// ports.
func (r *recorder) manFleets(p *seaPlan) {
	c := r.c
	for _, sf := range p.fleets {
		f := r.fleetNamed(sf.name)
		if f == nil || !c.isPortZone(f.Zone) {
			continue
		}
		port := c.portShips()
		var parts []string
		pre := r.capture()
		for _, id := range sortedKeys(port) {
			if port[id] >= 1 && sf.share[id] >= 1 && c.AssignShips(f.ID, id, port[id]) == nil {
				parts = append(parts, fmt.Sprintf("%.0f %s", port[id], strings.ToLower(unitTypeByID[id].Name)+"s"))
			}
		}
		if len(parts) == 0 {
			continue
		}
		r.click(pre, "Military tab · Navy · "+f.Name, "military", "", WalkClick{Target: fmt.Sprintf(`#tab-military [data-fleet-edit="%s"]`, f.ID),
			Action: fmt.Sprintf("Click <b>Command</b> on the %s and add the new ships from port: <b>%s</b> (the <b>all</b> buttons)", htmlEsc(f.Name), strings.Join(parts, ", ")),
			Why:    fmt.Sprintf("The %s lies in one of our ports, where new ships can join it. Every warship off the beach carries more of the army ashore in the first wave.", f.Name)})
		r.decided("New ships join the %s: %s.", f.Name, strings.Join(parts, ", "))
	}
}

// concentrate: the neighbouring armies that, attacking with a, would make
// the odds fair — none if even all of them would not.
func (r *recorder) concentrate(a *Army, t int) []*Army {
	c := r.c
	type saved struct {
		order  string
		target int
		auto   bool
	}
	var helpers []*Army
	old := map[*Army]saved{}
	for _, b := range c.Armies {
		if b == a || !containsInt(c.Regions[t].Neighbours, b.Location) || r.busyArmy(b.ID) ||
			b.Order == OrderLand || b.Order == OrderShip || b.Order == OrderAttack && b.Target == t || b.Strength < 500 {
			continue
		}
		old[b] = saved{b.Order, b.Target, b.Auto}
		b.Order, b.Target = OrderAttack, t
		helpers = append(helpers, b)
	}
	ok := len(helpers) > 0 && c.forecast(a, t, c.depthFromPoland()).Odds >= attackOdds
	for b, o := range old {
		b.Order, b.Target, b.Auto = o.order, o.target, o.auto
	}
	if !ok {
		return nil
	}
	return helpers
}

// releaseHelpers: the armies that attacked with the operation go back to
// the general staff when it ends.
func (r *recorder) releaseHelpers(run *landRun) {
	c := r.c
	for _, id := range run.helpers {
		a := c.army(id)
		if a == nil || a.Auto || r.busyArmy(id) {
			continue
		}
		pre := r.capture()
		if c.OrderArmy(a.ID, "", 0, true) == nil {
			r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-auto="%s"]`, a.ID),
				Action: fmt.Sprintf("Set <b>%s</b> back to <b>Auto</b>", htmlEsc(a.Name)),
				Why:    fmt.Sprintf("The operation is over and %s has done its part; the general staff takes it back.", a.Name)})
		}
	}
	run.helpers = nil
}

// restHelpers: the armies lent to the operation hold with it while it waits.
func (r *recorder) restHelpers(run *landRun) {
	c := r.c
	for _, id := range run.helpers {
		if a := c.army(id); a != nil && a.Order == OrderAttack {
			pre := r.capture()
			if c.OrderArmy(a.ID, OrderHold, 0, false) == nil {
				r.click(pre, "Map → "+a.Name, "map", c.Regions[a.Location].Name, WalkClick{Target: "#map-canvas",
					Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b>, where it stands (hold here)", htmlEsc(a.Name), c.Regions[a.Location].Name),
					Why:    fmt.Sprintf("The attack has stalled. %s stops and rests with the rest of the operation until the odds are good again.", a.Name)})
			}
		}
	}
}

// pickBeach: of the operation's beaches the enemy holds, the least
// defended — chosen once, when the operation begins.
func (r *recorder) pickBeach(op landingOp) landingOp {
	c := r.c
	if len(op.alts) == 0 || c.Date.Before(op.from.Year, op.from.Month) {
		return op
	}
	key := "beach:" + op.name
	if b, ok := r.beaches[key]; ok {
		op.region = b
		return op
	}
	best, bd := "", 0.0
	for _, n := range append([]string{op.region}, op.alts...) {
		t := c.regionByName(n)
		w := c.war(c.regionController(t))
		if t <= 0 || w == nil {
			continue
		}
		if d := c.landingDefence(w, t); best == "" || d < bd {
			best, bd = n, d
		}
	}
	if best == "" {
		return op
	}
	if r.beaches == nil {
		r.beaches = map[string]string{}
	}
	r.beaches[key] = best
	if best != op.region {
		r.decided("%s: the beaches of %s are the least defended — the landing goes there, not to %s.", titleCase(op.name), best, op.region)
	}
	op.region = best
	return op
}

// andList: "a", "a and b", "a, b and c".
func andList(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}
