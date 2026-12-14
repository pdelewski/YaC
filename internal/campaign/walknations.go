package campaign

import (
	"fmt"
	"sort"
	"strings"
)

// Walkthroughs of the other great powers. Each follows history at every
// fork (choice 0 of a nation's own events is what its government did); a
// nationWalk gives the recorder the nation's investments, research and
// the narration at its turning points. The narration reads the game as it
// is, so a world that turns out differently is told as it is.

type nationWalk struct {
	nation   string
	why      map[string]string // why each of the nation's own events is answered as it is
	projects [][2]string       // province, project
	watched  []string          // the powers the monthly overview reports on
	units    []string          // what the army builds, in order
	rivals   []string          // whose forces the military step compares with ours
	steps    func(r *recorder) // the narration of the turning points
	end      func(r *recorder) string
	other    string   // the other roads, for the last step
	sea      *seaPlan // fleets and landings, if the nation fights across the sea
}

// nw: the walkthrough of the nation played, if it has one.
func (r *recorder) nw() *nationWalk {
	if r.s == nil || r.s.nation == "" {
		return nil
	}
	return nationWalks[r.s.nation]
}

var nationWalks = map[string]*nationWalk{}

// nationWarText: the fronts, and the land held beyond the 1921 borders or
// lost within them.
func (r *recorder) nationWarText(intro string) string {
	c := r.c
	var b strings.Builder
	b.WriteString(intro)
	if len(c.Wars) > 0 {
		b.WriteString("<ul>")
		for _, w := range c.Wars {
			switch {
			case w.Report == "":
				fmt.Fprintf(&b, "<li><b>%s</b>: the fighting has only begun.</li>", w.Name)
			case w.PolFront == 0 && w.EnemyFront == 0:
				fmt.Fprintf(&b, "<li><b>%s</b>: no fighting — neither side can reach the other.</li>", w.Name)
			default:
				fmt.Fprintf(&b, "<li><b>%s</b>: %s.</li>", w.Name, htmlEsc(w.Report))
			}
		}
		b.WriteString("</ul>")
	}
	var taken, lost []string
	for i, reg := range c.Regions {
		if i == 0 {
			continue
		}
		switch o := c.regionController(i); {
		case reg.Owner != c.me() && o == c.me() && !c.Annexed[i]:
			taken = append(taken, reg.Name)
		case reg.Owner == c.me() && o != c.me():
			lost = append(lost, fmt.Sprintf("%s (%s)", reg.Name, nationLabel(c, o)))
		}
	}
	sort.Strings(taken)
	sort.Strings(lost)
	if len(taken) > 0 {
		fmt.Fprintf(&b, "<p>Held beyond our 1921 borders: %s.</p>", strings.Join(taken, ", "))
	}
	if len(lost) > 0 {
		fmt.Fprintf(&b, "<p>Lost to the enemy: %s.</p>", strings.Join(lost, ", "))
	}
	return b.String()
}

// nationEnd: the last step of a nation's walkthrough.
func (r *recorder) nationEnd(w *nationWalk) string {
	c := r.c
	s := ""
	if w.end != nil {
		s = w.end(r)
	}
	s = r.nationWarText("<p>The end of the walkthrough.</p>" + s)
	if c.GameOver {
		s += "<p>" + htmlEsc(c.GameOverReason) + "</p>"
	}
	return s + "<p>Other roads lead elsewhere: " + w.other + " Press <b>Report</b> for the goals, or <b>New</b> to play this nation — or any other — yourself.</p>"
}

// intro: the first step of every nation's walkthrough.
func (r *recorder) nationIntro(title, text string) {
	r.snapAt(WalkStep{ID: "start", Title: title, Tab: "map", MapMode: "political", View: "home", Text: text +
		`<p>The walkthrough is recorded click by click: each month opens with an overview, then a <b>golden arrow</b> shows each click with the reason. Every step loads the real game at that moment — look around every tab, or press <b>Play from here</b> to take over. Use <b>▶</b> (or the → key) for the next step, and the turn list to jump ahead.</p>
<p>All money in the game is counted in 1927 złoty, the same unit for every nation.</p>`})
}

// forces: a line comparing our forces with the rivals'.
func (r *recorder) forces() string {
	c := r.c
	w := r.nw()
	parts := []string{"ours " + fmtNum(c.warPowerNow())}
	for _, id := range w.rivals {
		if n := c.Nations[id]; n != nil && c.controller(id) == id && n.MilitaryStock >= 1 {
			parts = append(parts, possessive(nationLabel(c, id))+" "+fmtNum(n.MilitaryStock))
		}
	}
	return "Forces: " + strings.Join(parts, ", ") + "."
}

// The walkthroughs of the other great powers.
var nationPlans = []*walkPlan{
	{ID: "soviet", Title: "The Soviet Union: from the NEP to the war with Germany, 1921–1943", Nation: "SOV", nation: "SOV",
		Summary: "The Soviet Union played: the NEP, Stalin and the Five-Year Plans, the purge of the Red Army, the pact with Hitler and the share of Poland — and on 22 June 1941 the German invasion.",
		choices: map[string]int{}, research: sovietResearch, science: 0.05, until: Date{1944, 1}, land: sovietOps},
	{ID: "france", Title: "France: the Maginot Line and the war with Germany, 1921–1945", Nation: "FRA", nation: "FRA",
		Summary: "France played: the victor of 1918 rebuilds, builds the Maginot Line, keeps its alliances in the East, gives way at Munich — and in September 1939 goes to war for Poland.",
		choices: map[string]int{}, research: frenchResearch, science: 0.05, until: Date{1945, 6}, land: frenchOps},
	{ID: "britain", Title: "Britain: empire, appeasement and the war at sea, 1921–1945", Nation: "GBR", nation: "GBR",
		Summary: "Britain played: the gold standard and the General Strike, the slump, appeasement and Munich, the guarantee to Poland — and the war at sea and in the air against Germany, then Japan.",
		choices: map[string]int{}, research: britishResearch, science: 0.05, until: Date{1945, 6}, land: britishOps},
	{ID: "usa", Title: "The United States: from boom to the arsenal of democracy, 1921–1945", Nation: "USA", nation: "USA",
		Summary: "The United States played: the twenties boom, the Crash and the New Deal, neutrality while Europe and Asia go to war, Pearl Harbor — and the landings: Torch, Sicily, the islands of the Pacific, Normandy.",
		choices: map[string]int{}, research: americanResearch, science: 0.05, until: Date{1945, 6}},
	{ID: "japan", Title: "Japan: the road to Pearl Harbor, 1921–1943", Nation: "JPN", nation: "JPN",
		Summary: "Japan played: the Washington treaty and Taishō democracy, the bank panic, Manchuria and the army's rise, the war with China, the oil embargo — and the strike at Pearl Harbor.",
		choices: map[string]int{}, research: japaneseResearch, science: 0.05, until: Date{1943, 1}},
}

func init() { walkPlans = append(walkPlans, nationPlans...) }

var sovietResearch = []string{"electrification", "steel", "rail_unification", "chemistry", "infantry_weapons", "university_reform",
	"automotive", "tanks", "aviation", "radio", "anti_tank", "mass_production", "motorisation", "anti_aircraft", "radar", "rocketry"}

var frenchResearch = []string{"electrification", "radio", "chemistry", "infantry_weapons", "aviation", "steel", "anti_tank",
	"automotive", "university_reform", "tanks", "anti_aircraft", "radar", "motorisation", "naval_aviation", "mass_production"}

var britishResearch = []string{"radio", "electrification", "aviation", "naval_aviation", "steel", "chemistry", "university_reform",
	"radar", "cryptology", "anti_aircraft", "infantry_weapons", "electronics", "enigma", "automotive", "tanks", "jet_propulsion"}

var americanResearch = []string{"electrification", "automotive", "mass_production", "radio", "aviation", "steel", "chemistry",
	"naval_aviation", "university_reform", "modern_physics", "radar", "tanks", "motorisation", "electronics", "fission", "enrichment", "reactor", "nuclear_weapon"}

func init() {
	nationWalks["SOV"] = &nationWalk{nation: "SOV", watched: []string{"GER", "POL", "JPN", "GBR", "FRA", "USA"},
		projects: [][2]string{{"Urals", "steelworks"}, {"Moscow", "power"}, {"Kharkov", "vehicle_works"}, {"Don", "coal_mine"},
			{"Urals", "arms_works"}, {"Volga", "aircraft_works"}, {"Transcaucasia", "refinery"}, {"Western Siberia", "coal_mine"},
			{"Petrograd", "arms_works"}, {"Moscow", "aircraft_works"}, {"Urals", "vehicle_works"}, {"Kazan", "industry"}},
		units:  []string{"armour", "infantry", "fighter", "artillery", "anti"},
		rivals: []string{"GER", "JPN", "POL"},
		steps:  sovietSteps,
		other:  "Trotsky or Bukharin instead of Stalin, a balanced plan, sparing the generals, collective security instead of the pact, or striking Germany first."}
	nationWalks["FRA"] = &nationWalk{nation: "FRA", watched: []string{"GER", "GBR", "ITA", "POL", "SOV", "USA"},
		projects: [][2]string{{"Alsace-Lorraine", "steelworks"}, {"Île-de-France", "power"}, {"Île-de-France", "vehicle_works"},
			{"Lyonnais", "industry"}, {"Île-de-France", "aircraft_works"}, {"Loire", "arms_works"}, {"Burgundy", "fort"}, {"Nord", "fort"},
			{"Normandy & Brittany", "shipyard"}, {"Provence", "refinery"}},
		units:  []string{"infantry", "armour", "fighter", "artillery", "destroyer"},
		rivals: []string{"GER", "ITA"},
		steps:  frenchSteps,
		other:  "marching into the Rhineland in 1936, fighting for Czechoslovakia in 1938, a real offensive in September 1939, or forts along the Belgian border."}
	nationWalks["GBR"] = &nationWalk{nation: "GBR", watched: []string{"GER", "FRA", "ITA", "JPN", "USA", "SOV"},
		projects: [][2]string{{"England", "aircraft_works"}, {"Scotland", "shipyard"}, {"England", "vehicle_works"},
			{"England", "arms_works"}, {"Scotland", "steelworks"}, {"England", "refinery"}, {"Malaya", "fort"}, {"Egypt", "fort"}},
		units:  []string{"destroyer", "fighter", "submarine", "infantry", "bomber", "armour"},
		rivals: []string{"GER", "ITA", "JPN"},
		steps:  britishSteps,
		other:  "rearming before Munich, standing by Czechoslovakia, an alliance with the Soviet Union in 1939, or staying out of the war.",
		sea:    britishSea}
	nationWalks["USA"] = &nationWalk{nation: "USA", watched: []string{"JPN", "GER", "GBR", "FRA", "SOV", "CHN"},
		projects: [][2]string{{"Midwest", "vehicle_works"}, {"Pacific Coast", "shipyard"}, {"Texas", "refinery"}, {"Pacific Coast", "aircraft_works"}, {"Northeast", "shipyard"}, {"South", "power"}, {"Midwest", "aircraft_works"},
			{"Hawaii", "fort"}, {"Philippines", "fort"}},
		units:  []string{"carrier", "destroyer", "fighter", "bomber", "armour", "infantry", "submarine"},
		rivals: []string{"JPN", "GER"},
		steps:  americanSteps,
		other:  "rearming before 1940, Lend-Lease without war, a softer line with Japan, or entering the European war in 1939.",
		sea:    usSea}
	nationWalks["JPN"] = &nationWalk{nation: "JPN", watched: []string{"CHN", "USA", "GBR", "SOV", "GER", "FRA"},
		projects: [][2]string{{"Western Japan", "steelworks"}, {"Japan", "shipyard"}, {"Western Japan", "shipyard"},
			{"Japan", "aircraft_works"}, {"Korea", "industry"}, {"Hokkaido", "coal_mine"}, {"Western Japan", "arms_works"}, {"Formosa", "refinery"}},
		rivals: []string{"USA", "CHN", "SOV"},
		steps:  japaneseSteps,
		other:  "keeping the Washington treaty, an army brought to heel in 1931, no war with China, accepting the Hull note, or striking north against the Soviet Union.",
		sea:    japanSea}
}

// possessive: "Germany's", "the United States'".
func possessive(name string) string {
	if strings.HasSuffix(name, "s") {
		return name + "'"
	}
	return name + "'s"
}

// fallen: a sentence naming the great powers already beaten, if any.
func (r *recorder) fallen() string {
	var out []string
	for _, id := range []string{"GER", "ITA", "JPN", "SOV", "FRA", "GBR", "USA"} {
		beaten := map[string]bool{"GER": r.c.Flags[FlagGermanyDefeated], "SOV": r.c.Flags[FlagSovietDefeated], "JPN": r.c.Flags[FlagJapanDefeated]}[id]
		if id != r.c.me() && r.c.Nations[id] != nil && (r.c.controller(id) != id || beaten) {
			out = append(out, nationLabel(r.c, id))
		}
	}
	switch len(out) {
	case 0:
		return ""
	case 1:
		return " " + out[0] + " has been defeated."
	}
	return " " + strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1] + " have been defeated."
}
