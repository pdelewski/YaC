package campaign

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"

	"civilization/internal/worldmap"
)

// The walkthrough is one campaign played by a scripted, careful player and
// recorded click by click, like a tutorial: each month opens with an
// overview (news at home and abroad, the plan), then every click the player
// makes is a step with the game as it was just before it, the element to
// click and the reason; commented highlights come in between.
// RecordWalkthrough plays it in memory; the API loads the snapshots.

// WalkthroughSeed is the seed of the recorded campaign.
const WalkthroughSeed = 7

// WalkRecording is a recorded walkthrough.
type WalkRecording struct {
	Steps []WalkStep
	Turns int
	snaps [][]byte // gzipped JSON of the campaign, one per step (shared when unchanged)
}

// recorder plays the walkthrough campaign.
type recorder struct {
	c         *Campaign
	rec       *WalkRecording
	story     io.Writer
	seen      int // log lines already written to the story
	turnStart int // log length when this turn began (last month's report follows lastEnd)
	lastEnd   int // log length before the last EndTurn
	turn      int
	todo      []string // this month's decisions, for the overview
	s         *walkPlan
	bombDate  string
	before    map[string]nationMark
	done      map[string]bool      // highlights recorded, loan taken, projects started
	landing   map[string]landingOp // armies sent ashore last month, by ID
	opArmy    map[string]string    // armies raised for an operation: ID → beach
	ferried   []string             // armies sailing to a beachhead
	runs      map[string]*landRun  // land operations under way, by name
	beaches   map[string]string    // the beach chosen for each landing operation
	quick     bool                 // fast-forward: no snapshots, no commentary
}

func (r *recorder) pol() bool { return r.c.me() == PlayerNation }

// nationMark is a foreign country as it was at the end of the last turn.
type nationMark struct{ army, relations, tension float64 }

// watched are the countries shown in each turn's view abroad.
var watched = []string{"GER", "SOV", "CZE", "LTU", "LVA", "ROU", "HUN", "FRA", "GBR", "ITA"}

// walkPlan is the strategy of a recorded player.
type walkPlan struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	choices map[string]int
	// research is the order of research; a nuclear player waits for the
	// next technology on the list, banking research points, instead of
	// starting another one.
	research []string
	science  float64  // the science share of the peacetime budget
	nuclear  bool     // races for the atomic bomb and uses it
	until    Date     // the recording stops here (or at the end of the game)
	history  bool     // follows history (the autopilot of a later start)
	queue    int      // production orders kept in the queue in peacetime (0: 4)
	nation   string   // the nation played ("": Poland)
	land     []landOp // operations on land the walkthrough carries out
	Nation   string   `json:"nation"`
}

var walkPlans = []*walkPlan{
	{ID: "careful", Title: "The careful player, 1921–1941",
		Summary: "Sound money, investment, alliances with France and Romania; Poland honours the French alliance, holds its border in September 1939 — so Stalin waits — and fights Germany for years.",
		choices: eventChoices, research: walkResearch, science: 0.06, until: Date{1946, 1}, land: polishOps},
	{ID: "nuclear", Title: "The Polish bomb, 1921–1945",
		Summary: "The same careful start, but science comes first: Poland banks research for fission, buys uranium from Czechoslovakia, builds the atomic bomb in 1939 — and uses it when war comes.",
		choices: eventChoices, research: nuclearResearch, science: 0.18, nuclear: true, until: Date{1942, 1}, land: polishOps},
	{ID: "barbarossa", Title: "Germany: the road to Barbarossa, 1921–1941", Nation: "GER",
		Summary: "Germany played: the Ruhr and the Rentenmark, Hitler, rearmament, Austria and Munich, the pact with Stalin, Poland and France — and on 22 June 1941 the attack on the Soviet Union, army group by army group.",
		choices: germanChoices, research: germanResearch, science: 0.05, until: Date{1942, 4}, nation: "GER"},
}

// nuclearResearch: the prerequisites of the bomb first, then the bomb.
var nuclearResearch = []string{"rail_unification", "university_reform", "modern_physics", "modern_administration", "chemistry",
	"radio", "electronics", "radiochemistry", "aviation", "fission", "enrichment", "reactor", "nuclear_weapon",
	"electrification", "infantry_weapons", "steel", "automotive", "anti_tank", "tanks", "radar", "motorisation", "mass_production"}

// nuclearChain: the technologies a nuclear player waits for.
var nuclearChain = map[string]bool{"fission": true, "enrichment": true, "reactor": true, "nuclear_weapon": true}

func walkPlanByID(id string) *walkPlan {
	for _, p := range walkPlans {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// RecordWalkthrough plays the walkthrough campaign of a plan; the game's
// log goes to story.
func RecordWalkthrough(m *worldmap.Map, plan string, story io.Writer) (*WalkRecording, error) {
	s := walkPlanByID(plan)
	if s == nil {
		return nil, &ActionError{"No such walkthrough: " + plan}
	}
	nation := s.nation
	if nation == "" {
		nation = PlayerNation
	}
	c := NewCampaignAs(WalkthroughSeed, nation)
	c.initProvinces(m)
	r := &recorder{c: c, s: s, rec: &WalkRecording{}, story: story, done: map[string]bool{}}
	for !c.GameOver && c.Date.Before(s.until.Year, s.until.Month) {
		if err := r.month(); err != nil {
			return nil, err
		}
	}
	r.final()
	r.rec.Turns = r.turn
	return r.rec, nil
}

// load returns the campaign as it was at step n (1-based).
func (w *WalkRecording) load(n int) (*Campaign, error) {
	if n < 1 || n > len(w.snaps) {
		return nil, &ActionError{"No such step."}
	}
	z, err := gzip.NewReader(bytes.NewReader(w.snaps[n-1]))
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	c := &Campaign{}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, err
	}
	return c, nil
}

// capture is the game as it is now, gzipped.
func (r *recorder) capture() []byte {
	if r.quick {
		return nil
	}
	data, err := json.Marshal(r.c)
	if err != nil {
		panic(err)
	}
	var z bytes.Buffer
	w, _ := gzip.NewWriterLevel(&z, gzip.BestSpeed)
	w.Write(data)
	w.Close()
	return z.Bytes()
}

// snap records the current state as a highlight with a commentary.
func (r *recorder) snap(id, title, tab, mapMode, focus, text string) {
	r.snapAt(WalkStep{ID: id, Title: title, Tab: tab, MapMode: mapMode, Focus: focus, Text: text})
}

// snapAt records the current state as the given step.
func (r *recorder) snapAt(st WalkStep) {
	if st.Kind == "" {
		st.Kind = "highlight"
		if r.done[st.ID] {
			return
		}
		r.done[st.ID] = true
	}
	r.addStep(st, r.capture())
}

// addStep records a step with its snapshot.
func (r *recorder) addStep(st WalkStep, snap []byte) int {
	r.rec.snaps = append(r.rec.snaps, snap)
	st.N, st.Date, st.Turn = len(r.rec.snaps), r.c.Date.String(), r.turn
	st.Text = strings.TrimSpace(st.Text)
	r.rec.Steps = append(r.rec.Steps, st)
	if st.Kind == "highlight" {
		fmt.Fprintf(r.story, "\n=== STEP %d %s (%s) ===\n", st.N, st.ID, r.c.Date)
	}
	return len(r.rec.Steps) - 1
}

// logSince: the log lines from absolute position from to to (the game
// keeps only the last lines of its log; positions count every line).
func (r *recorder) logSince(from, to int) []LogEntry {
	off := r.c.logTotal - len(r.c.Log)
	from, to = from-off, to-off
	if from < 0 {
		from = 0
	}
	if to < from {
		return nil
	}
	return r.c.Log[from:to]
}

func (r *recorder) logf(format string, a ...interface{}) {
	fmt.Fprintf(r.story, format+"\n", a...)
}

// decided notes a decision for the month's plan and the story.
func (r *recorder) decided(format string, a ...interface{}) {
	s := fmt.Sprintf(format, a...)
	r.todo = append(r.todo, s)
	r.logf("  > %s", s)
}

// click records one click: pre is the game just before it, place names the
// part of the screen (the step's title).
func (r *recorder) click(pre []byte, place, tab, region string, cl WalkClick) {
	view := map[bool]string{true: "home"}[region != ""]
	if view != "" && r.ger() && r.c.AtWar("SOV") {
		view = "europe" // the Eastern front is beyond Germany's home view
	}
	r.addStep(WalkStep{Kind: "click", ID: fmt.Sprintf("click-%d", len(r.rec.Steps)+1), Title: place, Tab: tab,
		Region: region, View: view, Click: &cl}, pre)
}

// month plays one month: an overview, the clicks, then the end of the turn.
func (r *recorder) month() error {
	c := r.c
	r.turn++
	r.todo = nil
	r.turnStart = c.logTotal
	first := len(r.rec.Steps)
	switch {
	case r.ger():
		r.germanSteps()
	case r.pol() && !r.quick:
		r.steps1()
	case r.nw() != nil && !r.quick:
		r.nw().steps(r)
	}
	if r.s.nuclear {
		r.nuclearSteps()
	}
	ov := r.overview()
	if !r.quick {
		r.strikeNews()
	}
	r.events()
	r.budget()
	r.money()
	r.research()
	r.projects()
	r.military()
	r.bombs()
	r.diplomacy()
	r.uranium()
	r.war()
	if w := r.nw(); w != nil && w.sea != nil {
		if r.landing == nil {
			r.landing, r.opArmy = map[string]landingOp{}, map[string]string{}
		}
		r.seaOps(w.sea)
	}
	if r.s != nil && len(r.s.land) > 0 {
		if r.landing == nil {
			r.landing, r.opArmy = map[string]landingOp{}, map[string]string{}
		}
		r.landOps(r.s.land)
	}
	r.strike()
	r.events()
	why := "Nothing else needs changing this month. The game now plays the month out: the economy and the budget, research, production, and the moves of the other countries"
	if len(c.Wars) > 0 {
		why += ", and four weeks of fighting on every front"
	}
	r.click(r.capture(), "Top bar", "", "", WalkClick{Target: "#btn-end-turn", Action: "Click <b>End month ▶</b>",
		Why: why + ". What happened is in the next month's report."})
	// The overview lists the plan; the clicks know their place in it.
	var b strings.Builder
	b.WriteString(`<p><b>This month</b></p><ol class="walk-plan">`)
	for _, a := range r.todo {
		b.WriteString("<li>" + a + "</li>")
	}
	b.WriteString("<li>End the month.</li></ol>")
	r.rec.Steps[ov].Text += b.String()
	n, k := 0, 0
	for _, st := range r.rec.Steps[first:] {
		if st.Click != nil {
			n++
		}
	}
	for i := first; i < len(r.rec.Steps); i++ {
		if cl := r.rec.Steps[i].Click; cl != nil {
			k++
			cl.Index, cl.Count = k, n
		}
	}
	r.lastEnd = c.logTotal
	if err := c.EndTurn(); err != nil && err != ErrGameOver {
		return err
	}
	for _, l := range r.logSince(r.seen, c.logTotal) {
		if l.Category != "economy" {
			r.logf("  %s %-10s %s", l.Date, l.Category, l.Text)
		}
	}
	r.seen = c.logTotal
	if c.Date.Month == 1 || len(c.Wars) > 0 {
		p := c.Player()
		r.logf("%s GDP %.0f infl %.0f%% stab %.0f treas %.0f army %.0f GER %.0f SOV %.0f printed %.0f align %s",
			c.Date, p.GDP, p.Inflation*100, p.Stability, p.Treasury, c.warPowerNow(),
			c.Nations["GER"].MilitaryStock, c.Nations["SOV"].MilitaryStock, c.LastBudget.Printed, c.Alignment())
		for _, w := range c.Wars {
			r.logf("   front %s: %s", w.Name, w.Report)
		}
	}
	return nil
}

// overview records the start of the month: what happened in Poland and
// abroad. The plan is added when the month's decisions are known.
func (r *recorder) overview() int {
	c := r.c
	p := c.Player()
	var b strings.Builder
	fmt.Fprintf(&b, `<p class="walk-ind">GDP %s mln zł · inflation %s · stability %.0f · treasury %s · army %s</p>`,
		fmtNum(p.GDP), pctf(p.Inflation), p.Stability, fmtNum(p.Treasury), fmtNum(c.warPowerNow()))
	var home, abroad []string
	formations := 0
	if r.turn > 1 {
		for _, l := range r.logSince(r.lastEnd, r.turnStart) {
			switch {
			case l.Category == "economy" || strings.Contains(l.Text, "has lapsed") || strings.Contains(l.Text, "fully repaid"):
			case strings.HasPrefix(l.Text, "New formation ready"):
				formations++
			case l.Category == "world" || strings.HasPrefix(l.Text, "New offer from") || strings.Contains(l.Text, "counter-offers") ||
				strings.Contains(l.Text, "is making threats") || strings.Contains(l.Text, "is preparing for war"):
				abroad = append(abroad, l.Text)
			default:
				home = append(home, l.Text)
			}
		}
	}
	if formations > 0 {
		home = append(home, fmt.Sprintf("%d new formation(s) joined the army.", formations))
	}
	list := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		b.WriteString("<p><b>" + title + "</b></p><ul>")
		for i, n := range items {
			if i == 10 {
				fmt.Fprintf(&b, "<li>… and %d more in the Monthly report.</li>", len(items)-10)
				break
			}
			b.WriteString("<li>" + htmlEsc(n) + "</li>")
		}
		b.WriteString("</ul>")
	}
	if r.turn > 1 && len(home) == 0 {
		b.WriteString("<p><b>In " + c.playerName() + "</b>: a quiet month.</p>")
	}
	list("In "+c.playerName(), home)
	list("Abroad", abroad)
	r.abroad(&b)
	tab := "map"
	if len(c.Wars) > 0 {
		tab = "war"
	}
	return r.addStep(WalkStep{Kind: "turn", ID: fmt.Sprintf("turn-%d", r.turn), Title: "Turn " + fmt.Sprint(r.turn) + " · " + c.Date.String(),
		Tab: tab, Text: b.String()}, r.capture())
}

// abroad writes what the other countries did last month: their wars, their
// armies, their attitude to Poland and their war preparations.
func (r *recorder) abroad(b *strings.Builder) {
	c := r.c
	now := map[string]nationMark{}
	for _, id := range r.watched() {
		if n := c.Nations[id]; n != nil {
			now[id] = nationMark{n.MilitaryStock, n.Relations, c.Tension[id]}
		}
	}
	defer func() { r.before = now }()
	if len(c.AIWars) > 0 {
		b.WriteString("<p><b>Wars between the powers</b></p><ul>")
		for _, w := range c.AIWars {
			lead := func(side []string) string { return nationLabel(c, side[0]) }
			state := "the front is stable"
			switch {
			case w.Progress > 15:
				state = lead(w.SideA) + " is winning"
			case w.Progress < -15:
				state = lead(w.SideB) + " is winning"
			}
			fmt.Fprintf(b, "<li>%s — %s vs %s, month %d: %s (%+.0f).</li>", htmlEsc(w.Name), htmlEsc(sideNames(c, w.SideA)),
				htmlEsc(sideNames(c, w.SideB)), w.Months, htmlEsc(state), w.Progress)
		}
		b.WriteString("</ul>")
	}
	b.WriteString(`<table class="walk-abroad"><tr><th></th><th>Army</th><th>Arms budget</th><th>Relations</th><th>War preparation</th></tr>`)
	for _, id := range r.watched() {
		n, m := c.Nations[id], now[id]
		if n == nil || c.controller(id) != id {
			continue
		}
		old, ok := r.before[id]
		delta := func(v, o float64, pct, upIsBad bool) string {
			if !ok {
				return ""
			}
			d := v - o
			cls := func(d float64) string {
				if upIsBad {
					return sign(-d)
				}
				return sign(d)
			}
			if pct {
				if o <= 0 || math.Abs(d/o) < 0.005 {
					return ""
				}
				d = d / o * 100
				return fmt.Sprintf(` <span class="%s">%+.1f%%</span>`, cls(d), d)
			}
			if math.Abs(d) < 0.5 {
				return ""
			}
			return fmt.Sprintf(` <span class="%s">%+.0f</span>`, cls(d), d)
		}
		war := "—"
		if m.tension > 0 || old.tension > 0 {
			war = fmt.Sprintf("%.0f / 100%s", m.tension, delta(m.tension, old.tension, false, true))
		}
		if c.AtWar(id) {
			war = `<span class="neg">at war with ` + c.playerName() + `</span>`
		}
		fmt.Fprintf(b, `<tr title="%s"><td>%s</td><td>%s%s</td><td>%.1f%% GDP</td><td>%.0f%s</td><td>%s</td></tr>`,
			htmlEsc(n.Agenda), htmlEsc(n.Name), fmtNum(m.army), delta(m.army, old.army, true, id != "FRA" && id != "ROU" && id != "LVA" && id != "GBR"),
			c.aiMilitaryShareNow(id)*100, m.relations, delta(m.relations, old.relations, false, false), war)
	}
	b.WriteString("</table>")
}

func condNames(ids []string) string {
	var names []string
	for _, id := range ids {
		names = append(names, "“"+strings.ToLower(Conditions[id].Name)+"”")
	}
	return strings.Join(names, ", ")
}

func sideNames(c *Campaign, side []string) string {
	var names []string
	for _, id := range side {
		names = append(names, nationLabel(c, id))
	}
	return strings.Join(names, ", ")
}

func sign(v float64) string {
	if v > 0 {
		return "pos"
	}
	return "neg"
}

func fmtNum(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

func htmlEsc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// eventChoices: the recorded player's answers.
var eventChoices = map[string]int{
	"riga":            0, // demobilise quickly
	"gdynia":          0, // build the port
	"locarno":         0,
	"crash":           0, // defend the złoty
	"hitler":          2, // wait and watch
	"munich":          2, // stay neutral
	"danzig_demands":  1, // refuse
	"france_attacked": 0, // honour the alliance
}

// eventWhy explains the recorded player's answers.
var eventWhy = map[string]string{
	"riga":            "The army of 1920 costs more than the budget can pay; every soldier sent home works in the fields and factories.",
	"gdynia":          "A Polish port makes trade independent of Danzig and German goodwill.",
	"crash":           "Defending the złoty keeps the trust of lenders and savers; a devaluation would bring inflation back.",
	"hitler":          "A preventive war would need allies that will not come; we watch and rearm.",
	"munich":          "Taking a share of Czechoslovakia would make Poland Hitler's accomplice and cost us the West.",
	"danzig_demands":  "Danzig and the corridor are Poland's access to the sea; giving in only invites the next demand.",
	"france_attacked": "France is our only great-power ally: without it Poland would face Germany alone later.",
}

// events resolves pending events (after recording those with a step).
func (r *recorder) events() {
	c := r.c
	for len(c.PendingEvents) > 0 {
		pe := c.PendingEvents[0]
		r.eventStep(pe)
		ch, ok := r.s.choices[pe.ID]
		if !ok {
			ch = 0
		}
		why := r.eventWhy(pe.ID)
		if strings.HasPrefix(pe.ID, "peace:") {
			ch = 0
			why = "The enemy offers peace and our allies are no longer fighting: we take it."
			if w := c.war(strings.TrimPrefix(pe.ID, "peace:")); w != nil && len(c.alliesStillFighting(w)) > 0 {
				ch = 1 // do not abandon allies
				why = "Our allies are still fighting: a separate peace would break the alliance and leave us alone later."
			}
		}
		if enemy := strings.TrimPrefix(pe.ID, "peace:"); enemy != pe.ID && (enemy == "GER" || enemy == "ITA" || enemy == "JPN") &&
			(c.me() == "GBR" || c.me() == "USA" || c.me() == "SOV") && c.occupiedShare() < 0.35 {
			ch = 1
			why = "As in history: no separate peace with the Axis — the war ends with its surrender."
		}
		if strings.HasPrefix(pe.ID, "peace:") && r.ger() {
			ch, why = r.germanPeace(pe)
		}
		if strings.HasPrefix(pe.ID, "ultimatum:") {
			ch = 0 // refuse
			why = "Giving in cedes land and invites the next demand."
		}
		if pe.ID == "coalition" {
			ch = 0
		}
		if _, set := r.s.choices[pe.ID]; !set && strings.HasPrefix(pe.ID, "join:") && strings.HasSuffix(pe.ID, ":a") {
			ch = 1 // an ally's war of conquest is not ours
			why = "The treaty obliges us to defend our ally, not to join its wars of conquest."
		}
		if ch >= len(pe.Choices) {
			ch = 0
		}
		if why == "" {
			why = pe.Choices[ch].Effect
		}
		if why == "" {
			why = "Every historical event waits for an answer before the month can end."
		}
		pre := r.capture()
		r.decided("Event <i>%s</i>: %s.", htmlEsc(pe.Title), htmlEsc(pe.Choices[ch].Label))
		if err := c.ResolveEvent(pe.ID, ch); err != nil {
			r.logf("  event error: %v", err)
			c.PendingEvents = c.PendingEvents[1:]
			continue
		}
		r.click(pre, "Event: "+pe.Title, "", "", WalkClick{Target: fmt.Sprintf(`#modal-choices [data-choice="%d"]`, ch),
			Action: "Choose <b>" + htmlEsc(pe.Choices[ch].Label) + "</b>", Why: htmlEsc(why)})
	}
}

// budgetSlider is a budget slider: its key in the page and its label.
type budgetSlider struct {
	key, label string
	get        func(b *Budget) *float64
}

var budgetSliders = []budgetSlider{
	{"tax_rate", "Tax rate", func(b *Budget) *float64 { return &b.TaxRate }},
	{"spending_ratio", "Spending vs revenue", func(b *Budget) *float64 { return &b.SpendingRatio }},
	{"share-military", "Military", func(b *Budget) *float64 { return &b.Shares.Military }},
	{"share-industry", "Industry", func(b *Budget) *float64 { return &b.Shares.Industry }},
	{"share-infrastructure", "Infrastructure", func(b *Budget) *float64 { return &b.Shares.Infrastructure }},
	{"share-education", "Education", func(b *Budget) *float64 { return &b.Shares.Education }},
	{"share-science", "Science", func(b *Budget) *float64 { return &b.Shares.Science }},
	{"share-administration", "Administration & social", func(b *Budget) *float64 { return &b.Shares.Administration }},
}

// budget keeps the books balanced: no printing once the złoty exists.
func (r *recorder) budget() {
	if r.ger() {
		r.germanBudget()
		r.policies()
		return
	}
	c := r.c
	p := c.Player()
	y := c.Date.Year
	war := len(c.Wars) > 0
	why := map[string]string{}
	mil := 0.22
	why["share-military"] = "A peacetime army: enough to keep the divisions of 1920 fed and trained."
	switch {
	case y >= 1937:
		mil = 0.40
		why["share-military"] = "Germany is rearming fast: the army needs modern equipment — tanks, aircraft, anti-tank guns."
	case y >= 1933:
		mil = 0.32
		why["share-military"] = "Hitler is in power: time to build an army."
	}
	tax := 0.12
	why["tax_rate"] = "More revenue closes the deficit without printing money; 12% of GDP still leaves room for growth."
	if y >= 1936 {
		tax = 0.13
		why["tax_rate"] = "Rearmament needs more revenue: one point of GDP more in taxes."
	}
	why["share-industry"] = "State investment in industry: mines, steelworks and factories that private capital will not build."
	why["share-infrastructure"] = "Railways and roads join the three former partitions into one economy."
	why["share-education"] = "Schools raise human capital: slow, but the most lasting growth there is."
	why["share-science"] = "Science produces research points for new technologies."
	why["share-administration"] = "What is left goes to administration and social spending — the shares always add up to 100%."
	b := Budget{TaxRate: tax, SpendingRatio: 0.95, Shares: BudgetShares{Military: mil, Industry: 0.12,
		Infrastructure: 0.14, Education: 0.14, Science: r.s.science}}
	bomb := r.s.nuclear && !c.Tech.Researched["nuclear_weapon"]
	if bomb {
		why["share-science"] = "The race for the bomb: research points are the only road to it, so science gets three times the usual share — paid for by administration."
		why["share-administration"] = "What is left goes to administration and social spending: less than usual, because science comes first."
	}
	if war {
		b = Budget{TaxRate: 0.17, SpendingRatio: 1.0, Shares: BudgetShares{Military: 0.62, Industry: 0.08,
			Infrastructure: 0.08, Education: 0.06, Science: 0.04}}
		if bomb {
			b.Shares.Science, b.Shares.Military = 0.15, 0.51
			why["share-science"] = "Even at war science keeps 15%: the bomb is closer than any victory on the front."
		}
		why["tax_rate"] = "At war: taxes up to 17% of GDP — survival matters more than growth."
		why["spending_ratio"] = "The treasury is empty: we spend what we collect. Printing money would bring inflation back in the middle of the war."
		why["share-military"] = "62% to the army: the war is fought with what the budget buys."
		for _, k := range []string{"share-industry", "share-infrastructure", "share-education", "share-science"} {
			why[k] = "Cut to make room for the army."
		}
	}
	// The coalition's demands on the budget.
	gov := c.Politics.Government
	if contains(gov, "endecja") && b.Shares.Military < 0.25 {
		b.Shares.Military = 0.25
		b.Shares.Industry -= 0.03
		why["share-military"] = "The National Democrats in the government demand at least 25% for the army; a coalition whose demands are ignored falls."
		why["share-industry"] = "Cut to pay for the army the National Democrats demand."
	}
	if contains(gov, "sanacja") && b.Shares.Military < 0.30 {
		b.Shares.Industry -= 0.30 - b.Shares.Military
		b.Shares.Military = 0.30
		why["share-military"] = "Piłsudski's camp in the government demands at least 30% for the army."
		why["share-industry"] = "Cut to pay for the army Piłsudski's camp demands."
	}
	if contains(gov, "pps") {
		b.Shares.Infrastructure -= 0.04
		b.Shares.Education -= 0.03
		why["share-administration"] = "The Socialists in the government demand social spending: it comes out of infrastructure and education."
	}
	b.Shares.Administration = 1 - b.Shares.Military - b.Shares.Industry - b.Shares.Infrastructure - b.Shares.Education - b.Shares.Science
	// Spending: leave room for projects and debt service.
	if rev := c.LastBudget.Revenue; rev > 0 && !war {
		room := (rev - c.projectSpending() - c.LastBudget.DebtService) / rev
		why["spending_ratio"] = fmt.Sprintf("Revenue is %.0f mln zł a month; projects (%.0f) and debt service (%.0f) are paid on top, so the budget can spend about %.0f%% of revenue without a deficit.",
			rev, c.projectSpending(), c.LastBudget.DebtService, room*100)
		// Spend a surplus over a year, keeping a reserve of 150 mln zł.
		if extra := p.Treasury - 150; extra > 0 {
			room += extra / 12 / rev
			why["spending_ratio"] += fmt.Sprintf(" The treasury holds %.0f mln zł above a reserve of 150: we spend that over a year.", extra)
		}
		b.SpendingRatio = clamp(room, 0.8, 1.3)
	} else if !war {
		why["spending_ratio"] = "Above 100% the deficit is paid by printing money — that is what drives inflation. 95% leaves a small surplus for the reserve."
	}
	if rev := c.LastBudget.Revenue; rev > 0 && war && p.Treasury > 0 {
		b.SpendingRatio = clamp(1+p.Treasury/6/rev, 1, 1.6) // the war chest goes to the army
		why["spending_ratio"] = fmt.Sprintf("The war chest: the treasury's %.0f mln zł is spent on the army over six months.", p.Treasury)
	}
	if r.s.nuclear && !war && c.Tech.Researched["nuclear_weapon"] && c.Military.Nukes+map[bool]int{true: 1}[c.Military.NukeBuild > 0] < 3 && b.SpendingRatio > 0.9 {
		b.SpendingRatio = 0.9
		why["spending_ratio"] = fmt.Sprintf("We save for the next bomb: %d mln zł from the treasury each. Spending 90%% of revenue leaves a surplus every month.", nukeCost)
	}
	if c.hasActiveCondition(CondAdviser) && b.SpendingRatio > 1 {
		b.SpendingRatio = 1 // the American adviser forbids deficits
		why["spending_ratio"] = "The American financial adviser forbids deficits: at most 100% of revenue."
	}
	cur := p.Budget
	// Small moves of the spending slider are not worth a click.
	if math.Abs(b.SpendingRatio-cur.SpendingRatio) < 0.05 && !(c.hasActiveCondition(CondAdviser) && cur.SpendingRatio > 1) {
		b.SpendingRatio = cur.SpendingRatio
	}
	b.SpendingRatio = math.Round(b.SpendingRatio*100) / 100
	var moved []budgetSlider
	for _, s := range budgetSliders {
		if math.Abs(*s.get(&b)-*s.get(&cur)) >= 0.0005 {
			moved = append(moved, s)
		}
	}
	if len(moved) > 0 {
		pre := r.capture()
		if err := c.SetBudget(b); err != nil {
			r.logf("  budget: %v", err)
		} else {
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
	}
	r.policies()
}

// policies meets the coalition partners' demands on policy.
func (r *recorder) policies() {
	c := r.c
	gov := c.Politics.Government
	set := func(k, v, who string) {
		if c.Politics.Policies[k] != v {
			pre := r.capture()
			if err := c.SetPolicy(k, v); err == nil {
				name := strings.ReplaceAll(k, "_", " ")
				r.click(pre, "Politics tab", "politics", "", WalkClick{Target: fmt.Sprintf(`#tab-politics [data-policy="%s"][data-value="%s"]`, k, v),
					Action: fmt.Sprintf("Set <b>%s</b> to <b>%s</b>", name, v),
					Why:    who + " in the government demand it. A coalition partner whose demands are ignored leaves, and the government falls."})
				r.decided("Policy: %s → %s.", name, v)
			}
		}
	}
	if contains(gov, "peasant") && c.Politics.Policies["land_reform"] == "none" {
		set("land_reform", "moderate", "The Peasant Party")
	}
	if contains(gov, "pps") {
		set("labour", "social", "The Socialists")
	}
	if contains(gov, "endecja") && c.Politics.Policies["minorities"] == "autonomy" {
		set("minorities", "tolerance", "The National Democrats")
	}
	if contains(gov, "minorities") && c.Politics.Policies["minorities"] == "assimilation" {
		set("minorities", "tolerance", "The minorities' bloc")
	}
}

// money: a stabilisation loan and the currency reform.
func (r *recorder) money() {
	c := r.c
	p := c.Player()
	if c.Date.Year == 1921 && !r.done["walk_loan"] && r.pol() {
		for _, partner := range []string{"USA", "GBR", "FRA"} {
			pre := r.capture()
			res, err := c.Propose(ProposalRequest{Partner: partner, Type: AgreementLoan, Terms: Terms{Amount: 400,
				InterestRate: 0.08, DurationMonths: 180, GraceMonths: 24, Conditions: []string{}}})
			if err != nil || (res.Outcome != "accepted" && res.Outcome != "countered") {
				continue
			}
			name := c.Nations[partner].Name
			fill := map[string]string{"#p-partner": partner, "#p-type": "loan", "#p-amount": "400", "#p-rate": "8", "#p-years": "15", "#p-grace": "24"}
			r.click(pre, "Agreements tab", "agreements", "", WalkClick{Target: "#propose-form", Fill: fill,
				Action: fmt.Sprintf("Fill in the request: <b>%s</b>, loan, 400 mln zł, 8%%, 15 years, 24 months' grace", name),
				Why:    "A new currency needs a reserve of at least 300 mln zł, and the treasury is empty. We ask a rich lender; the grace period means no repayments for two years."})
			r.click(pre, "Agreements tab", "agreements", "", WalkClick{Target: "#btn-propose", Fill: fill, Action: "Click <b>Propose</b>",
				Why: "The partner answers at once: it accepts, refuses or makes a counter-offer. Up to three rounds of talks a month."})
			if res.Outcome == "accepted" {
				r.done["walk_loan"] = true
				r.decided("Loan from %s: 400 mln zł at 8%%.", name)
				break
			}
			if res.Proposal != nil && res.Proposal.Terms.InterestRate <= 0.10 {
				pre2 := r.capture()
				if _, err := c.RespondToProposal(res.Proposal.ID, true); err == nil {
					r.done["walk_loan"] = true
					t := res.Proposal.Terms
					r.click(pre2, "Agreements tab", "agreements", "", WalkClick{Target: fmt.Sprintf(`#offers [data-accept="%s"]`, res.Proposal.ID),
						Action: "Accept the counter-offer: click <b>Accept</b>",
						Why: fmt.Sprintf("%s wants %.1f%% and %s. Expensive and humbling — but an adviser who vetoes deficits is exactly the discipline the new currency needs.",
							name, t.InterestRate*100, condNames(t.Conditions))})
					r.decided("Loan from %s: 400 mln zł at %.1f%% with %s.", name, t.InterestRate*100, condNames(t.Conditions))
					break
				}
			}
		}
	}
	// Cheap credit from friends is worth taking.
	for _, pr := range append([]*Proposal(nil), c.Proposals...) {
		t := pr.Terms
		if pr.Type == AgreementLoan && t.InterestRate <= 0.06 && !t.has(CondAdviser) && !t.has(CondCollateral) {
			if pr.Partner == "FRA" && t.Amount >= 300 && c.Date.Year >= 1936 && !r.ger() {
				r.snap("credit", "A French credit", "agreements", "", "#offers", fmt.Sprintf(`
<p>Offers from abroad wait here for an answer. France, worried by German rearmament, offers %.0f mln zł at %.1f%% for %d years.</p>
<p>Cheap credit from an ally is worth taking: it goes into the army and the COP factories. The recorded player accepts loans at up to 6%% without humiliating conditions (a foreign adviser or pledged monopolies).</p>`, t.Amount, t.InterestRate*100, t.DurationMonths/12))
			}
			pre := r.capture()
			if _, err := c.RespondToProposal(pr.ID, true); err == nil {
				name := c.Nations[pr.Partner].Name
				cond := ""
				if len(t.Conditions) > 0 {
					cond = " The condition, " + condNames(t.Conditions) + ", is one we can live with."
				}
				r.click(pre, "Agreements tab", "agreements", "", WalkClick{Target: fmt.Sprintf(`#offers [data-accept="%s"]`, pr.ID),
					Action: fmt.Sprintf("Accept the loan from <b>%s</b>", name),
					Why: fmt.Sprintf("%.0f mln zł at %.1f%% for %d years is cheap credit: it pays for investment and the army. Our rule: take loans at up to 6%% without an adviser or pledged monopolies.%s",
						t.Amount, t.InterestRate*100, t.DurationMonths/12, cond)})
				r.decided("Loan from %s: %.0f mln zł at %.1f%%.", name, t.Amount, t.InterestRate*100)
			}
		}
	}
	if !p.CurrencyReformed {
		if ok, _ := c.CanReformCurrency(); ok {
			if r.pol() {
				r.snap("reform", "The złoty", "map", "", "#reform-box", textReform(c))
			}
			cur, why := "złoty", "Inflation is under control and the reserve is there: the złoty replaces the Polish mark. From now on, printing money would ruin it again."
			if !r.pol() {
				cur = currencyOf[c.me()]
				why = "Inflation is under control and the reserve is there: the " + cur + " puts the money on a sound footing. From now on, printing money would ruin it again."
			}
			pre := r.capture()
			if err := c.ReformCurrency(); err == nil {
				r.click(pre, "Economy (left panel)", "", "", WalkClick{Target: "#reform-box button", Action: "Click <b>Introduce the " + cur + "</b>", Why: why})
				r.decided("Currency reform: the %s.", cur)
			}
		}
	}
}

var walkResearch = []string{"rail_unification", "modern_administration", "electrification", "university_reform",
	"infantry_weapons", "chemistry", "radio", "steel", "land_consolidation", "automotive", "aviation", "anti_tank",
	"tanks", "motorisation", "synthetic_fuel", "radar", "anti_aircraft", "mass_production"}

func (r *recorder) research() {
	c := r.c
	if c.Tech.Current != "" {
		return
	}
	start := func(t *Tech, why string) {
		pre := r.capture()
		if err := c.SetResearch(t.ID); err != nil {
			return
		}
		r.click(pre, "Research tab", "research", "", WalkClick{Target: fmt.Sprintf(`#tab-research [data-tech="%s"]`, t.ID),
			Action: "Click <b>" + htmlEsc(t.Name) + "</b>", Why: htmlEsc(t.Description) + " " + why})
		r.decided("Research: %s.", htmlEsc(t.Name))
	}
	for _, id := range r.s.research {
		if t := techByID[id]; t != nil && !c.Tech.Researched[id] {
			if ok, _ := c.TechStatus(t); ok {
				why := "The last research has finished; this is next on our plan."
				if r.s.nuclear && !c.Tech.Researched["nuclear_weapon"] {
					why = "The next step on the road to the bomb."
				}
				start(t, why)
				return
			}
			if r.s.nuclear && nuclearChain[id] {
				r.bankStep(t)
				return // wait for it, banking research points
			}
		}
	}
	for i := range Techs {
		t := &Techs[i]
		if ok, _ := c.TechStatus(t); ok && !c.Tech.Researched[t.ID] {
			start(t, "Our plan is done; the first technology available is better than none.")
			return
		}
	}
}

var walkProjects = [][2]string{{"Lublin Voivodeship", "railway"}, {"Wołyń Voivodeship", "school"},
	{"Kielce Voivodeship", "power"}, {"Lublin Voivodeship", "industry"}, {"Kielce Voivodeship", "coal_mine"},
	{"Lublin Voivodeship", "arms_works"}, {"Kielce Voivodeship", "iron_mine"}, {"Lwów Voivodeship", "oil_wells"},
	{"Kielce Voivodeship", "steelworks"}, {"Lublin Voivodeship", "vehicle_works"}, {"Warsaw Voivodeship", "aircraft_works"},
	{"Polesie Voivodeship", "railway"}, {"Pomeranian Voivodeship", "fort"}, {"Poznań Voivodeship", "fort"},
	{"Silesian Voivodeship", "fort"}, {"Lublin Voivodeship", "refinery"}, {"Kielce Voivodeship", "arms_works"},
	{"Warsaw Voivodeship", "industry"}, {"Łódź Voivodeship", "fort"}, {"Wilno Land", "school"}}

// projects: invest while the budget allows it without printing.
func (r *recorder) projects() {
	c := r.c
	p := c.Player()
	if c.Date.Before(1923, 1) || len(c.Wars) > 0 {
		return
	}
	for _, pr := range r.projectList() {
		if r.done["walk_project_"+pr[0]+pr[1]] {
			continue
		}
		pt := projectTypeByID[pr[1]]
		if pt == nil {
			r.done["walk_project_"+pr[0]+pr[1]] = true
			continue
		}
		monthly := pt.Cost / float64(pt.Months)
		limit := 0.10 * c.LastBudget.Revenue
		if !p.CurrencyReformed || c.projectSpending()+monthly > limit || len(c.Projects) >= 5 {
			return
		}
		pre := r.capture()
		if err := c.StartProject(c.regionByName(pr[0]), pr[1]); err != nil {
			r.logf("  project %s %s: %v", pr[0], pr[1], err)
			if e := strings.ToLower(err.Error()); strings.Contains(e, "already") || strings.Contains(e, "needs") || strings.Contains(e, "cannot") || strings.Contains(e, "max level") {
				r.done["walk_project_"+pr[0]+pr[1]] = true
			}
			return
		}
		r.done["walk_project_"+pr[0]+pr[1]] = true
		why := fmt.Sprintf("%s It costs %.0f mln zł a month for %d months. Our rule: all projects together stay under 10%% of revenue (%.0f mln zł a month), so nothing is paid with printed money.",
			htmlEsc(pt.Description), monthly, pt.Months, limit)
		r.click(pre, "Map → "+pr[0], "map", pr[0], WalkClick{Target: "#map-canvas", Action: "Click <b>" + pr[0] + "</b> on the map to open the province",
			Why: "Projects are built province by province: the panel under the map shows the province and what can be built there."})
		r.click(pre, "Province: "+pr[0], "map", pr[0], WalkClick{Target: fmt.Sprintf(`#province-panel [data-project="%s"]`, pr[1]),
			Action: "Click <b>" + htmlEsc(pt.Name) + "</b>", Why: why})
		r.decided("Build %s in %s.", htmlEsc(pt.Name), pr[0])
	}
}

func (r *recorder) military() {
	c := r.c
	if c.Date.Before(1933, 1) {
		return
	}
	want := 4
	if r.s.queue > 0 {
		want = r.s.queue
	}
	if len(c.Wars) > 0 {
		want = 8
	}
	units := []string{"infantry", "artillery", "armour", "fighter"}
	if c.Date.Year >= 1936 {
		units = []string{"armour", "fighter", "infantry", "anti"}
	}
	rivals := fmt.Sprintf("Germany's army is %s, ours %s.", fmtNum(c.Nations["GER"].MilitaryStock), fmtNum(c.warPowerNow()))
	if c.japanPlayed() {
		// The navy's share: a carrier when the slipways allow, escorts, and the army in China.
		units = []string{"infantry", "destroyer", "fighter", "submarine"}
		if c.Military.Units["carrier"] < c.Military.Units["destroyer"]/8 {
			units = append([]string{"carrier"}, units...) // about one carrier to eight escorts
		}
		rivals = fmt.Sprintf("America's forces are %s, ours %s.", fmtNum(c.Nations["USA"].MilitaryStock), fmtNum(c.warPowerNow()))
	}
	if c.me() == "GBR" {
		// An island empire: the Navy first, then the RAF, then the army.
		units = []string{"destroyer", "fighter", "submarine", "infantry", "bomber", "armour"}
		if c.Tech.Researched["naval_aviation"] && c.Military.Units["carrier"] < c.Military.Units["destroyer"]/10 {
			units = append([]string{"carrier"}, units...)
		}
		rivals = fmt.Sprintf("Germany's forces are %s, ours %s.", fmtNum(c.Nations["GER"].MilitaryStock), fmtNum(c.warPowerNow()))
	}
	if w := r.nw(); w != nil && len(w.units) > 0 {
		units, rivals = w.units, r.forces()
		if w.sea != nil && len(w.sea.fleets) > 0 && r.done["fleet:"+w.sea.fleets[0].name] {
			// The fleets rule the sea: now the divisions they will carry ashore.
			units = []string{"infantry", "armour", "infantry", "artillery", "fighter", "destroyer", "carrier"}
			if len(w.sea.build) > 0 {
				units = w.sea.build
			}
		}
	}
	if r.ger() {
		want, units = r.germanQueue()
		rivals = fmt.Sprintf("Our army is %s; France's %s, the Red Army's %s.", fmtNum(c.warPowerNow()),
			fmtNum(c.Nations["FRA"].MilitaryStock), fmtNum(c.Nations["SOV"].MilitaryStock))
	}
	var ordered []string
	for _, u := range units {
		if len(c.Military.Queue) >= want {
			break
		}
		pre := r.capture()
		if c.QueueUnit(u, 1) == nil {
			ut := unitTypeByID[u]
			ordered = append(ordered, ut.Name)
			r.click(pre, "Military tab", "military", "", WalkClick{Target: fmt.Sprintf(`#tab-military [data-build="%s"][data-n="1"]`, u),
				Action: "Click <b>+1</b> next to <b>" + ut.Name + "</b>",
				Why: fmt.Sprintf("A %s costs %.0f mln zł and %.1f a month to keep. We keep %d orders in the queue so the arms factories never stand idle. %s",
					strings.ToLower(ut.Name), ut.Cost, ut.Upkeep, want, rivals)})
		}
	}
	if len(ordered) > 0 {
		r.decided("Order %s.", strings.Join(ordered, ", "))
	}
}

// treatyWhy explains the recorded player's treaties.
var treatyWhy = map[string]string{
	"ROU": "Romania shares our fear of Soviet Russia; the alliance of 1921 covers the south-east.",
	"FRA": "France is the great power that wants a strong Poland to contain Germany.",
	"GBR": "A British guarantee adds weight to deterrence: Germany must count on a war in the West.",
	"SOV": "A non-aggression pact lowers the Soviet threat while we watch Germany.",
	"LVA": "Latvia guards the north-east and shares our interest in staying independent.",
	"CZE": "Czechoslovakia is the other French ally facing Germany.",
}

// diplomacy: alliances in the West and with the neighbours, once a year.
func (r *recorder) diplomacy() {
	c := r.c
	if c.Date.Month != 1 || len(c.Wars) > 0 {
		return
	}
	labels := map[string]string{TreatyAlliance: "Alliance", TreatyGuarantee: "Guarantee", TreatyNAP: "Pact"}
	for _, d := range r.treatyList() {
		pre := r.capture()
		if res, err := c.ProposeTreaty(d[0], d[1]); err == nil && res.Accepted {
			name := c.Nations[d[0]].Name
			r.click(pre, "Diplomacy tab", "world", "", WalkClick{Target: fmt.Sprintf(`#tab-world [data-treaty="%s"][data-partner="%s"]`, d[1], d[0]),
				Action: fmt.Sprintf("In the row of <b>%s</b>, click <b>%s</b>", name, labels[d[1]]),
				Why:    r.treatyWhy(d[0]) + " A green button means the partner is likely to accept. Alliances are the cheapest deterrence there is."})
			r.decided("%s with %s.", labels[d[1]], name)
		}
	}
}

// war: the general staff fights; the player sets the directives.
func (r *recorder) war() {
	if r.ger() {
		r.germanWar()
		return
	}
	c := r.c
	for _, w := range c.Wars {
		if w.Distant {
			continue // no land front: no directive to give (the page shows none)
		}
		posture := "defend"
		why := fmt.Sprintf("Our forces on this front (%s) are weaker than the enemy's (%s): holding the line costs the attacker more than us.", fmtNum(w.PolFront), fmtNum(w.EnemyFront))
		if w.PolFront >= w.EnemyFront {
			why = fmt.Sprintf("Our forces on this front (%s) are not much stronger than the enemy's (%s): an offensive needs clear superiority, so we hold the line.", fmtNum(w.PolFront), fmtNum(w.EnemyFront))
		}
		if w.Enemy == "GER" && c.aiWarBetween("GER", "FRA") != nil && c.polFront(w) > 1.1*w.EnemyFront {
			posture = "attack"
			why = "France is fighting Germany and our front is stronger: time to attack while Germany is busy in the West."
		}
		if c.japanPlayed() && w.Enemy == "CHN" && c.polFront(w) > 1.5*w.EnemyFront {
			posture = "attack"
			why = "Our divisions outgun China's armies several times over: we push inland, city by city."
		} else if !c.polish() && !w.Distant && c.polFront(w) > 1.5*w.EnemyFront {
			posture = "attack"
			why = fmt.Sprintf("Our forces on this front (%s) are half again the enemy's (%s): we go over to the offensive.", fmtNum(w.PolFront), fmtNum(w.EnemyFront))
		}
		if w.Posture != posture {
			pre := r.capture()
			if c.SetFront(w.Enemy, posture, 0) != nil {
				continue
			}
			label := strings.SplitN(Postures[posture], ":", 2)[0]
			sel := fmt.Sprintf(`#tab-war [data-posture-set="%s"][data-posture-value="%s"]`, w.Enemy, posture)
			r.click(pre, "War tab · "+w.Name, "war", "", WalkClick{Target: sel, Action: "Click the directive <b>" + htmlEsc(label) + "</b>",
				Why: why + " The directive applies to the armies left to the general staff on this front."})
			r.decided("%s: directive %s.", w.Name, htmlEsc(label))
		}
	}
}

// final records the end of the campaign.
func (r *recorder) final() {
	if r.ger() {
		r.snap("end", "The end of the walkthrough", "map", "political", "#btn-report", r.germanEnd())
		return
	}
	if r.s.nuclear {
		r.snap("end", "The end of the walkthrough", "map", "political", "#btn-report", textEndNuclear(r.c, r.bombDate))
		return
	}
	if w := r.nw(); w != nil {
		r.snap("end", "The end of the walkthrough", "map", "political", "#btn-report", r.nationEnd(w))
		return
	}
	r.snap("end", "The end of the campaign", "map", "political", "#btn-report", textEnd(r.c))
}
