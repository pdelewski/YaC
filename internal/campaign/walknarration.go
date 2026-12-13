package campaign

import (
	"fmt"
	"sort"
	"strings"
)

// The walkthrough commentary. Numbers are taken from the recorded game, so
// the text stays true if the recording changes.

func pctf(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }

// eventStep records a step for the events worth explaining, with the event
// window open.
func (r *recorder) eventStep(pe PendingEvent) {
	if r.ger() {
		r.germanEventStep(pe)
		return
	}
	c := r.c
	ch := r.s.choices[pe.ID]
	if ch >= len(pe.Choices) {
		ch = 0
	}
	choice := pe.Choices[ch].Label
	options := make([]string, len(pe.Choices))
	for i, x := range pe.Choices {
		options[i] = "<b>" + x.Label + "</b>"
		if x.Effect != "" {
			options[i] += " (" + x.Effect + ")"
		}
	}
	list := "<ul><li>" + strings.Join(options, "</li><li>") + "</li></ul>"
	head := "<p>Historical events open a window like this one; the game waits until you choose. The options:</p>" + list
	why := ""
	tab, focus := "map", "#modal .modal-box"
	switch pe.ID {
	case "riga":
		why = `<p>We demobilise quickly: the army of 1920 costs more than the budget can pay, and every soldier sent home works in the fields and factories. The risk is a weak army in the 1920s — acceptable, since the USSR is exhausted too.</p>`
	case "silesia":
		why = `<p>Only one answer — the plebiscite partition gives Poland the industrial heart of Upper Silesia: coal, steel and zinc. Watch the GDP and the Industry tab grow after this.</p>`
	case "gdynia":
		why = `<p>We build Gdynia. Danzig is a Free City whose dockers refused to unload Polish munitions in 1920; a Polish port makes trade independent of German goodwill — it matters during the customs war of 1925.</p>`
	case "coalition":
		tab, focus = "politics", "#modal .modal-box"
		why = `<p>Poland is a parliamentary democracy: after each election you pick a coalition with a majority of seats. Every party has <b>demands</b> (shown in the Politics tab): the National Democrats want at least 25% of the budget for the army and no autonomy for minorities; the Peasant Party wants land reform. Break them and the coalition loses patience — the government falls and a new election follows.</p>
<p>We choose the first option and keep the military at 25% to satisfy the National Democrats.</p>`
	case "customs_war":
		why = `<p>Germany stops buying Polish coal to force a border revision. The only answer is to find new markets — through Gdynia to Scandinavia. Trade suffers for some years.</p>`
	case "locarno":
		why = `<p>Locarno guarantees Germany's western borders but not its eastern ones. We press France for a bilateral guarantee to keep the alliance alive.</p>`
	case "no_coup":
		why = fmt.Sprintf(`<p>In May 1926 Piłsudski marched on Warsaw. Here the coup did not happen: the army's loyalty to the government (%.0f) was high enough, because the budget kept the military funded and the governments did not fall too often. A coup would replace democracy with the Sanation regime.</p>`, c.Politics.ArmyLoyalty)
	case "crash":
		why = `<p>The Great Depression. Defending the złoty keeps inflation low and the currency trusted, but the economy shrinks for years; devaluing helps exports and employment but brings back inflation. We defend the currency — it costs stability (watch it fall in the next years).</p>`
	case "soviet_pact":
		why = `<p>A non-aggression pact with the USSR costs nothing and lowers Soviet hostility. Pacts and alliances are what keep a stronger neighbour from attacking: watch the threat levels in the Diplomacy tab.</p>`
	case "hitler":
		why = `<p>We wait and watch. A pact with Germany would buy time but cool France; a preventive war is not on offer — France hesitates. From now on Germany rearms fast: compare its army with ours on the Charts tab.</p>`
	case "cop":
		why = `<p>The Central Industrial Region (COP): steelworks, aircraft and arms works in the safe interior. We launch it — but note the cost: 400 mln zł at once, more than the treasury holds, so the rest is paid with printed money and inflation jumps for a year. A careful player saves up first.</p>`
	case "munich":
		why = `<p>Munich: Czechoslovakia is carved up. Demanding Zaolzie gains a strip of land and German approval but costs Western trust; we stay neutral.</p>`
	case "danzig_demands":
		why = `<p>The key decision of the game. Accepting makes Poland a German ally: no German attack, but war against the USSR (Operation East) and the judgement of the victors if Germany loses. Refusing keeps the French alliance and invites German pressure. We refuse, as Poland did.</p>`
	case "molotov_ribbentrop":
		why = `<p>Germany and the USSR divide Eastern Europe. From now on, if Poland goes to war with Germany, the Red Army will cross the eastern border — exactly what happens in 1940.</p>`
	case "readiness_1939":
		why = fmt.Sprintf(`<p>Summer 1939. In history Germany attacked on 1 September. Here it does not: our army is %.0f strong, Poland is allied with France, Romania and Latvia, and Germany judges the risk too high. It turns west instead — see the Diplomacy tab, where German war readiness is shown.</p>`, c.warPowerNow())
	case "france_attacked":
		why = `<p>Germany has attacked France. Our alliance obliges us to strike from the east now, while most of the Wehrmacht is in the west. Staying out ends the French alliance — and Poland would face Germany alone later. We honour the alliance.</p>
<p>Expect the USSR to use the Molotov–Ribbentrop pact and attack from the east.</p>`
	default:
		return
	}
	r.snapAt(WalkStep{ID: pe.ID, Title: pe.Title, Tab: tab, Focus: focus,
		Text: head + why + fmt.Sprintf(`<p>We choose <b>%s</b>.</p>`, choice)})
}

// steps1 records the date-driven steps (after the month's decisions).
func (r *recorder) steps1() {
	c := r.c
	p := c.Player()
	d := c.Date
	if r.s.nuclear && (d.Year == 1924 || d.Year >= 1939) {
		return // the nuclear walkthrough has its own highlights from here
	}
	switch {
	case d.Year == 1921 && d.Month == 1:
		intro := ""
		if r.s.nuclear {
			intro = `<p><b>The Polish bomb.</b> This Poland starts like the careful one — sound money, alliances, investment — but puts science first: it races for the atomic bomb, gets it in 1939, and uses it when war comes. Follow the research choices, the uranium from Czechoslovakia, and the price of the decision.</p>`
		}
		r.snapAt(WalkStep{ID: "start", Title: "Poland, January 1921", Tab: "map", MapMode: "political", View: "home", Text: intro + `
<p>This walkthrough is one whole campaign, recorded click by click. Every month starts with an overview — what happened in Poland and abroad, and the plan for the month — then a <b>golden arrow</b> shows each click the player makes, with the reason. Highlights like this one explain the game. Each step loads the real game at that moment: look around every tab, and press <b>Play from here</b> to take over.</p>
<p>Use <b>▶</b> (or the → key) for the next step; clicking the element the arrow points at works too.</p>
<p>The screen: the <b>top bar</b> shows the date and the key indicators; the <b>left panel</b> the economy and the budget; the <b>centre</b> the map and the tabs; the <b>right panel</b> the monthly report. One turn is one month: <b>End month ▶</b>.</p>
<p>Poland has just won the war with Soviet Russia. It is stitched together from three empires, with three railway systems and a currency in free fall. The counters marked 1A, 2A and 3A on the map are the three field armies of 1920.</p>`})
		r.snapAt(WalkStep{ID: "budget", Title: "The budget", Tab: "map", Focus: "#left", Text: fmt.Sprintf(`
<p>Inflation is %s a year and the treasury is almost empty. Everything starts with the budget:</p>
<ul><li><b>Tax rate</b> — a share of GDP. Higher taxes slow growth.</li>
<li><b>Spending vs revenue</b> — above 100%% the deficit is paid from the treasury, then by printing money, which means inflation.</li>
<li><b>Shares</b> — military, state investment in industry, infrastructure, education, science, administration.</li></ul>
<p>The budget of 1921 spends far more than it collects, and the difference is printed. Next, step by step, we raise taxes to 12%% of GDP and cut spending to 95%% of revenue: no more printing. Then watch the <b>Last month</b> table below — the line <i>Money printed</i> should stay at zero.</p>`, pctf(p.Inflation))})
		r.snapAt(WalkStep{ID: "loan", Title: "A loan to stop inflation", Tab: "agreements", Text: `
<p>A new currency needs reserves. We will ask the United States for 400 mln zł at 8% — watch for the <b>counter-offer</b>.</p>
<p>In the Agreements tab you negotiate loans, trade treaties, foreign concessions and arms deals. Partners answer depending on Poland's credit rating, relations and their own interests. Three missed payments in a row mean default.</p>`})
		r.snapAt(WalkStep{ID: "allies", Title: "Allies", Tab: "world", Text: `
<p>Next we sign alliances with Romania, France and Latvia (historically the French and Romanian alliances date from 1921).</p>
<p>The Diplomacy tab shows every power's relations with Poland, its army and its <b>threat</b>: a hostile power much stronger than Poland's <i>deterrence</i> — our army plus reliable allies — prepares for war and finally sends an ultimatum. Alliances are the cheapest deterrence there is.</p>`})
	case d.Year == 1923 && d.Month == 1:
		r.snapAt(WalkStep{ID: "projects", Title: "Investing in the provinces", Tab: "map", MapMode: "political", View: "home",
			Region: "Lublin Voivodeship", Text: `
<p>With the złoty stable, we invest. Click any voivodeship to see its data and start projects: railways, schools, power plants, industry, mines, ports and fortifications. Projects are paid monthly on top of the budget.</p>
<p>We start with a railway in Lublin: the former Russian partition has the worst infrastructure. The recorded player keeps all projects below 10% of revenue so nothing is paid with printed money.</p>`})
	case d.Year == 1924 && d.Month == 1:
		r.snapAt(WalkStep{ID: "research", Title: "Research", Tab: "research", Text: `
<p>Science spending produces research points. Technologies raise productivity, open new industries (automotive, aviation, synthetic fuel) and new weapons (tanks, anti-tank guns, radar). Some lead, much later, to the atom.</p>
<p>We started with railway unification — the three partitions' railways become one network — then modern administration. Click a technology to research it; one at a time.</p>`})
	case d.Year == 1928 && d.Month == 1:
		r.snapAt(WalkStep{ID: "industry", Title: "Industry and raw materials", Tab: "industry", Text: `
<p>The Industry tab is the economy's engine room. Plants turn raw materials (coal, ore, oil) into steel, fuel and power, and those into weapons. Every branch has a capacity that limits how many divisions, tanks and aircraft you can build a month.</p>
<p>What Poland lacks is bought abroad at world prices — fine in peacetime, but in war the sea is closed and only friendly neighbours can supply you. Oil is the weak point: without fuel, tanks and aircraft fight worse.</p>`})
		r.snapAt(WalkStep{ID: "industry-map", Title: "The industrial map", Tab: "map", MapMode: "industry", View: "home", Text: `
<p>The Industry map mode shows the plants province by province. Upper Silesia is the heart of Polish industry — and it is on the German border. That is why the COP of 1936 builds in the interior.</p>
<p>The recorded player has added a coal mine, iron mine and steelworks in Kielce, oil wells in Lwów, arms and vehicle works in Lublin.</p>`})
	case d.Year == 1932 && d.Month == 1:
		r.snapAt(WalkStep{ID: "depression", Title: "The Great Depression", Tab: "charts", Text: fmt.Sprintf(`
<p>The charts show what the crash did: GDP fell from its 1929 peak and stability dropped to %.0f. Defending the złoty kept inflation at %s.</p>
<p>Low stability is dangerous: below about 30 strikes and unrest begin, a coup becomes possible and governments fall. It recovers with growth.</p>`, p.Stability, pctf(p.Inflation))})
	case d.Year == 1934 && d.Month == 1:
		r.snapAt(WalkStep{ID: "military", Title: "Building an army", Tab: "military", Text: fmt.Sprintf(`
<p>With Hitler in power, the recorded player starts building in earnest: infantry divisions, artillery, then armoured brigades and fighters. The production queue is limited by the military budget and by industrial capacity.</p>
<p>Reserves count a lot once mobilised, and the doctrine changes how the army fights. Today Poland's army is %.0f, Germany's %.0f and the USSR's %.0f — Germany is about to rearm much faster.</p>`, c.warPowerNow(), c.Nations["GER"].MilitaryStock, c.Nations["SOV"].MilitaryStock)})
	case d.Year == 1939 && d.Month == 1:
		r.snapAt(WalkStep{ID: "threats", Title: "Storm clouds", Tab: "world", Text: fmt.Sprintf(`
<p>Germany's army has grown to %.0f — more than ours (%.0f). Look at the German row: its hostility and war readiness. Deterrence counts our army and the help our allies would really send.</p>
<p>Poland's economy has done well: GDP %.0f mln zł, inflation %s. The Report button compares it with history.</p>`, c.Nations["GER"].MilitaryStock, c.warPowerNow(), p.GDP, pctf(p.Inflation))})
	case d.Year == 1940 && d.Month == 1:
		r.snapAt(WalkStep{ID: "armies", Title: "Armies and the general staff", Tab: "war", Text: `
<p>The War tab lists the <b>field armies</b>. Formations not assigned to an army form the garrison that holds every province. You can create armies, move divisions between them, and give orders — or leave them on <b>Auto</b>, and the general staff places them where the threat is greatest.</p>
<p>In wartime each front has a directive: hold the line, offensive, or fighting retreat.</p>`})
		r.snapAt(WalkStep{ID: "armies-map", Title: "Armies on the map", Tab: "map", MapMode: "political", View: "home", Text: `
<p>On the map, click an army counter to select it, then click a province to move or attack there. Right-click cancels. During a war the map shows enemy concentrations (red diamonds) and arrows for attacks.</p>`})
	case d.Year == 1940 && d.Month == 7:
		title, stalin := "A war on two fronts", ""
		if !r.c.AtWar("SOV") {
			title = "A war on one front"
			stalin = "<p>Poland held its border in September, and Stalin did not move: the secret protocol waits for a collapse. The Red Army stands on the eastern border — if the front breaks, it comes in.</p>"
		}
		r.snapAt(WalkStep{ID: "war", Title: title, Tab: "war", Text: r.warText("<p>Each month is fought in four weekly rounds, province by province. The enemy concentrates on one or two main thrusts and breaks through where its local superiority is greatest; how often depends on its overall superiority.</p>" + stalin)})
		r.snapAt(WalkStep{ID: "war-map", Title: "The front on the map", Tab: "map", MapMode: "political", View: "home", Text: `
<p>Red diamonds are enemy forces (intelligence, ±20%); those with a light outline are the main thrusts. Arrows show this month's attacks. Our counters show each army's strength.</p>
<p>Germany keeps only part of its army here — the rest fights France — and holds a reserve to meet our attacks. The general staff stays on the defensive: we are not strong enough for an offensive.</p>`})
		r.snapAt(WalkStep{ID: "war-budget", Title: "The war economy", Tab: "military", Focus: "#left", Text: `
<p>At war the recorded player raises taxes to 17%, gives 62% of the budget to the military and spends the war chest. The production queue is full. Lost provinces take their factories and taxes with them — watch GDP in the top bar.</p>`})
	case d.Year == 1941 && d.Month == 1:
		r.snapAt(WalkStep{ID: "war-industry", Title: "Industry at war", Tab: "industry", Text: `
<p>At war Poland is blockaded: imports come only through friendly neighbours (Romania). Check the goods table — shortages idle factories and lower war production, and a fuel shortage weakens tanks and aircraft.</p>`})
	case d.Year == 1941 && d.Month == 6:
		bleed := "<p>After a year the fronts move slowly — near parity the line stalls — but Poland bleeds on two fronts while Germany and the USSR replace their losses. Everything now depends on France holding out.</p>"
		if !r.c.AtWar("SOV") {
			bleed = "<p>After a year the front moves slowly — near parity the line stalls. Poland holds, but it pays: watch stability and GDP in the top bar. Germany replaces its losses from a far larger economy; what keeps it from turning its whole army east is the war in the West.</p>"
		}
		r.snapAt(WalkStep{ID: "attrition", Title: "A year of war", Tab: "war", Text: r.warText(bleed)})
	case d.Year == 1941 && d.Month == 12:
		title, text := "France falls", "<p>France has capitulated. More of the German army can turn east.</p>"
		if r.c.controller("FRA") == "FRA" {
			title, text = "The West holds", "<p>France is still in the war: Germany must keep a large part of its army in the west.</p>"
		}
		r.snapAt(WalkStep{ID: "france-falls", Title: title, Tab: "war", Text: r.warText(text)})
	}
}

// warText describes the fronts.
func (r *recorder) warText(intro string) string {
	c := r.c
	var b strings.Builder
	b.WriteString(intro)
	b.WriteString("<ul>")
	for _, w := range c.Wars {
		fmt.Fprintf(&b, "<li><b>%s</b>: %s.</li>", w.Name, w.Report)
	}
	b.WriteString("</ul>")
	var lost []string
	for _, p := range c.Provinces {
		if c.regionController(p.Region) != PlayerNation {
			lost = append(lost, p.Name)
		}
	}
	sort.Strings(lost)
	if len(lost) > 0 {
		fmt.Fprintf(&b, "<p>Occupied: %s.</p>", strings.Join(lost, ", "))
	} else {
		b.WriteString("<p>No Polish province is occupied.</p>")
	}
	return b.String()
}

func textReform(c *Campaign) string {
	return fmt.Sprintf(`
<p>The conditions for a currency reform are met: the box on the left shows it. Reserves from the American loan, a balanced budget and inflation down to %s. The new złoty costs 200 mln zł of reserves.</p>
<p>In history Grabski's reform came in 1924 and failed once; here, with a balanced budget from the start, it comes three years earlier. From now on inflation stays low as long as we do not print money.</p>`, pctf(c.Player().Inflation))
}

func textEnd(c *Campaign) string {
	if !c.GameOver {
		return fmt.Sprintf(`
<p>Poland stands on %s. It fought Germany for %d months — in history it lasted five weeks. It held its border in September 1939, and Stalin, waiting for a collapse that never came, kept the Red Army on the border.</p>
<p>Other roads lead elsewhere: accepting Germany's settlement in 1938 (Poland survives, gains Kiev and Minsk, but may face the victors' judgement), an alliance with the USSR, Intermarium, staying out of the war in 1940, or a much larger army and fortifications. Press <b>Report</b> for the final score and the goals, or <b>New</b> to play your own campaign.</p>`, c.Date, c.walkWarMonths())
	}
	return fmt.Sprintf(`
<p>%s</p>
<p>Poland fought for %d months on two fronts — in history it lasted five weeks. %s</p>
<p>Other roads lead elsewhere: accepting Germany's settlement in 1938 (Poland survives, gains Kiev and Minsk, but may face the victors' judgement), an alliance with the USSR, Intermarium, staying out of the war in 1940, or a much larger army and fortifications. Press <b>Report</b> for the final score and the goals, or <b>New</b> to play your own campaign.</p>`, c.GameOverReason, c.walkWarMonths(), franceVerdict(c))
}

// walkWarMonths: months since the first war of 1939 or later began.
func (c *Campaign) walkWarMonths() int {
	for _, l := range c.Log {
		if l.Category == "war" && strings.HasPrefix(l.Text, "General mobilisation") && l.Date >= "" {
			var mon string
			var y int
			fmt.Sscanf(l.Date, "%s %d", &mon, &y)
			if y < 1939 {
				continue
			}
			m := strings.Index("JanFebMarAprMayJunJulAugSepOctNovDec", mon)/3 + 1
			return (c.Date.Year-y)*12 + c.Date.Month - m
		}
	}
	return 0
}

// franceVerdict: what France's war meant for Poland's.
func franceVerdict(c *Campaign) string {
	if c.aiWarBetween("GER", "FRA") != nil || c.AtWar("GER") && c.aiAtWar("FRA") {
		return "France was still fighting, but far away in the west: against Germany and the USSR together, Poland could not hold."
	}
	return "The decisive moment was France's fall: alone against Germany and the USSR, Poland could not hold."
}
