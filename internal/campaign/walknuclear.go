package campaign

import (
	"fmt"
	"sort"
	"strings"
)

// The nuclear walkthrough: the recorded player's road to the atomic bomb,
// its use, and the commentary.

// bankStep explains, once, why research is left empty.
func (r *recorder) bankStep(t *Tech) {
	_, why := r.c.TechStatus(t)
	r.snap("bank", "Banking research", "research", "", "", fmt.Sprintf(`
<p>The next technology on our road is <b>%s</b>, and it cannot be started: %s.</p>
<p>Instead of spending research on something else, we leave the research empty. The points are not lost: they are <b>banked</b> (see <i>RP banked</i> at the top of this tab) and will all flow into %s and the technologies after it the moment it becomes possible. One technology completes per month, so a large bank turns into a run of discoveries.</p>`,
		t.Name, why, t.Name))
}

// uranium: enrichment needs Czechoslovak uranium ore, bought under a trade
// treaty.
func (r *recorder) uranium() {
	c := r.c
	if !r.s.nuclear || c.Tech.Researched["enrichment"] || c.hasActiveTrade("CZE") || c.controller("CZE") != "CZE" ||
		c.Date.Before(1930, 1) || (c.Date.Month != 1 && c.Date.Month != 7) || len(c.Wars) > 0 {
		return
	}
	r.snap("uranium", "Uranium from Jáchymov", "agreements", "", "", `
<p>The bomb needs uranium, and the only rich deposit in Central Europe is at Jáchymov in Czechoslovakia (Maria Skłodowska-Curie's radium came from its ore). The technology <i>Uranium Enrichment</i> can only be researched while a <b>trade treaty with Czechoslovakia</b> is in force.</p>
<p>Relations with Prague are cool — the quarrel over Cieszyn — but a trade treaty is in both countries' interest. We propose one.</p>`)
	pre := r.capture()
	res, err := c.Propose(ProposalRequest{Partner: "CZE", Type: AgreementTrade, Terms: Terms{TariffCut: 0.2, DurationMonths: 120, Conditions: []string{}}})
	if err != nil {
		r.logf("  trade CZE: %v", err)
		return
	}
	fill := map[string]string{"#p-partner": "CZE", "#p-type": "trade", "#p-tariff": "20", "#p-years": "10"}
	r.click(pre, "Agreements tab", "agreements", "", WalkClick{Target: "#propose-form", Fill: fill,
		Action: "Fill in the request: <b>Czechoslovakia</b>, trade treaty, tariffs cut by 20%, 10 years",
		Why:    "A trade treaty gives the uranium ore the bomb needs; lower tariffs also help trade on both sides."})
	r.click(pre, "Agreements tab", "agreements", "", WalkClick{Target: "#btn-propose", Fill: fill, Action: "Click <b>Propose</b>",
		Why: "If Prague refuses, we try again in six months: relations improve with time."})
	switch {
	case res.Outcome == "accepted":
		r.decided("Trade treaty with Czechoslovakia.")
	case res.Outcome == "countered" && res.Proposal != nil:
		pre2 := r.capture()
		if _, err := c.RespondToProposal(res.Proposal.ID, true); err == nil {
			r.click(pre2, "Agreements tab", "agreements", "", WalkClick{Target: fmt.Sprintf(`#offers [data-accept="%s"]`, res.Proposal.ID),
				Action: "Accept Czechoslovakia's counter-offer: click <b>Accept</b>",
				Why:    "Its terms differ a little from ours, but the uranium is what matters."})
			r.decided("Trade treaty with Czechoslovakia (its counter-offer).")
		}
	default:
		r.decided("Proposed a trade treaty to Czechoslovakia: refused.")
	}
}

// bombs: bombers to carry the bomb, and more bombs.
func (r *recorder) bombs() {
	c := r.c
	if !r.s.nuclear {
		return
	}
	queued := 0.0
	for _, o := range c.Military.Queue {
		if o.Unit == "bomber" {
			queued++
		}
	}
	if c.Tech.Researched["aviation"] && c.Military.Units["bomber"]+queued < 2 {
		pre := r.capture()
		if c.QueueUnit("bomber", 1) == nil {
			r.click(pre, "Military tab", "military", "", WalkClick{Target: `#tab-military [data-build="bomber"][data-n="1"]`,
				Action: "Click <b>+1</b> next to <b>Bomber squadron</b>",
				Why:    "An atomic bomb is useless without an aircraft to carry it: we keep two bomber squadrons ready."})
			r.decided("Order a bomber squadron.")
		}
	}
	p := c.Player()
	if c.Tech.Researched["nuclear_weapon"] && c.Military.NukeBuild == 0 && c.Military.Nukes < 3 && p.Treasury >= nukeCost {
		pre := r.capture()
		if c.BuildNuke() == nil {
			r.click(pre, "Military tab", "military", "", WalkClick{Target: "#btn-nuke-build", Action: "Click <b>Build an atomic bomb</b>",
				Why: fmt.Sprintf("We have %d bomb(s). One bomb deters; two end a war. %d mln zł from the treasury, ready in %d months.",
					c.Military.Nukes, nukeCost, nukeMonths)})
			r.decided("Build an atomic bomb.")
		}
	}
}

// strike: the nuclear player uses the bomb, one a month: first on the
// enemy's main army, then on its capital.
func (r *recorder) strike() {
	c := r.c
	if !r.s.nuclear || r.done["strike "+c.Date.String()] {
		return
	}
	if ok, _ := c.nuclearReady(); !ok {
		return
	}
	wars := append([]*War(nil), c.Wars...)
	sort.SliceStable(wars, func(i, j int) bool { return wars[i].Enemy == "GER" && wars[j].Enemy != "GER" })
	for _, w := range wars {
		targets := c.nukeTargets(w)
		var target *NukeTarget
		// The first bomb is a demonstration on an army; after that the
		// recorded player knows an army is not enough and goes for the
		// capital.
		demonstration := w.Nuked == 0 && !c.Flags[FlagPolishNuclearUse]
		for i, t := range targets {
			switch {
			case demonstration && t.Kind == "army" && (target == nil || t.Strength > target.Strength):
				target = &targets[i]
			case !demonstration && t.Kind == "capital":
				target = &targets[i]
			}
		}
		if target == nil {
			continue
		}
		e := c.Nations[w.Enemy]
		if demonstration {
			r.snapAt(WalkStep{ID: "strike-" + w.Enemy, Title: "The decision", Tab: "war", Text: fmt.Sprintf(`
<p>%s</p>
<p>Poland has %d atomic bomb(s). The War tab now offers an <b>atomic strike</b> on every front: on an enemy army concentration, or on the enemy capital. Two bombs, or one on the capital, break the enemy's will to fight.</p>
<p>The price is not only moral. Every nation — friend or foe — will turn against Poland; Britain and America most of all. And an enemy that has bombs of its own would answer in kind: %s.</p>
<p>The recorded player strikes the largest concentration of %s on the front, in %s, hoping that a demonstration on soldiers will be enough.</p>`,
				r.warText(""), c.Military.Nukes, map[bool]string{true: e.Name + " has them", false: e.Name + " has none yet"}[c.nuclearPower(w.Enemy)],
				e.Name, target.Name)})
		} else if w.Nuked > 0 {
			r.snapAt(WalkStep{ID: "strike-capital-" + w.Enemy, Title: "The second bomb", Tab: "war", Text: fmt.Sprintf(`
<p>One bomb was not enough: %s fights on. The recorded player now targets the capital, %s.</p>
<p>This is the step history never took in Europe. The game models it simply: the capital's government collapses and the enemy surrenders; the dead are counted in hundreds of thousands.</p>`,
				e.Name, target.Name)})
		} else {
			r.snapAt(WalkStep{ID: "strike-capital-" + w.Enemy, Title: "The last bomb", Tab: "war", Text: fmt.Sprintf(`
<p>%s still fights. Germany showed that a bomb on an army does not end a war — a bomb on the capital does. The recorded player has %d bomb(s) left and targets %s directly.</p>
<p>Look at the target list in the War tab: armies on the front, and the capital far behind it. A bomber squadron can reach it.</p>`,
				e.Name, c.Military.Nukes, target.Name)})
		}
		sel := fmt.Sprintf(`#tab-war [data-nuke-target="%s"]`, w.Enemy)
		fill := map[string]string{sel: fmt.Sprint(target.Region)}
		what := "Army in " + target.Name
		if target.Kind == "capital" {
			what = "Capital: " + target.Name
		}
		pre := r.capture()
		if err := c.NuclearStrike(w.Enemy, target.Region); err != nil {
			r.logf("  strike: %v", err)
			continue
		}
		r.done["strike "+c.Date.String()] = true
		r.click(pre, "War tab · "+w.Name, "war", "", WalkClick{Target: sel, Fill: fill, Action: "Choose the target <b>" + what + "</b>",
			Why: map[bool]string{true: "The enemy's main army: the bomb should break the offensive without touching a city.",
				false: "The capital: the government itself."}[target.Kind == "army"]})
		r.click(pre, "War tab · "+w.Name, "war", "", WalkClick{Target: fmt.Sprintf(`#tab-war [data-nuke="%s"]`, w.Enemy), Fill: fill,
			Action: "Click <b>Drop the bomb</b> and confirm", Why: "There is no undo."})
		r.decided("Atomic strike on %s.", what)
		if c.AtWar(w.Enemy) {
			r.snapAt(WalkStep{ID: "after-strike-" + w.Enemy, Title: "After the flash", Tab: "world", Text: fmt.Sprintf(`
<p>The bomb has destroyed most of the forces of %s in %s; the monthly report on the right tells it in a few lines. The War tab shows the front without it.</p>
<p>Look at the <b>Relations</b> column in this tab: every government has turned against Poland. %s has not surrendered — yet.</p>`, e.Name, target.Name, e.Name)})
		} else {
			r.snapAt(WalkStep{ID: "surrender-" + w.Enemy, Title: "Surrender", Tab: "map", MapMode: "political", View: "home", Text: fmt.Sprintf(`
<p>%s surrenders unconditionally. Poland takes the borderlands; every war %s was fighting ends with it. The ☢ marks on the map are the places that will carry the memory.</p>
<p>The war is won — and Poland is now the state that used the bomb. The rest of this walkthrough shows what that costs in the years after.</p>`, e.Name, e.Name)})
		}
		return // one bomb a month
	}
}

// nuclearSteps are the highlights of the nuclear walkthrough.
func (r *recorder) nuclearSteps() {
	c := r.c
	d := c.Date
	switch {
	case d.Year == 1924 && d.Month == 1:
		r.snapAt(WalkStep{ID: "science", Title: "Science first", Tab: "research", Text: fmt.Sprintf(`
<p>This Poland spends 18%% of its budget on science — three times the usual share — and takes it out of administration. Research points: %.0f a month.</p>
<p>The road to the bomb: <b>University Reform → Modern Physics → Radiochemistry</b> (Maria Skłodowska-Curie's science), <b>Chemistry</b> and <b>Electronics</b> on the side, then <b>Nuclear Fission</b> — which science only discovers in December 1938 — then <b>Uranium Enrichment</b> and a <b>Nuclear Reactor</b>, and finally the <b>Nuclear Weapon</b>: 23,500 research points after 1938.</p>`, c.Tech.LastPoints)})
	case c.Tech.Researched["fission"] && !r.done["fission-done"]:
		r.snapAt(WalkStep{ID: "fission-done", Title: "The bank opens", Tab: "research", Text: fmt.Sprintf(`
<p>Fission is known — and the banked research flows into it at once. Banked now: %.0f research points. Enrichment, the reactor and the weapon follow, one a month, as long as the bank lasts.</p>`, c.Tech.Pool)})
	case c.Tech.Researched["nuclear_weapon"] && !r.done["bomb"]:
		r.snapAt(WalkStep{ID: "bomb", Title: "The Polish bomb", Tab: "military", Focus: ".card.nuke", Text: fmt.Sprintf(`
<p>%s: Poland has an atomic bomb — years before anyone else. The Military tab now has an <b>Atomic bombs</b> section: bombs ready, bombers to carry them, and a button to build more (300 mln zł from the treasury, six months).</p>
<p>The bomb is first of all a deterrent. In the Diplomacy tab, Poland's <i>deterrence</i> is multiplied: nobody invades a nuclear power lightly.</p>`, d)})
		r.done["deterrence-at"] = true
		r.bombDate = d.String()
	case c.Flags[FlagPolishNuclearUse] && len(c.Wars) == 0 && d.Month == 1 && !r.done["aftermath"]:
		var rows []string
		for _, id := range []string{"FRA", "GBR", "USA", "ITA", "ROU", "SOV", "GER"} {
			if n := c.Nations[id]; n != nil {
				rows = append(rows, fmt.Sprintf("%s %.0f", n.Name, n.Relations))
			}
		}
		r.snapAt(WalkStep{ID: "aftermath", Title: "The world after the bomb", Tab: "world", Text: fmt.Sprintf(`
<p>Half a year after the war: Poland is larger, richer and feared. Its relations with the world tell the other half of the story: %s.</p>
<p>No one will lend to Poland cheaply for years. The bombs it keeps building make it safe from invasion — and lonely.</p>`, strings.Join(rows, " · "))})
	case r.done["deterrence-at"] && !r.done["deterrence"] && c.Military.Nukes+c.Military.NukeBuild > 0 && d.Month == 1:
		r.snapAt(WalkStep{ID: "deterrence", Title: "Deterrence", Tab: "world", Text: `
<p>Look at the <b>Threats</b> table: Poland's deterrence has grown several times since the bomb. Germany and the USSR still covet Polish land, but a war against a nuclear Poland no longer adds up.</p>
<p>War can still come — through an alliance. Poland is bound to France.</p>`})
	}
}

// textEndNuclear closes the nuclear walkthrough.
func textEndNuclear(c *Campaign, bombDate string) string {
	p := c.Player()
	reason := c.GameOverReason
	if reason == "" {
		reason = fmt.Sprintf("January %d: the walkthrough ends.", c.Date.Year)
	}
	hostile := 0
	for id, n := range c.Nations {
		if id != PlayerNation && c.controller(id) == id && n.Relations < -20 {
			hostile++
		}
	}
	return fmt.Sprintf(`
<p>%s</p>
<p>The nuclear road: science first, uranium from Czechoslovakia, a bomb in %s — and, when war came, the decision to use it. Poland's GDP is %s mln zł, stability %.0f; %d nations are hostile to it.</p>
<p>Other choices on this road: keep the bomb as a deterrent and never use it; strike only an army; or build it and stay out of the war altogether. Press <b>Report</b> for the score and the goals, or <b>New</b> to play your own campaign.</p>`,
		reason, bombDate, fmtNum(p.GDP), p.Stability, hostile)
}
