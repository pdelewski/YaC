package campaign

import (
	"encoding/json"
	"math"
	"testing"
)

// play runs the campaign for the given months, picking choice 0 in every event.
func play(t *testing.T, c *Campaign, months int, each func(c *Campaign)) {
	t.Helper()
	for i := 0; i < months; i++ {
		for len(c.PendingEvents) > 0 {
			if err := c.ResolveEvent(c.PendingEvents[0].ID, 0); err != nil {
				t.Fatalf("resolve %s: %v", c.PendingEvents[0].ID, err)
			}
		}
		if each != nil {
			each(c)
		}
		if err := c.EndTurn(); err != nil {
			t.Fatalf("end turn: %v", err)
		}
	}
}

func checkSane(t *testing.T, c *Campaign) {
	t.Helper()
	p := c.Player()
	for name, v := range map[string]float64{
		"gdp": p.GDP, "capital": p.Capital, "treasury": p.Treasury, "inflation": p.Inflation,
		"stability": p.Stability, "human capital": p.HumanCapital, "military": p.MilitaryStock,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("%s is %v at %s", name, v, c.Date)
		}
	}
	if p.GDP <= 0 || p.Stability < 0 || p.Stability > 100 {
		t.Fatalf("implausible state at %s: gdp=%.0f stability=%.1f", c.Date, p.GDP, p.Stability)
	}
}

func TestPassiveRunStaysPlausible(t *testing.T) {
	c := NewCampaign(42)
	play(t, c, 12*18+8, func(c *Campaign) { checkSane(t, c) })
	p := c.Player()
	for _, h := range c.History {
		if len(h.Date) > 3 && h.Date[:3] == "Jan" {
			t.Logf("%s GDP %6.0f pc %4.0f debt %5.0f treas %6.0f infl %5.1f%% stab %3.0f mil %6.0f GER %7.0f",
				h.Date, h.GDP, h.GDPPerCap, h.Debt, h.Treasury, h.Inflation*100, h.Stability, h.Military, h.GermanMil)
		}
	}
	if c.Date != (Date{1939, 9}) {
		t.Fatalf("date = %v", c.Date)
	}
	// Passive play: the economy should neither collapse nor boom unrealistically.
	if p.GDP < 10000 || p.GDP > 40000 {
		t.Errorf("GDP in 1940 = %.0f, outside plausible range", p.GDP)
	}
}

func TestReformistRunGrows(t *testing.T) {
	c := NewCampaign(42)
	passive := NewCampaign(42)
	play(t, passive, 12*18+8, nil)

	// Balance the budget, reform the currency as soon as possible, invest.
	play(t, c, 12*18+8, func(c *Campaign) {
		p := c.Player()
		if c.Turn == 0 {
			// A stabilisation loan provides the reserve for a currency reform.
			res, err := c.Propose(ProposalRequest{Partner: "USA", Type: AgreementLoan,
				Terms: Terms{Amount: 400, InterestRate: 0.08, DurationMonths: 240, GraceMonths: 24}})
			if err != nil {
				t.Fatal(err)
			}
			if res.Outcome == "countered" {
				if _, err := c.RespondToProposal(res.Proposal.ID, true); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("stabilisation loan: %s %s", res.Outcome, res.Message)
			c.SetBudget(Budget{TaxRate: 0.12, SpendingRatio: 0.95, Shares: BudgetShares{
				Military: 0.25, Industry: 0.20, Infrastructure: 0.15, Education: 0.12, Science: 0.06, Administration: 0.22}})
		}
		if ok, _ := c.CanReformCurrency(); ok {
			if err := c.ReformCurrency(); err != nil {
				t.Fatal(err)
			}
		}
		if p.CurrencyReformed && p.Budget.SpendingRatio < 1 {
			b := p.Budget
			b.SpendingRatio = 1.0
			c.SetBudget(b)
		}
		if c.Tech.Current == "" {
			for i := range Techs {
				if ok, _ := c.TechStatus(&Techs[i]); ok {
					c.SetResearch(Techs[i].ID)
					break
				}
			}
		}
	})
	if !c.Player().CurrencyReformed {
		t.Errorf("currency never reformed")
	}
	if c.Player().GDP <= passive.Player().GDP {
		t.Errorf("reformist GDP %.0f should beat passive %.0f", c.Player().GDP, passive.Player().GDP)
	}
	t.Logf("reformist 1940: GDP %.0f (passive %.0f), techs %d, inflation %.1f%%, reformed %v, debt %.0f, rating %s",
		c.Player().GDP, passive.Player().GDP, len(c.Tech.Researched), c.Player().Inflation*100,
		c.Flags[FlagCurrencyReform], c.ForeignDebt(), c.Player().Rating)
}

func TestAnnuityRepaysLoan(t *testing.T) {
	p, r, n := 1000.0, 0.06/12, 120
	pay := annuity(p, r, n)
	bal := p
	for i := 0; i < n; i++ {
		bal = bal*(1+r) - pay
	}
	if math.Abs(bal) > 1e-6 {
		t.Fatalf("balance after term = %v", bal)
	}
}

func TestLoanIsFullyRepaid(t *testing.T) {
	c := NewCampaign(1)
	c.Agreements = nil
	c.Player().Treasury = 10000
	a := c.sign("GBR", AgreementLoan, Terms{Amount: 120, InterestRate: 0.06, DurationMonths: 24, GraceMonths: 6})
	for i := 0; i < 24; i++ {
		c.processAgreements()
	}
	if a.Status != StatusCompleted || a.Outstanding != 0 {
		t.Fatalf("loan status %s outstanding %.2f", a.Status, a.Outstanding)
	}
}

func TestMissedPaymentsLeadToDefault(t *testing.T) {
	c := NewCampaign(1)
	c.Agreements = nil
	a := c.sign("GBR", AgreementLoan, Terms{Amount: 100, InterestRate: 0.06, DurationMonths: 24})
	relBefore := c.Nations["GBR"].Relations
	c.Player().Inflation = 6 // hyperinflation: no one sells hard currency for złoty
	for i := 0; i < 3; i++ {
		c.Player().Treasury = 0
		c.processAgreements()
	}
	if a.Status != StatusDefaulted {
		t.Fatalf("status = %s, want defaulted", a.Status)
	}
	if c.Player().Rating != "D" {
		t.Errorf("rating = %s, want D", c.Player().Rating)
	}
	if c.Nations["GBR"].Relations >= relBefore {
		t.Errorf("relations should drop after default")
	}
	// Nobody lends to a defaulter without collateral.
	res, err := c.Propose(ProposalRequest{Partner: "USA", Type: AgreementLoan,
		Terms: Terms{Amount: 100, InterestRate: 0.2, DurationMonths: 120}})
	if err != nil || res.Outcome != "rejected" {
		t.Fatalf("expected rejection, got %+v %v", res, err)
	}
}

func TestCollateralPreventsDefault(t *testing.T) {
	c := NewCampaign(1)
	c.Agreements = nil
	a := c.sign("GBR", AgreementLoan, Terms{Amount: 100, InterestRate: 0.06, DurationMonths: 24,
		Conditions: []string{CondCollateral}})
	for i := 0; i < 5; i++ {
		c.Player().Treasury = 0
		c.processAgreements()
	}
	if a.Status != StatusActive {
		t.Fatalf("collateralised loan should not default, status %s", a.Status)
	}
}

func TestNegotiationCounterAndAccept(t *testing.T) {
	c := NewCampaign(7)
	// A low rate gets a counter-offer with the required rate (and France's condition for a large loan).
	res, err := c.Propose(ProposalRequest{Partner: "FRA", Type: AgreementLoan,
		Terms: Terms{Amount: 200, InterestRate: 0.06, DurationMonths: 120, GraceMonths: 12}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "countered" {
		t.Fatalf("outcome %s: %s", res.Outcome, res.Message)
	}
	pr := res.Proposal
	if !pr.Terms.has(CondArmsPurchase) {
		t.Errorf("France should ask for arms purchases on a large loan: %+v", pr.Terms)
	}
	if pr.Terms.InterestRate <= 0.06 {
		t.Errorf("counter rate %.4f should exceed offered", pr.Terms.InterestRate)
	}
	treasury := c.Player().Treasury
	a, err := c.RespondToProposal(pr.ID, true)
	if err != nil || a == nil {
		t.Fatalf("accept: %v", err)
	}
	if c.Player().Treasury != treasury+a.Terms.Amount {
		t.Errorf("treasury not credited")
	}
	// Proposing the counter-offer's terms directly is accepted.
	res, _ = c.Propose(ProposalRequest{Partner: "GBR", Type: AgreementLoan,
		Terms: Terms{Amount: 50, InterestRate: 0.25, DurationMonths: 120}})
	if res.Outcome != "accepted" {
		t.Errorf("generous offer should be accepted: %s", res.Message)
	}
}

func TestNegotiationLimitPerTurn(t *testing.T) {
	c := NewCampaign(7)
	req := ProposalRequest{Partner: "USA", Type: AgreementLoan, Terms: Terms{Amount: 50, InterestRate: 0.01, DurationMonths: 120}}
	for i := 0; i < maxNegotiationsPerTurn; i++ {
		c.Propose(req)
	}
	res, _ := c.Propose(req)
	if res.Outcome != "rejected" || c.Negotiations["USA"] != maxNegotiationsPerTurn {
		t.Fatalf("expected the delegation to refuse further talks, got %s", res.Outcome)
	}
}

func TestGermanyLinksTradeToDanzig(t *testing.T) {
	c := NewCampaign(7)
	res, _ := c.Propose(ProposalRequest{Partner: "GER", Type: AgreementTrade, Terms: Terms{TariffCut: 0.2, DurationMonths: 60}})
	if res.Outcome != "rejected" {
		t.Fatalf("Germany at -30 should refuse a trade treaty: %+v", res)
	}
	c.Nations["GER"].Relations = 0
	res, _ = c.Propose(ProposalRequest{Partner: "GER", Type: AgreementTrade, Terms: Terms{TariffCut: 0.2, DurationMonths: 60}})
	if res.Outcome != "countered" || !res.Proposal.Terms.has(CondPoliticalDanzig) {
		t.Fatalf("Germany should demand Danzig concessions: %+v", res)
	}
}

func TestCustomsWarEndsWithTreaty(t *testing.T) {
	c := NewCampaign(7)
	play(t, c, (1925-1921)*12+6, nil) // through June 1925
	if !c.Flags[FlagCustomsWar] {
		t.Fatalf("customs war should start in June 1925 without a treaty")
	}
	c.Nations["GER"].Relations = 30
	res, _ := c.Propose(ProposalRequest{Partner: "GER", Type: AgreementTrade, Terms: Terms{TariffCut: 0.2, DurationMonths: 60}})
	if res.Outcome != "accepted" || c.Flags[FlagCustomsWar] {
		t.Fatalf("treaty should end the customs war: %+v", res)
	}
}

func TestFissionIsGated(t *testing.T) {
	c := NewCampaign(7)
	for _, id := range []string{"university_reform", "modern_physics", "radiochemistry"} {
		c.Tech.Researched[id] = true
	}
	if err := c.SetResearch("fission"); err == nil {
		t.Fatalf("fission should not be researchable in 1921")
	}
	c.Date = Date{1938, 12}
	if err := c.SetResearch("fission"); err != nil {
		t.Fatalf("fission should be available in Dec 1938: %v", err)
	}
	c.Tech.Researched["fission"] = true
	c.Tech.Researched["chemistry"] = true
	if err := c.SetResearch("enrichment"); err == nil {
		t.Fatalf("enrichment needs uranium from Czechoslovakia")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	c := NewCampaign(99)
	play(t, c, 30, nil)
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var d Campaign
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	d.Negotiations = map[string]int{}
	// Both copies must evolve identically (deterministic simulation).
	play(t, c, 24, nil)
	play(t, &d, 24, nil)
	if math.Abs(c.Player().GDP-d.Player().GDP) > 1e-6 || len(c.Agreements) != len(d.Agreements) {
		t.Fatalf("diverged after load: %.3f vs %.3f", c.Player().GDP, d.Player().GDP)
	}
}
