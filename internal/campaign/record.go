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
// recorded turn by turn: a snapshot of every month with the player's
// decisions, and commented highlights in between. RecordWalkthrough plays
// it in memory; the API loads the snapshots one by one.

// WalkthroughSeed is the seed of the recorded campaign.
const WalkthroughSeed = 7

// WalkRecording is a recorded walkthrough.
type WalkRecording struct {
	Steps []WalkStep
	Turns int
	snaps [][]byte // gzipped JSON of the campaign, one per step
}

// recorder plays the walkthrough campaign.
type recorder struct {
	c          *Campaign
	rec        *WalkRecording
	story      io.Writer
	seen       int // log lines already written to the story
	turnStart  int // log length when this turn began (last month's report follows lastEnd)
	lastEnd    int // log length before the last EndTurn
	turn       int
	actions    []walkAction // the player's decisions this turn
	budgetSet  *Budget      // the budget last applied
	before     map[string]nationMark
	done       map[string]bool
}

// walkAction is one decision: where the player clicks and what it does.
type walkAction struct{ where, what string }

// nationMark is a foreign country as it was at the end of the last turn.
type nationMark struct{ army, relations, tension float64 }

// watched are the countries shown in each turn's view abroad.
var watched = []string{"GER", "SOV", "CZE", "LTU", "LVA", "ROU", "HUN", "FRA", "GBR", "ITA"}

// RecordWalkthrough plays the walkthrough campaign; the game's log goes to
// story.
func RecordWalkthrough(m *worldmap.Map, story io.Writer) (*WalkRecording, error) {
	c := NewCampaign(WalkthroughSeed)
	c.initProvinces(m)
	r := &recorder{c: c, rec: &WalkRecording{}, story: story, done: map[string]bool{}}
	for !c.GameOver && c.Date.Before(1946, 1) {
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
	data, err := json.Marshal(r.c)
	if err != nil {
		panic(err)
	}
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	w.Write(data)
	w.Close()
	r.rec.snaps = append(r.rec.snaps, z.Bytes())
	st.N, st.Date, st.Turn = len(r.rec.snaps), r.c.Date.String(), r.turn
	st.Text = strings.TrimSpace(st.Text)
	r.rec.Steps = append(r.rec.Steps, st)
	if st.Kind == "highlight" {
		fmt.Fprintf(r.story, "\n=== STEP %d %s (%s) ===\n", st.N, st.ID, r.c.Date)
	}
}

func (r *recorder) logf(format string, a ...interface{}) {
	fmt.Fprintf(r.story, format+"\n", a...)
}

// act notes a decision of the player for this turn's summary: where is the
// place in the interface, what is the click.
func (r *recorder) act(where, format string, a ...interface{}) {
	s := fmt.Sprintf(format, a...)
	r.actions = append(r.actions, walkAction{where, s})
	r.logf("  > [%s] %s", where, s)
}

// month plays one month: decisions, a snapshot, then the end of the turn.
func (r *recorder) month() error {
	c := r.c
	r.turn++
	r.actions = nil
	r.turnStart = len(c.Log)
	r.events()
	r.budget()
	r.money()
	r.research()
	r.projects()
	r.military()
	r.diplomacy()
	r.war()
	r.steps1()
	r.events()
	r.turnFrame()
	r.lastEnd = len(c.Log)
	if err := c.EndTurn(); err != nil && err != ErrGameOver {
		return err
	}
	for _, l := range c.Log[r.seen:] {
		if l.Category != "economy" {
			r.logf("  %s %-10s %s", l.Date, l.Category, l.Text)
		}
	}
	r.seen = len(c.Log)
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

// turnFrame records the month: what happened in Poland and abroad, and
// where the player clicks.
func (r *recorder) turnFrame() {
	c := r.c
	p := c.Player()
	var b strings.Builder
	fmt.Fprintf(&b, `<p class="walk-ind">GDP %s mln zł · inflation %s · stability %.0f · treasury %s · army %s</p>`,
		fmtNum(p.GDP), pctf(p.Inflation), p.Stability, fmtNum(p.Treasury), fmtNum(c.warPowerNow()))
	var home, abroad []string
	formations := 0
	if r.turn > 1 {
		for _, l := range c.Log[r.lastEnd:r.turnStart] {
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
		b.WriteString("<p><b>In Poland</b>: a quiet month.</p>")
	}
	list("In Poland", home)
	list("Abroad", abroad)
	r.abroad(&b)
	b.WriteString(`<p><b>Your clicks this turn</b></p><ol class="walk-clicks">`)
	for _, a := range r.actions {
		b.WriteString("<li><span class=\"where\">" + htmlEsc(a.where) + "</span> " + a.what + "</li>")
	}
	if len(r.actions) == 0 {
		b.WriteString("<li>Nothing to change: the budget and orders stay as they are.</li>")
	}
	b.WriteString(`<li><span class="where">Top bar</span> <b>End month ▶</b></li></ol>`)
	tab := "map"
	if len(c.Wars) > 0 {
		tab = "war"
	}
	r.snapAt(WalkStep{Kind: "turn", ID: fmt.Sprintf("turn-%d", r.turn), Title: "Turn " + fmt.Sprint(r.turn) + " · " + c.Date.String(),
		Tab: tab, Text: b.String()})
}

// abroad writes what the other countries did last month: their wars, their
// armies, their attitude to Poland and their war preparations.
func (r *recorder) abroad(b *strings.Builder) {
	c := r.c
	now := map[string]nationMark{}
	for _, id := range watched {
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
	for _, id := range watched {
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
			war = `<span class="neg">at war with Poland</span>`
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

// events resolves pending events (after recording those with a step).
func (r *recorder) events() {
	c := r.c
	for len(c.PendingEvents) > 0 {
		pe := c.PendingEvents[0]
		r.eventStep(pe)
		ch, ok := eventChoices[pe.ID]
		if !ok {
			ch = 0
		}
		if strings.HasPrefix(pe.ID, "peace:") {
			ch = 0
			if w := c.war(strings.TrimPrefix(pe.ID, "peace:")); w != nil && len(c.alliesStillFighting(w)) > 0 {
				ch = 1 // do not abandon allies
			}
		}
		if strings.HasPrefix(pe.ID, "ultimatum:") {
			ch = 0 // refuse
		}
		if pe.ID == "coalition" {
			ch = 0
		}
		if ch >= len(pe.Choices) {
			ch = 0
		}
		r.act("Event window · "+pe.Title, "choose “%s”", pe.Choices[ch].Label)
		if err := c.ResolveEvent(pe.ID, ch); err != nil {
			r.logf("  event error: %v", err)
			c.PendingEvents = c.PendingEvents[1:]
		}
	}
}

// budget keeps the books balanced: no printing once the złoty exists.
func (r *recorder) budget() {
	c := r.c
	p := c.Player()
	y := c.Date.Year
	mil := 0.22
	switch {
	case y >= 1937:
		mil = 0.40
	case y >= 1933:
		mil = 0.32
	}
	tax := 0.12
	if y >= 1936 {
		tax = 0.13
	}
	b := Budget{TaxRate: tax, SpendingRatio: 0.95, Shares: BudgetShares{Military: mil, Industry: 0.12,
		Infrastructure: 0.14, Education: 0.14, Science: 0.06}}
	if len(c.Wars) > 0 {
		b = Budget{TaxRate: 0.17, SpendingRatio: 1.0, Shares: BudgetShares{Military: 0.62, Industry: 0.08,
			Infrastructure: 0.08, Education: 0.06, Science: 0.04}}
	}
	// The coalition's demands on the budget.
	gov := c.Politics.Government
	if contains(gov, "endecja") && b.Shares.Military < 0.25 {
		b.Shares.Military = 0.25
		b.Shares.Industry -= 0.03
	}
	if contains(gov, "sanacja") && b.Shares.Military < 0.30 {
		b.Shares.Industry -= 0.30 - b.Shares.Military
		b.Shares.Military = 0.30
	}
	if contains(gov, "pps") {
		b.Shares.Infrastructure -= 0.04
		b.Shares.Education -= 0.03
	}
	b.Shares.Administration = 1 - b.Shares.Military - b.Shares.Industry - b.Shares.Infrastructure - b.Shares.Education - b.Shares.Science
	// Leave room for projects and debt service.
	if rev := c.LastBudget.Revenue; rev > 0 && len(c.Wars) == 0 {
		room := (rev - c.projectSpending() - c.LastBudget.DebtService) / rev
		// Spend a surplus over a year, keeping a reserve of 150 mln zł.
		if extra := p.Treasury - 150; extra > 0 {
			room += extra / 12 / rev
		}
		b.SpendingRatio = clamp(room, 0.8, 1.3)
	}
	if rev := c.LastBudget.Revenue; rev > 0 && len(c.Wars) > 0 && p.Treasury > 0 {
		b.SpendingRatio = clamp(1+p.Treasury/6/rev, 1, 1.6) // the war chest goes to the army
	}
	if c.hasActiveCondition(CondAdviser) {
		b.SpendingRatio = math.Min(b.SpendingRatio, 1) // the American adviser forbids deficits
	}
	b.SpendingRatio = math.Round(b.SpendingRatio*100) / 100
	if err := c.SetBudget(b); err != nil {
		r.logf("  budget: %v", err)
		return
	}
	// Report the sliders the player moves, not the ones left alone; the
	// spending ratio is fine-tuned every month, so only a move of 5 points
	// or more is shown.
	old := r.budgetSet
	var moved []string
	slider := func(name string, from, to float64, step float64) {
		if old == nil || math.Abs(from-to) >= step {
			if old == nil {
				moved = append(moved, fmt.Sprintf("%s %.0f%%", name, to*100))
			} else {
				moved = append(moved, fmt.Sprintf("%s %.0f%% → %.0f%%", name, from*100, to*100))
			}
		}
	}
	var o Budget
	if old != nil {
		o = *old
	}
	slider("Tax rate", o.TaxRate, b.TaxRate, 0.005)
	slider("Spending vs revenue", o.SpendingRatio, b.SpendingRatio, 0.05)
	slider("Military", o.Shares.Military, b.Shares.Military, 0.005)
	slider("Industry", o.Shares.Industry, b.Shares.Industry, 0.005)
	slider("Infrastructure", o.Shares.Infrastructure, b.Shares.Infrastructure, 0.005)
	slider("Education", o.Shares.Education, b.Shares.Education, 0.005)
	slider("Science", o.Shares.Science, b.Shares.Science, 0.005)
	slider("Administration & social", o.Shares.Administration, b.Shares.Administration, 0.005)
	if len(moved) > 0 {
		r.budgetSet = &b
		r.act("Budget panel (left)", "%s → <b>Apply budget</b>", strings.Join(moved, ", "))
	}
	r.policies()
}

// policies meets the coalition partners' demands on policy.
func (r *recorder) policies() {
	c := r.c
	gov := c.Politics.Government
	set := func(k, v string) {
		if c.Politics.Policies[k] != v {
			if err := c.SetPolicy(k, v); err == nil {
				r.act("Politics tab", "%s: %s (a coalition demand)", strings.ReplaceAll(k, "_", " "), v)
			}
		}
	}
	if contains(gov, "peasant") && c.Politics.Policies["land_reform"] == "none" {
		set("land_reform", "moderate")
	}
	if contains(gov, "pps") {
		set("labour", "social")
	}
	if contains(gov, "endecja") && c.Politics.Policies["minorities"] == "autonomy" {
		set("minorities", "tolerance")
	}
	if contains(gov, "minorities") && c.Politics.Policies["minorities"] == "assimilation" {
		set("minorities", "tolerance")
	}
}

// money: a stabilisation loan and the currency reform.
func (r *recorder) money() {
	c := r.c
	p := c.Player()
	if c.Date.Year == 1921 && !c.Flags["walk_loan"] {
		for _, partner := range []string{"USA", "GBR", "FRA"} {
			res, err := c.Propose(ProposalRequest{Partner: partner, Type: AgreementLoan, Terms: Terms{Amount: 400,
				InterestRate: 0.08, DurationMonths: 180, GraceMonths: 24, Conditions: []string{}}})
			if err == nil && res.Outcome == "accepted" {
				c.Flags["walk_loan"] = true
				r.act("Agreements tab", "Negotiate with %s → loan of 400 mln zł at 8%% for 15 years → <b>Propose</b>: accepted", c.Nations[partner].Name)
				break
			}
			if err == nil && res.Outcome == "countered" && res.Proposal != nil && res.Proposal.Terms.InterestRate <= 0.10 {
				if _, err := c.RespondToProposal(res.Proposal.ID, true); err == nil {
					c.Flags["walk_loan"] = true
					r.act("Agreements tab", "Negotiate with %s → loan of 400 mln zł at 8%% → <b>Propose</b>; it counter-offers %.1f%% with %s → <b>Accept</b>", c.Nations[partner].Name,
						res.Proposal.Terms.InterestRate*100, condNames(res.Proposal.Terms.Conditions))
					break
				}
			}
		}
	}
	// Cheap credit from friends is worth taking.
	for _, pr := range append([]*Proposal(nil), c.Proposals...) {
		t := pr.Terms
		if pr.Type == AgreementLoan && t.InterestRate <= 0.06 && !t.has(CondAdviser) && !t.has(CondCollateral) {
			if pr.Partner == "FRA" && t.Amount >= 300 && c.Date.Year >= 1936 {
				r.snap("credit", "A French credit", "agreements", "", "#offers", fmt.Sprintf(`
<p>Offers from abroad wait here for an answer. France, worried by German rearmament, offers %.0f mln zł at %.1f%% for %d years.</p>
<p>Cheap credit from an ally is worth taking: it goes into the army and the COP factories. The recorded player accepts loans at up to 6%% without humiliating conditions (a foreign adviser or pledged monopolies).</p>`, t.Amount, t.InterestRate*100, t.DurationMonths/12))
			}
			if _, err := c.RespondToProposal(pr.ID, true); err == nil {
				r.act("Agreements tab · offers", "loan from %s, %.0f mln zł at %.1f%% for %d years → <b>Accept</b>", c.Nations[pr.Partner].Name, t.Amount, t.InterestRate*100, t.DurationMonths/12)
			}
		}
	}
	if !p.CurrencyReformed {
		if ok, _ := c.CanReformCurrency(); ok {
			r.snap("reform", "The złoty", "map", "", "#reform-box", textReform(c))
			if err := c.ReformCurrency(); err == nil {
				r.act("Economy panel (left)", "<b>Introduce the złoty</b>")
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
	for _, id := range walkResearch {
		if t := techByID[id]; t != nil && !c.Tech.Researched[id] {
			if ok, _ := c.TechStatus(t); ok {
				c.SetResearch(id)
				r.act("Research tab", "%s → <b>Research</b>", t.Name)
				return
			}
		}
	}
	for i := range Techs {
		t := &Techs[i]
		if ok, _ := c.TechStatus(t); ok && !c.Tech.Researched[t.ID] {
			c.SetResearch(t.ID)
			r.act("Research tab", "%s → <b>Research</b>", t.Name)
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
	for _, pr := range walkProjects {
		if c.Flags["walk_project_"+pr[0]+pr[1]] {
			continue
		}
		pt := projectTypeByID[pr[1]]
		if pt == nil {
			c.Flags["walk_project_"+pr[0]+pr[1]] = true
			continue
		}
		monthly := pt.Cost / float64(pt.Months)
		limit := 0.10 * c.LastBudget.Revenue
		if !p.CurrencyReformed || c.projectSpending()+monthly > limit || len(c.Projects) >= 5 {
			return
		}
		if err := c.StartProject(c.regionByName(pr[0]), pr[1]); err != nil {
			r.logf("  project %s %s: %v", pr[0], pr[1], err)
			if strings.Contains(err.Error(), "already") || strings.Contains(err.Error(), "needs") || strings.Contains(err.Error(), "cannot") {
				c.Flags["walk_project_"+pr[0]+pr[1]] = true
			}
			return
		}
		c.Flags["walk_project_"+pr[0]+pr[1]] = true
		r.act("Map → click "+pr[0], "province panel → build %s (%.0f mln zł over %d months)", pt.Name, pt.Cost, pt.Months)
	}
}

func (r *recorder) military() {
	c := r.c
	if c.Date.Before(1933, 1) {
		return
	}
	want := 4
	if len(c.Wars) > 0 {
		want = 8
	}
	units := []string{"infantry", "artillery", "armour", "fighter"}
	if c.Date.Year >= 1936 {
		units = []string{"armour", "fighter", "infantry", "anti"}
	}
	var ordered []string
	for _, u := range units {
		if len(c.Military.Queue) >= want {
			break
		}
		if c.QueueUnit(u, 1) == nil {
			ordered = append(ordered, unitTypeByID[u].Name)
		}
	}
	if len(ordered) > 0 {
		r.act("Military tab · production", "<b>+1</b> %s", strings.Join(ordered, ", <b>+1</b> "))
	}
}

// diplomacy: alliances in the West and with the neighbours, once a year.
func (r *recorder) diplomacy() {
	c := r.c
	if c.Date.Month != 1 || len(c.Wars) > 0 {
		return
	}
	for _, d := range [][2]string{{"ROU", TreatyAlliance}, {"FRA", TreatyAlliance}, {"GBR", TreatyGuarantee},
		{"SOV", TreatyNAP}, {"LVA", TreatyAlliance}, {"CZE", TreatyAlliance}} {
		if res, err := c.ProposeTreaty(d[0], d[1]); err == nil && res.Accepted {
			r.act("Diplomacy tab → "+c.Nations[d[0]].Name, "<b>Offer: %s</b> — accepted", d[1])
		}
	}
}

// war: the general staff fights; the player sets the directives.
func (r *recorder) war() {
	c := r.c
	for _, w := range c.Wars {
		posture := "defend"
		if w.Enemy == "GER" && c.aiWarBetween("GER", "FRA") != nil && c.polFront(w) > 1.1*w.EnemyFront {
			posture = "attack"
		}
		if w.Posture != posture {
			c.SetFront(w.Enemy, posture, 0)
			r.act("War tab · "+w.Name, "directive → <b>%s</b>", strings.SplitN(Postures[posture], ":", 2)[0])
		}
	}
}

// final records the end of the campaign.
func (r *recorder) final() {
	r.snap("end", "The end of the campaign", "map", "political", "#btn-report", textEnd(r.c))
}
