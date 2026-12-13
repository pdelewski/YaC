package campaign

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The German walkthrough: Germany played from the Weimar Republic to
// Barbarossa. The recorded player follows history at every fork — Hitler,
// rearmament, Austria, Munich, Prague, the pact with Stalin, Poland, France
// — and attacks the Soviet Union in June 1941 with three army groups.

func (r *recorder) ger() bool { return r.c.me() == "GER" }

// germanChoices: the recorded German player's answers.
var germanChoices = map[string]int{
	"ger_ruhr":       0, // passive resistance
	"ger_rentenmark": 0, // the Rentenmark and the Dawes loan
	"ger_locarno":    0,
	"crash":          0,
	"ger_hitler":     0, // Hitler
	"ger_rearm":      0,
	"ger_rhineland":  0,
	"ger_axis":       0,
	"ger_steel":      0,
	"ger_anschluss":  0,
	"ger_sudeten":    0, // Munich
	"ger_prague":     0,
	"ger_pact":       0,
	"ger_weiss":      0,
	"ger_gelb":       0, // the Ardennes
	"ger_barbarossa": 0,
}

var germanEventWhy = map[string]string{
	"ger_ruhr":       "As in 1923: the Ruhr strikes, and the state pays the strikers with printed money.",
	"ger_rentenmark": "A new currency and American money: the only way out of hyperinflation.",
	"ger_locarno":    "Peace in the West buys the evacuation of the Rhineland and leaves the eastern border open.",
	"crash":          "Deflation, as Brüning chose: the currency stays sound while unemployment soars.",
	"ger_hitler":     "This walkthrough follows the road to Barbarossa: Hindenburg appoints Hitler.",
	"ger_rearm":      "Versailles no longer binds: conscription and the Luftwaffe.",
	"ger_rhineland":  "France will not march; the Rhine can be fortified.",
	"ger_axis":       "Italy is the only great power on Germany's side.",
	"ger_steel":      "An Italy at war would tie down Britain in the Mediterranean and open Africa.",
	"ger_anschluss":  "Austria is taken without a shot.",
	"ger_sudeten":    "Britain and France will give the Sudetenland away at Munich rather than fight.",
	"ger_prague":     "The Czech arsenal arms ten divisions — at the price of a British guarantee for Poland.",
	"ger_pact":       "A pact with Stalin spares the Wehrmacht a second front in 1939.",
	"ger_weiss":      "Case White: the war Hitler wanted.",
	"ger_gelb":       "Manstein's plan: the panzers through the Ardennes.",
	"ger_barbarossa": "The war this walkthrough was recorded for.",
}

func (r *recorder) eventWhy(id string) string {
	if r.ger() {
		return germanEventWhy[id]
	}
	if w := r.nw(); w != nil {
		return w.why[id]
	}
	return eventWhy[id]
}

// germanResearch: industry for rearmament, then the weapons of Blitzkrieg.
var germanResearch = []string{"electrification", "chemistry", "steel", "radio", "automotive", "university_reform",
	"infantry_weapons", "aviation", "synthetic_fuel", "tanks", "motorisation", "radio_command", "motorways",
	"anti_tank", "anti_aircraft", "modern_physics", "electronics", "radar", "mass_production", "jet_propulsion"}

func (r *recorder) watched() []string {
	if r.ger() {
		return []string{"FRA", "GBR", "POL", "SOV", "CZE", "AUT", "ITA", "USA"}
	}
	if w := r.nw(); w != nil {
		return w.watched
	}
	return watched
}

// germanProjects: the Reich's investments.
var germanProjects = [][2]string{{"Westphalia", "coal_mine"}, {"Saxony", "power"}, {"Silesia", "steelworks"},
	{"Saxony", "refinery"}, {"Brandenburg & Berlin", "aircraft_works"}, {"Saxony", "aircraft_works"}, {"Bavaria", "aircraft_works"},
	{"Hanover", "aircraft_works"}, {"Hanover", "vehicle_works"},
	{"Hanover", "steelworks"}, {"Bavaria", "arms_works"}, {"Rhineland", "fort"}, {"Württemberg & Baden", "fort"},
	{"Saxony", "arms_works"}, {"Brandenburg & Berlin", "industry"}, {"Pomerania", "refinery"}, {"Silesia", "arms_works"},
	{"Hesse & Thuringia", "vehicle_works"}, {"East Prussia", "railway"}}

func (r *recorder) projectList() [][2]string {
	if r.ger() {
		return germanProjects
	}
	if w := r.nw(); w != nil {
		return w.projects
	}
	return walkProjects
}

func (r *recorder) treatyList() [][2]string {
	if r.ger() {
		if r.c.Flags[FlagNazi] && !r.c.Date.Before(1939, 1) {
			return [][2]string{{"HUN", TreatyAlliance}, {"ROU", TreatyNAP}}
		}
		return nil
	}
	if !r.pol() {
		return nil // other nations keep the treaties history gives them
	}
	if r.s.history {
		// Poland's treaties in history: France and Romania (1921), the pact
		// with the USSR (1932), the British guarantee (1939).
		list := [][2]string{{"ROU", TreatyAlliance}, {"FRA", TreatyAlliance}}
		if !r.c.Date.Before(1932, 1) {
			list = append(list, [2]string{"SOV", TreatyNAP})
		}
		if !r.c.Date.Before(1939, 1) {
			list = append(list, [2]string{"GBR", TreatyGuarantee})
		}
		return list
	}
	return [][2]string{{"ROU", TreatyAlliance}, {"FRA", TreatyAlliance}, {"GBR", TreatyGuarantee},
		{"SOV", TreatyNAP}, {"LVA", TreatyAlliance}, {"CZE", TreatyAlliance}}
}

func (r *recorder) treatyWhy(id string) string {
	if r.ger() {
		return map[string]string{
			"HUN": "Hungary wants back what it lost at Trianon; an ally on the Danube and a road to Romanian oil.",
			"ROU": "Romania's oil fields at Ploieşti fuel the Wehrmacht; a pact keeps them open.",
		}[id]
	}
	return treatyWhy[id]
}

// germanPeace: which peace offers the German player takes.
func (r *recorder) germanPeace(pe PendingEvent) (int, string) {
	enemy := strings.TrimPrefix(pe.ID, "peace:")
	terms := pe.Choices[0].Effect
	switch {
	case terms == "indemnity":
		return 1, "Pay them? Never: we fight on."
	case enemy == "SOV":
		return 1, "Hitler wants the Soviet Union destroyed, not a compromise: the war in the East goes on."
	case enemy == "POL" && terms != "annex" && terms != "uti_possidetis":
		return 1, "Poland is beaten: only a peace that leaves us what we hold will do."
	case enemy == "POL":
		return 0, "Poland is beaten. With the peace the secret protocol takes effect: the country is divided between Germany and the Soviet Union."
	case enemy == "FRA" && terms == "white":
		return 1, "Give back what the army has taken? We fight on."
	case enemy == "FRA":
		return 0, "The armistice: France is out of the war, and we keep the north and Paris."
	case enemy == "GBR":
		return 0, "Peace with Britain is what Hitler wanted in 1940: it frees the whole army for the East."
	}
	return 0, "The terms are good; we accept."
}

// germanQueue: how many orders to keep in production, and what.
func (r *recorder) germanQueue() (int, []string) {
	c := r.c
	switch {
	case c.AtWar("GBR") && !c.AtWar("SOV"):
		return 12, []string{"submarine", "bomber", "fighter", "armour", "infantry", "motorised"}
	case len(c.Wars) > 0:
		return 12, []string{"fighter", "armour", "fighter", "infantry", "bomber", "motorised", "artillery"}
	case c.Date.Year >= 1936:
		return 10, []string{"fighter", "armour", "fighter", "bomber", "infantry", "motorised"}
	case c.Flags[FlagNazi]:
		return 6, []string{"infantry", "fighter", "armour", "artillery"}
	}
	return 0, nil // Versailles: the Reichswehr's 100,000 men
}

// germanBudget: balanced books under Weimar, then rearmament.
func (r *recorder) germanBudget() {
	c := r.c
	p := c.Player()
	y := c.Date.Year
	war := len(c.Wars) > 0
	nazi := c.Flags[FlagNazi]
	why := map[string]string{
		"share-industry":       "State investment in industry: steel, chemicals and power for the economy — and later the arms works.",
		"share-infrastructure": "Railways and roads (from 1933 the Autobahnen).",
		"share-education":      "Schools and universities: Germany's human capital is the best in Europe.",
		"share-science":        "Research points for new technologies.",
		"share-administration": "What is left goes to administration and social spending — the shares always add up to 100%.",
	}
	tax, mil := 0.13, 0.10
	why["tax_rate"] = "The Weimar budget spends far more than it collects. 13% of GDP closes most of the gap."
	why["share-military"] = "Versailles limits the army to 100,000 men: 10% keeps the Reichswehr paid, no more."
	switch {
	case nazi && y >= 1938:
		tax, mil = 0.16, 0.50
		why["tax_rate"] = "Rearmament costs more than the economy can pay from ordinary taxes: 16% of GDP."
		why["share-military"] = "Half the budget for the Wehrmacht: the Four-Year Plan puts the economy on a war footing."
	case nazi && y >= 1935:
		tax, mil = 0.15, 0.40
		why["tax_rate"] = "Rearmament needs revenue: taxes up to 15% of GDP."
		why["share-military"] = "Open rearmament: 40% of the budget for tanks, aircraft and the new divisions."
	case nazi:
		tax, mil = 0.14, 0.25
		why["tax_rate"] = "The new regime needs money for public works and the army."
		why["share-military"] = "Secret rearmament begins: a quarter of the budget for the army."
	}
	b := Budget{TaxRate: tax, SpendingRatio: 1.0, Shares: BudgetShares{Military: mil, Industry: 0.14,
		Infrastructure: 0.14, Education: 0.14, Science: r.s.science}}
	if nazi && y >= 1935 {
		b.Shares.Education, b.Shares.Infrastructure = 0.08, 0.10
		why["share-education"] = "Cut to pay for the army."
		why["share-infrastructure"] = "Cut to pay for the army, except the Autobahnen."
	}
	if war {
		b = Budget{TaxRate: 0.20, SpendingRatio: 1.0, Shares: BudgetShares{Military: 0.65, Industry: 0.10,
			Infrastructure: 0.06, Education: 0.04, Science: 0.04}}
		why["tax_rate"] = "At war: taxes up to 20% of GDP."
		why["share-military"] = "Two thirds of the budget to the Wehrmacht: the war is fought with what the budget buys."
		for _, k := range []string{"share-industry", "share-infrastructure", "share-education", "share-science"} {
			why[k] = "Cut to make room for the army."
		}
	}
	b.Shares.Administration = 1 - b.Shares.Military - b.Shares.Industry - b.Shares.Infrastructure - b.Shares.Education - b.Shares.Science
	if rev := c.LastBudget.Revenue; rev > 0 {
		room := (rev - c.projectSpending() - c.LastBudget.DebtService) / rev
		why["spending_ratio"] = fmt.Sprintf("Revenue is %s mln zł a month; projects (%.0f) and debt service (%.0f) come on top, so the budget can spend about %.0f%% of revenue without printing money.",
			fmtNum(rev), c.projectSpending(), c.LastBudget.DebtService, room*100)
		if extra := p.Treasury - 500; extra > 0 {
			room += extra / 12 / rev
			why["spending_ratio"] += fmt.Sprintf(" The treasury holds %s mln zł above a reserve of 500: we spend that over a year.", fmtNum(extra))
		}
		if war && p.Treasury > 0 {
			room += p.Treasury / 6 / rev
			why["spending_ratio"] = fmt.Sprintf("The war chest: the treasury's %s mln zł goes to the army over six months.", fmtNum(p.Treasury))
		}
		b.SpendingRatio = clamp(room, 0.8, 1.4)
	} else {
		why["spending_ratio"] = "Above 100% the deficit is paid by printing money — that is what drives inflation."
	}
	if c.hasActiveCondition(CondAdviser) && b.SpendingRatio > 1 {
		b.SpendingRatio = 1
		why["spending_ratio"] = "The foreign financial adviser forbids deficits: at most 100% of revenue."
	}
	cur := p.Budget
	if math.Abs(b.SpendingRatio-cur.SpendingRatio) < 0.05 {
		b.SpendingRatio = cur.SpendingRatio
	}
	b.SpendingRatio = math.Round(b.SpendingRatio*100) / 100
	r.applyBudget(cur, b, why)
}

// applyBudget records the slider moves from cur to b.
func (r *recorder) applyBudget(cur, b Budget, why map[string]string) {
	c := r.c
	var moved []budgetSlider
	for _, s := range budgetSliders {
		if math.Abs(*s.get(&b)-*s.get(&cur)) >= 0.0005 {
			moved = append(moved, s)
		}
	}
	if len(moved) == 0 {
		return
	}
	pre := r.capture()
	if err := c.SetBudget(b); err != nil {
		r.logf("  budget: %v", err)
		return
	}
	draft := cur
	var sum []string
	for _, s := range moved {
		from, to := *s.get(&cur), *s.get(&b)
		*s.get(&draft) = to
		d := draft
		r.click(pre, "Budget (left panel)", "", "", WalkClick{Target: fmt.Sprintf(`#budget-form input[data-key="%s"]`, s.key),
			Action: fmt.Sprintf("Move <b>%s</b> from %.0f%% to %.0f%%", s.label, from*100, to*100),
			Why:    htmlEsc(why[s.key]), Budget: &d})
		sum = append(sum, fmt.Sprintf("%s %.0f%% → %.0f%%", strings.ToLower(s.label), from*100, to*100))
	}
	nb := b
	r.click(pre, "Budget (left panel)", "", "", WalkClick{Target: "#btn-budget-apply", Action: "Click <b>Apply budget</b>",
		Why: "The sliders only prepare a draft — the line <i>Projected</i> under them shows next month's balance. <b>Apply budget</b> makes it law from this month.", Budget: &nb})
	r.decided("Budget: %s.", strings.Join(sum, ", "))
}

// germanWar: the directives on each front, and the army groups of
// Barbarossa.
func (r *recorder) germanWar() {
	c := r.c
	for _, w := range c.Wars {
		posture := "attack"
		why := fmt.Sprintf("Our forces on this front (%s) outnumber the enemy's (%s): the panzers break through where the enemy is weakest, the infantry follows.",
			fmtNum(w.PolFront), fmtNum(w.EnemyFront))
		switch w.Enemy {
		case "FRA":
			if c.AtWar("POL") || !c.Flags["fall_gelb"] {
				posture = "defend"
				why = "Poland first. In the West the army holds the Westwall while the panzers are in Poland: the French will not attack (in 1939 they did not)."
			}
		case "GBR", "USA":
			posture = "defend"
			why = "No land front: the war with Britain is fought at sea and in the air. On land we hold."
		case "SOV":
			why = "Barbarossa: the whole front attacks. Speed is everything — the Red Army must be destroyed before the autumn mud and the winter."
		}
		if w.Posture != posture {
			pre := r.capture()
			if c.SetFront(w.Enemy, posture, 0) != nil {
				continue
			}
			label := strings.SplitN(Postures[posture], ":", 2)[0]
			sel := fmt.Sprintf(`#tab-war [data-posture-set="%s"][data-posture-value="%s"]`, w.Enemy, posture)
			r.click(pre, "War tab · "+w.Name, "war", "", WalkClick{Target: sel, Action: "Click the directive <b>" + htmlEsc(label) + "</b>",
				Why: htmlEsc(why) + " The directive applies to the armies left to the general staff on this front."})
			r.decided("%s: directive %s.", w.Name, htmlEsc(label))
		}
	}
	r.armyGroups()
}

// armyGroups: in June 1941 three army groups form on the Soviet border and
// attack; a month later they go back to the general staff.
func (r *recorder) armyGroups() {
	c := r.c
	w := c.war("SOV")
	if w == nil {
		return
	}
	if r.done["army_groups"] {
		if !r.done["army_groups_auto"] {
			r.done["army_groups_auto"] = true
			for _, a := range c.Armies {
				if strings.HasPrefix(a.Name, "Army Group") && !a.Auto {
					pre := r.capture()
					if c.OrderArmy(a.ID, "", 0, true) == nil {
						r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-auto="%s"]`, a.ID),
							Action: "Set <b>" + htmlEsc(a.Name) + "</b> to <b>Auto</b>",
							Why:    "The breakthrough is made. From here the general staff drives each army group on to the next weak point, week by week — the deep advance of 1941."})
					}
				}
			}
			r.decided("The army groups go over to the general staff.")
		}
		return
	}
	ours, _ := c.frontRegions("SOV")
	if len(ours) == 0 {
		return
	}
	r.done["army_groups"] = true
	for _, a := range append([]*Army(nil), c.Armies...) {
		if strings.HasPrefix(a.Name, "Army Group") {
			continue
		}
		pre := r.capture()
		if c.DisbandArmy(a.ID) == nil {
			r.click(pre, "War tab · "+a.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-edit="%s"]`, a.ID),
				Action: "Click <b>Formations</b> of <b>" + htmlEsc(a.Name) + "</b>, then <b>Disband army</b>",
				Why:    "The peacetime armies are regrouped: their divisions return to the garrison, to be formed into three army groups for the East."})
		}
	}
	sort.Slice(ours, func(i, j int) bool { return c.Regions[ours[i]].Y < c.Regions[ours[j]].Y })
	picks := map[string]int{"North": ours[0], "Centre": ours[len(ours)/2], "South": ours[len(ours)-1]}
	// The historical staging areas, where they are on the front.
	for g, names := range map[string][]string{"North": {"East Prussia"}, "Centre": {"Warsaw Voivodeship", "Lublin Voivodeship"},
		"South": {"Lublin Voivodeship", "Kraków Voivodeship", "Slovakia"}} {
		for _, n := range names {
			if r := c.regionByName(n); containsInt(ours, r) && (g != "South" || r != picks["Centre"]) {
				picks[g] = r
				break
			}
		}
	}
	taken := map[int]bool{}
	goals := map[string]string{"North": "the Baltic states and Leningrad", "Centre": "Minsk, Smolensk and Moscow", "South": "Kiev and the Ukraine"}
	pool := c.poolUnits()
	for _, g := range []string{"North", "Centre", "South"} {
		loc := picks[g]
		name := "Army Group " + g
		pre := r.capture()
		a, err := c.CreateArmy(name, loc)
		if err != nil {
			r.logf("  army group: %v", err)
			continue
		}
		r.click(pre, "War tab", "war", "", WalkClick{Target: "#army-create", Fill: map[string]string{"#army-name": name, "#army-loc": fmt.Sprint(loc)},
			Action: fmt.Sprintf("Type <b>%s</b>, choose <b>%s</b> and click <b>Form army</b>", name, c.Regions[loc].Name),
			Why:    fmt.Sprintf("Three army groups, as in Directive 21. %s strikes towards %s.", name, goals[g])})
		share := map[string]float64{"North": 0.25, "Centre": 0.4, "South": 0.35}[g]
		var parts []string
		pre = r.capture()
		for _, u := range []string{"armour", "motorised", "infantry", "artillery", "cavalry"} {
			n := math.Floor(pool[u]*share*0.85*10) / 10
			if n < 0.5 {
				continue
			}
			if c.AssignUnits(a.ID, u, n) == nil {
				parts = append(parts, fmt.Sprintf("%.0f %s", n, strings.ToLower(unitTypeByID[u].Name)))
			}
		}
		if len(parts) > 0 {
			r.click(pre, "War tab · "+name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-army-edit="%s"]`, a.ID),
				Action: fmt.Sprintf("Click <b>Formations</b> and assign <b>%s</b> from the garrison (the +5, +1 buttons)", strings.Join(parts, ", ")),
				Why:    fmt.Sprintf("%.0f%% of the army's tanks and divisions go to %s; what is left holds the occupied lands and the West.", share*85, name)})
		}
		// Attack the weakest Soviet province next to it.
		best, bestDef := -1, math.Inf(1)
		for _, shared := range []bool{false, true} { // a target of its own if there is one
			for _, nb := range c.Regions[loc].Neighbours {
				if c.regionController(nb) == "SOV" && (shared || !taken[nb]) {
					if d := c.Regions[nb].Defence; d < bestDef {
						best, bestDef = nb, d
					}
				}
			}
			if best >= 0 {
				break
			}
		}
		if best >= 0 {
			taken[best] = true
			pre := r.capture()
			if c.OrderArmy(a.ID, OrderAttack, best, false) == nil {
				r.click(pre, "Map → "+name, "map", c.Regions[best].Name, WalkClick{Target: "#map-canvas",
					Action: fmt.Sprintf("Select <b>%s</b> on the map, then click <b>%s</b> to attack", name, c.Regions[best].Name),
					Why:    "The first blow falls where the terrain helps the defender least. An army ordered to attack advances into the province if it wins."})
			}
		}
		r.decided("%s (%s) attacks from %s.", name, strings.Join(parts, ", "), c.Regions[loc].Name)
	}
}

// ---------------------------------------------------------------------------
// Narration.

func (r *recorder) germanEventStep(pe PendingEvent) {
	c := r.c
	ch := r.s.choices[pe.ID]
	if ch >= len(pe.Choices) {
		ch = 0
	}
	options := make([]string, len(pe.Choices))
	for i, x := range pe.Choices {
		options[i] = "<b>" + x.Label + "</b>"
		if x.Effect != "" {
			options[i] += " (" + x.Effect + ")"
		}
	}
	head := "<p>The options:</p><ul><li>" + strings.Join(options, "</li><li>") + "</li></ul>"
	why := ""
	switch pe.ID {
	case "ger_ruhr":
		why = `<p>The first great fork. History chose passive resistance: the Ruhr stopped work and the Reichsbank printed the wages. By November 1923 a loaf of bread cost 200 billion marks, and the savings of the middle class were gone — a wound the Nazis later exploited. We follow history, so the next months show what printed money does: watch inflation in the top bar.</p>`
	case "ger_rentenmark":
		why = fmt.Sprintf(`<p>Inflation is now %s a year. Schacht's Rentenmark ends it at a stroke, and the Dawes Plan brings American loans — the "golden twenties" are built on them. The loan offer appears in the Agreements tab.</p>`, pctf(c.Player().Inflation))
	case "ger_locarno":
		why = `<p>Stresemann's diplomacy: accept the western border, keep the eastern one open. Note the asymmetry — Poland is left out, and France's eastern alliances lose their meaning.</p>`
	case "crash":
		why = `<p>The Depression hits Germany harder than anyone: American loans are recalled, and by 1932 six million are unemployed. Chancellor Brüning chose deflation — and with it the radicalisation of the voters. Watch the National Socialists in the Politics tab.</p>`
	case "ger_hitler":
		why = fmt.Sprintf(`<p>The decisive choice of the game, and history's. Stability is %.0f. Schleicher's military cabinet would rearm without Hitler — and without his wars; defending the Republic means more years of street battles. The walkthrough follows the road to war: Hitler becomes Chancellor, and within weeks the Reichstag fire and the Enabling Act end the Republic. From now on every war starts only when <i>you</i> choose it.</p>`, c.Player().Stability)
	case "ger_rearm":
		why = `<p>March 1935: conscription and the Luftwaffe, in open breach of Versailles. Britain answers with a naval agreement, France with words. The production queue in the Military tab now fills up.</p>`
	case "ger_rhineland":
		why = `<p>Hitler's greatest gamble: 22,000 soldiers against a French army that could have thrown them out in days. France does not move — and from now on the Westwall can be built on the Rhine.</p>`
	case "ger_anschluss":
		why = `<p>Austria: 6.7 million people, gold and foreign currency reserves, iron ore, and Vienna. Look at the map after this step — the Reich now borders Hungary and Yugoslavia, and Czechoslovakia is surrounded on three sides.</p>`
	case "ger_sudeten":
		why = `<p>Munich. Czechoslovakia had 35 divisions behind strong fortifications in the Sudeten mountains, and a French alliance. At Munich Britain and France give the Sudetenland away without asking Prague. The fortifications go with it; Czechoslovakia is defenceless.</p>`
	case "ger_prague":
		why = `<p>March 1939: the end of appeasement. Taking Prague gives the Wehrmacht the Škoda works and the arms of the Czechoslovak army — but Chamberlain will now guarantee Poland. Watch the Diplomacy tab: the British guarantee appears.</p>`
	case "ger_pact":
		why = `<p>August 1939. The key to the war in the East — twice. Now the pact spares Germany a two-front war and gives Stalin half of Poland; in 1941 it will be broken. The protocol is secret: the Diplomacy tab shows it only to us.</p>`
	case "ger_weiss":
		why = `<p>1 September 1939. Note who will declare war: Britain because of its guarantee, France because of its alliance with Poland. The USSR will move in from the east under the protocol.</p>`
	case "ger_gelb":
		why = fmt.Sprintf(`<p>May 1940. France's army is %s, ours %s. The Ardennes plan is a gamble that pays off: it cuts off the best Allied armies (France loses a third of its army at once, encircled at Dunkirk).</p>`,
			fmtNum(c.Nations["FRA"].MilitaryStock), fmtNum(c.warPowerNow()))
	case "ger_barbarossa":
		why = fmt.Sprintf(`<p><b>22 June 1941.</b> The moment this walkthrough was recorded for. Our army: %s; the Red Army: %s. Germany bets everything on destroying the Red Army west of the Dnieper before the winter. Breaking the pact costs us Soviet grain and oil — check the fuel supply in the Industry tab.</p>
<p>After the declaration, watch the War tab: we form three army groups — North, Centre and South — on the new border and give each its first objective.</p>`, fmtNum(c.warPowerNow()), fmtNum(c.Nations["SOV"].MilitaryStock))
	default:
		return
	}
	r.snapAt(WalkStep{ID: pe.ID, Title: pe.Title, Tab: "map", Focus: "#modal .modal-box",
		Text: head + why + fmt.Sprintf(`<p>We choose <b>%s</b>.</p>`, pe.Choices[ch].Label)})
}

// germanSteps: the date-driven highlights.
func (r *recorder) germanSteps() {
	c := r.c
	p := c.Player()
	d := c.Date
	switch {
	case d.Year == 1921 && d.Month == 1:
		r.snapAt(WalkStep{ID: "start", Title: "Germany, January 1921", Tab: "map", MapMode: "political", View: "home", Text: `
<p><b>The road to Barbarossa.</b> This walkthrough plays Germany from the Weimar Republic to the attack on the Soviet Union in June 1941 and the first months of the war in the East. It is recorded click by click: each month opens with an overview, then a <b>golden arrow</b> shows each click with the reason. Every step loads the real game at that moment — look around every tab, or press <b>Play from here</b> to take over.</p>
<p>Use <b>▶</b> (or the → key) for the next step. To jump ahead to the war, use the turn list.</p>
<p>Germany in 1921: the strongest economy in Europe after Britain, but defeated. Versailles limits the army to 100,000 men, the Allies demand 132 billion gold marks, and the mark is sliding. All money in the game is counted in 1927 złoty, the same unit for every nation.</p>`})
		r.snapAt(WalkStep{ID: "budget", Title: "The Weimar budget", Tab: "map", Focus: "#left", Text: fmt.Sprintf(`
<p>The Weimar budget spends 130%% of what it collects and prints the difference. Inflation is %s a year. The recorded player raises taxes and balances the books — but the Ruhr crisis of 1923 will undo it.</p>
<p>The military share stays at 10%%: Versailles allows no more.</p>`, pctf(p.Inflation))})
	case d.Year == 1924 && d.Month == 1:
		r.snapAt(WalkStep{ID: "hyperinflation", Title: "After the hyperinflation", Tab: "charts", Text: fmt.Sprintf(`
<p>The charts show 1923: inflation exploded with the printed strike pay, then the Rentenmark broke it at a stroke. Today inflation is %s and stability %.0f.</p>
<p>The recorded player now invests: coal, power, steel — the projects appear in the provinces one by one, paid from the budget without printing.</p>`, pctf(p.Inflation), p.Stability)})
	case d.Year == 1930 && d.Month == 1:
		r.snapAt(WalkStep{ID: "industry", Title: "The industrial map", Tab: "map", MapMode: "industry", View: "home", Text: `
<p>The Industry map mode: the Ruhr (Westphalia), Silesia and Saxony are the heart of German industry. What Germany lacks is oil and iron ore — bought abroad in peacetime, cut off by a blockade in war. That is why synthetic fuel matters so much (research and the refineries in Saxony and Pomerania).</p>`})
	case d.Year == 1933 && d.Month == 2:
		r.snapAt(WalkStep{ID: "dictatorship", Title: "The Third Reich", Tab: "politics", Text: `
<p>The Politics tab: one party, no elections, a censored press. A dictatorship does not fall to a vote, but it lives on legitimacy and the loyalty of the army.</p>
<p>From now on the budget turns to rearmament: a quarter of it at first, half by 1938. Watch the Charts tab — our army against France and the USSR.</p>`})
	case d.Year == 1936 && d.Month == 6:
		r.snapAt(WalkStep{ID: "rearmament", Title: "Rearmament", Tab: "military", Text: fmt.Sprintf(`
<p>The Military tab. The queue holds ten orders: tanks, fighters, bombers, motorised infantry. The limit is not only money but industrial capacity — steel, fuel and the arms, vehicle and aircraft works.</p>
<p>Our army is %s; France's %s; the Red Army's %s.</p>`, fmtNum(c.warPowerNow()), fmtNum(c.Nations["FRA"].MilitaryStock), fmtNum(c.Nations["SOV"].MilitaryStock))})
	case d.Year == 1939 && d.Month == 10:
		r.snapAt(WalkStep{ID: "poland", Title: "The Polish campaign", Tab: "war", Text: r.germanWarText(`<p>The War tab lists our wars: each front has a directive (offensive, hold, fighting retreat) and a share of the army. Each month is fought in four weekly rounds, province by province.</p>`)})
		r.snapAt(WalkStep{ID: "poland-map", Title: "The front on the map", Tab: "map", MapMode: "political", View: "home", Text: `
<p>Red diamonds are enemy forces; arrows show this month's attacks. In the east, the Red Army is taking its share of Poland under the protocol. In the West, the French and the British stay behind the Maginot Line.</p>`})
	case d.Year == 1940 && d.Month == 7:
		intro := `<p>July 1940. The sickle cut has worked: the best French and British divisions were trapped in Belgium, and the panzers are deep in France.</p>`
		if !c.AtWar("FRA") {
			intro = `<p>July 1940. The sickle cut has worked, and France has signed an armistice. The peace leaves Germany what its army holds and joins to the Reich — here the north of France and Paris. (In history Germany occupied the north and the Atlantic coast and left the south to Vichy.)</p>`
		}
		if !c.AtWar("GBR") {
			intro += `<p>Britain, its army rescued from Dunkirk without its equipment, has accepted a peace as well. In history Churchill refused Hitler's offer and fought on alone; here the whole German army is free for the East.</p>`
		}
		r.snapAt(WalkStep{ID: "west", Title: "Victory in the West", Tab: "map", MapMode: "political", View: "home", Text: r.germanWarText(intro)})
	case d.Year == 1940 && d.Month == 9:
		if w := c.war("GBR"); w != nil {
			r.snapAt(WalkStep{ID: "britain", Title: "The war with Britain", Tab: "war", Text: fmt.Sprintf(`
<p>Britain fights on. There is no land front: the war is fought at sea and in the air — U-boats against convoys, the Luftwaffe against the RAF. Only submarines, destroyers, bombers and fighters count here (the War tab shows the balance: %s).</p>
<p>A Germany without a real navy cannot win this war, and the recorded player does not try: the army is for the East. Britain's blockade and bombing slowly cost GDP — watch it in the top bar.</p>`, htmlEsc(w.Report))})
		}
	case d.Year == 1941 && d.Month == 5:
		r.snapAt(WalkStep{ID: "east", Title: "The eve of Barbarossa", Tab: "map", MapMode: "political", View: "europe", Text: fmt.Sprintf(`
<p>May 1941. The Diplomacy tab: the pact with the USSR still stands, and the Red Army is %s strong against our %s. Next month the event <i>Operation Barbarossa</i> asks the question.</p>
<p>The Europe view of the map (the <b>Europe</b> button) shows the whole of the East: where the German and Soviet lines touch is where the three army groups will form.</p>`, fmtNum(c.Nations["SOV"].MilitaryStock), fmtNum(c.warPowerNow()))})
	case d.Year == 1941 && d.Month == 7:
		r.snapAt(WalkStep{ID: "barbarossa-map", Title: "Barbarossa on the map", Tab: "map", MapMode: "political", View: "europe", Text: r.germanWarText(`<p>The first month of Barbarossa. The three army group counters show their strength; arrows mark the attacks; red diamonds the Soviet armies.</p>`)})
	case d.Year == 1941 && d.Month == 10:
		r.snapAt(WalkStep{ID: "typhoon", Title: "Mud", Tab: "map", MapMode: "political", View: "europe", Text: r.germanWarText(`<p>October 1941: Operation Typhoon, the drive on Moscow — and the autumn rains. From October to November the <i>rasputitsa</i> turns every road in Russia to mud: attacks there lose almost a third of their strength. From December the winter halves them; only the spring thaw brings relief.</p>`)})
	case d.Year == 1942 && d.Month == 1:
		text := fmt.Sprintf(`<p>January 1942. The front is frozen. The Red Army, %s strong, is rebuilt by total-war production almost as fast as it is destroyed: Barbarossa has not ended the war in one campaign, and the war in the East becomes a war of attrition.</p>`, fmtNum(c.Nations["SOV"].MilitaryStock))
		if w := c.war("SOV"); w != nil && c.Nations["SOV"].MilitaryStock < 0.85*w.EnemyStart {
			text = fmt.Sprintf(`<p>January 1942. The front is frozen. The pockets of 1941 have cost the Red Army a great part of its strength (%s left), and the lost provinces have taken their factories with them; the plants moved beyond the Urals still work. Barbarossa has not ended the war in one campaign. If Stalin offers a peace that leaves Germany what it holds, taking it would end the war in the East — Hitler, who wants the Soviet Union destroyed, refuses.</p>`, fmtNum(c.Nations["SOV"].MilitaryStock))
		}
		r.snapAt(WalkStep{ID: "winter", Title: "Winter", Tab: "war", Text: r.germanWarText(text)})
	}
}

// germanWarText: the fronts and the land taken.
func (r *recorder) germanWarText(intro string) string {
	c := r.c
	var b strings.Builder
	b.WriteString(intro)
	if len(c.Wars) > 0 {
		b.WriteString("<ul>")
		for _, w := range c.Wars {
			fmt.Fprintf(&b, "<li><b>%s</b>: %s.</li>", w.Name, htmlEsc(w.Report))
		}
		b.WriteString("</ul>")
	}
	var taken []string
	for i, reg := range c.Regions {
		if reg.Owner != c.me() && c.regionController(i) == c.me() && reg.Owner != "AUT" && reg.Owner != "CZE" && reg.Owner != "DAN" {
			taken = append(taken, reg.Name)
		}
	}
	sort.Strings(taken)
	if len(taken) > 0 {
		fmt.Fprintf(&b, "<p>Held by Germany beyond its 1921 borders: %s.</p>", strings.Join(taken, ", "))
	}
	return b.String()
}

func (r *recorder) germanEnd() string {
	c := r.c
	s := r.germanWarText("<p>The end of the walkthrough.</p>")
	if c.GameOver {
		s += "<p>" + htmlEsc(c.GameOverReason) + "</p>"
	}
	return s + `<p>Other roads lead elsewhere: Schleicher instead of Hitler, a Republic that survives, no Prague (and no British guarantee), no pact with Stalin, or no Barbarossa at all. Press <b>Report</b> for the goals, or <b>New</b> to play Germany — or any other nation — yourself.</p>`
}
