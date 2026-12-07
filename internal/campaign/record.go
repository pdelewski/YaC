package campaign

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"civilization/internal/worldmap"
)

// The walkthrough is one campaign played by a scripted, careful player and
// recorded as a series of snapshots with a commentary. RecordWalkthrough
// plays it; the API loads the snapshots step by step.

// WalkthroughSeed is the seed of the recorded campaign.
const WalkthroughSeed = 7

// recorder plays the walkthrough campaign.
type recorder struct {
	c     *Campaign
	dir   string
	steps []WalkStep
	story io.Writer
	seen  int
	done  map[string]bool
}

// RecordWalkthrough plays the walkthrough campaign and writes its snapshots
// and steps.json to dir. The story (log) goes to story.
func RecordWalkthrough(m *worldmap.Map, dir string, story io.Writer) error {
	c := NewCampaign(WalkthroughSeed)
	c.initProvinces(m)
	r := &recorder{c: c, dir: dir, story: story, done: map[string]bool{}}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "step-*.json.gz"))
	for _, f := range old {
		os.Remove(f)
	}
	for !c.GameOver && c.Date.Before(1946, 1) {
		if err := r.month(); err != nil {
			return err
		}
	}
	r.final()
	data, err := json.MarshalIndent(r.steps, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "steps.json"), data, 0o644)
}

// snap records the current state as a step.
func (r *recorder) snap(id, title, tab, mapMode, focus, text string) {
	r.snapAt(WalkStep{ID: id, Title: title, Tab: tab, MapMode: mapMode, Focus: focus, Text: text})
}

// snapAt records the current state as the given step.
func (r *recorder) snapAt(st WalkStep) {
	id := st.ID
	if r.done[id] {
		return
	}
	r.done[id] = true
	n := len(r.steps) + 1
	data, err := json.Marshal(r.c)
	if err != nil {
		panic(err)
	}
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	w.Write(data)
	w.Close()
	file := fmt.Sprintf("step-%02d.json.gz", n)
	if err := os.WriteFile(filepath.Join(r.dir, file), z.Bytes(), 0o644); err != nil {
		panic(err)
	}
	st.N, st.Date, st.File = n, r.c.Date.String(), file
	st.Text = strings.TrimSpace(st.Text)
	r.steps = append(r.steps, st)
	fmt.Fprintf(r.story, "\n=== STEP %d %s (%s) ===\n", n, id, r.c.Date)
}

func (r *recorder) logf(format string, a ...interface{}) {
	fmt.Fprintf(r.story, format+"\n", a...)
}

// month plays one month: decisions, then the end of the turn.
func (r *recorder) month() error {
	c := r.c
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
		r.logf("  EVENT %s -> %s", pe.ID, pe.Choices[ch].Label)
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
	if err := c.SetBudget(b); err != nil {
		r.logf("  budget: %v", err)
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
				r.logf("  POLICY %s = %s", k, v)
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
				r.logf("  LOAN from %s accepted", partner)
				break
			}
			if err == nil && res.Outcome == "countered" && res.Proposal != nil && res.Proposal.Terms.InterestRate <= 0.10 {
				if _, err := c.RespondToProposal(res.Proposal.ID, true); err == nil {
					c.Flags["walk_loan"] = true
					r.logf("  LOAN from %s accepted on counter-offer", partner)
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
				r.logf("  ACCEPT loan %.0f from %s at %.1f%%", t.Amount, pr.Partner, t.InterestRate*100)
			}
		}
	}
	if !p.CurrencyReformed {
		if ok, _ := c.CanReformCurrency(); ok {
			r.snap("reform", "The złoty", "map", "", "#reform-box", textReform(c))
			if err := c.ReformCurrency(); err == nil {
				r.logf("  CURRENCY REFORM")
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
				return
			}
		}
	}
	for i := range Techs {
		t := &Techs[i]
		if ok, _ := c.TechStatus(t); ok && !c.Tech.Researched[t.ID] {
			c.SetResearch(t.ID)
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
		r.logf("  BUILD %s in %s", pr[1], pr[0])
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
	for _, u := range units {
		if len(c.Military.Queue) >= want {
			return
		}
		c.QueueUnit(u, 1)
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
			r.logf("  TREATY %s with %s", d[1], d[0])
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
		}
	}
}

// final records the end of the campaign.
func (r *recorder) final() {
	r.snap("end", "The end of the campaign", "map", "political", "#btn-report", textEnd(r.c))
}

// sortedNames lists map keys in order (for stable commentary).
func sortedNames(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var _ = math.Max
