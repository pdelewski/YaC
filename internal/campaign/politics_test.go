package campaign

import "testing"

func TestPassivePoliticsStable(t *testing.T) {
	c := NewCampaign(1)
	c.initProvinces(loadWorld(t))
	falls, elections := 0, 0
	for c.Date.Before(1930, 1) {
		for len(c.PendingEvents) > 0 {
			if err := c.ResolveEvent(c.PendingEvents[0].ID, 0); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range c.Log {
		switch {
		case l.Text == "The government has fallen.":
			falls++
		case len(l.Text) > 20 && l.Text[:21] == "Parliamentary electio":
			elections++
		}
	}
	if falls > 1 {
		t.Errorf("%d government falls in a passive game", falls)
	}
	if elections < 2 {
		t.Errorf("%d regular elections, want ≥ 2", elections)
	}
	if c.Politics.Unrest <= 0 {
		t.Errorf("expected some unrest in Volhynia and Eastern Galicia")
	}
	for _, a := range c.Agreements {
		if a.Status == StatusDefaulted {
			t.Errorf("passive game defaulted on %s", a.Name)
		}
	}
}

func TestCoalitionDemandsBringGovernmentDown(t *testing.T) {
	c := NewCampaign(1)
	c.Politics.Government = []string{"peasant"}
	if err := c.SetPolicy("land_reform", "none"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		c.politicsTick()
	}
	if len(c.Politics.Government) != 0 {
		t.Fatalf("government %v should have fallen", c.Politics.Government)
	}
}

func TestElectionAsksForCoalition(t *testing.T) {
	c := NewCampaign(1)
	c.Date = c.Politics.NextElection
	c.politicsTick()
	if len(c.PendingEvents) != 1 || c.PendingEvents[0].ID != "coalition" {
		t.Fatalf("pending = %+v", c.PendingEvents)
	}
	opt := c.Politics.Options[len(c.Politics.Options)-1]
	if err := c.ResolveEvent("coalition", len(c.Politics.Options)-1); err != nil {
		t.Fatal(err)
	}
	if len(c.Politics.Government) != len(opt) {
		t.Fatalf("government %v, want %v", c.Politics.Government, opt)
	}
	total := 0.0
	for _, p := range opt {
		total += c.Politics.Seats[p]
	}
	if total <= 0.5 {
		t.Fatalf("coalition %v has only %.2f of seats", opt, total)
	}
}

func TestRegimeChanges(t *testing.T) {
	c := NewCampaign(1)
	c.Politics.ArmyLoyalty = 40
	if err := c.PoliticalAction("rule_by_decree"); err == nil {
		t.Fatal("decree without the army should fail")
	}
	c.Politics.ArmyLoyalty = 80
	fra := c.Nations["FRA"].Relations
	if err := c.PoliticalAction("rule_by_decree"); err != nil {
		t.Fatal(err)
	}
	if c.Politics.Regime != RegimeDictatorship || c.Politics.Policies["press"] != "censored" {
		t.Fatalf("regime %s press %s", c.Politics.Regime, c.Politics.Policies["press"])
	}
	if c.Nations["FRA"].Relations >= fra {
		t.Error("France should dislike a dictatorship")
	}
	if err := c.SetPolicy("press", "free"); err == nil {
		t.Error("a dictatorship cannot free the press")
	}
	c.Date = Date{1950, 1}
	c.politicsTick()
	if len(c.PendingEvents) != 0 {
		t.Error("no elections under a dictatorship")
	}
	if err := c.PoliticalAction("restore_democracy"); err != nil {
		t.Fatal(err)
	}
	if c.Politics.Regime != RegimeDemocracy {
		t.Fatal("democracy not restored")
	}
}

func TestAutonomyRaisesLoyalty(t *testing.T) {
	run := func(policy string) float64 {
		c := NewCampaign(1)
		c.initProvinces(loadWorld(t))
		c.Politics.Policies["minorities"] = policy
		for i := 0; i < 36; i++ {
			c.politicsTick()
		}
		for _, p := range c.Provinces {
			if p.Name == "Wołyń Voivodeship" {
				return p.Loyalty
			}
		}
		t.Fatal("no Volhynia")
		return 0
	}
	if a, b := run("assimilation"), run("autonomy"); a >= b {
		t.Fatalf("Volhynia loyalty: assimilation %.1f, autonomy %.1f", a, b)
	}
}
