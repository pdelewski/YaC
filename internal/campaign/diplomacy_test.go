package campaign

import "testing"

func playTo(t *testing.T, c *Campaign, year, month int, choices map[string]int) {
	t.Helper()
	for c.Date.Before(year, month) {
		for len(c.PendingEvents) > 0 {
			pe := c.PendingEvents[0]
			if err := c.ResolveEvent(pe.ID, choices[pe.ID]); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInitialTreaties(t *testing.T) {
	c := NewCampaign(1)
	if !c.allied(PlayerNation, "FRA") || c.treaty(PlayerNation, "ROU", TreatyAlliance).Against != "SOV" {
		t.Fatal("expected the French and the (anti-Soviet) Romanian alliances")
	}
	if c.Alignment() != "French alliance system" {
		t.Fatalf("alignment %q", c.Alignment())
	}
}

func TestHistoricalPathGermanyPreparesWar(t *testing.T) {
	c := NewCampaign(1)
	playTo(t, c, 1939, 9, map[string]int{"danzig_demands": 1, "hitler": 2})
	if c.Control["AUT"] != "GER" || c.Control["CZE"] != "GER" {
		t.Errorf("control = %v, want Austria and Czechoslovakia under Germany", c.Control)
	}
	if !c.Flags[FlagPartitionPact] {
		t.Error("expected the Molotov–Ribbentrop pact")
	}
	if c.Tension["GER"] < 70 && !c.AtWar("GER") && !c.GameOver {
		t.Errorf("German war preparations %.0f, want war or ≥ 70 by September 1939", c.Tension["GER"])
	}
	if c.treaty("GBR", PlayerNation, TreatyGuarantee) == nil {
		t.Error("expected the British guarantee")
	}
}

func TestGermanAlignmentPath(t *testing.T) {
	c := NewCampaign(1)
	playTo(t, c, 1939, 9, map[string]int{"danzig_demands": 0, "hitler": 1})
	if c.Alignment() != "German bloc" {
		t.Fatalf("alignment %q", c.Alignment())
	}
	if c.allied(PlayerNation, "FRA") {
		t.Error("France should have left the alliance")
	}
	if c.Hostility("GER") != 0 || c.Tension["GER"] > 0 {
		t.Errorf("Germany hostility %.0f tension %.0f", c.Hostility("GER"), c.Tension["GER"])
	}
	if c.Flags[FlagPartitionPact] {
		t.Error("no Molotov–Ribbentrop pact when Poland sides with Germany")
	}
}

func TestStrongDeterrenceStopsWar(t *testing.T) {
	c := NewCampaign(1)
	playTo(t, c, 1938, 9, map[string]int{"danzig_demands": 1, "hitler": 2})
	c.Tech.Researched["nuclear_weapon"] = true
	playTo(t, c, 1940, 1, map[string]int{"danzig_demands": 1})
	if c.Tension["GER"] > 0 {
		t.Errorf("Germany prepares for war against a nuclear Poland: tension %.0f", c.Tension["GER"])
	}
}

func TestTreatyProposalsAndCancel(t *testing.T) {
	c := NewCampaign(1)
	res, err := c.ProposeTreaty("LTU", TreatyAlliance)
	if err != nil || res.Accepted {
		t.Fatalf("Lithuania should refuse: %+v %v", res, err)
	}
	if err := c.DiplomaticAction("wilno_compromise", ""); err != nil {
		t.Fatal(err)
	}
	if c.Nations["LTU"].Relations < -15 {
		t.Fatalf("Lithuanian relations %.0f after the compromise", c.Nations["LTU"].Relations)
	}
	res, _ = c.ProposeTreaty("LVA", TreatyNAP)
	if !res.Accepted {
		t.Fatalf("Latvia should sign a pact: %s", res.Message)
	}
	tr := c.treaty(PlayerNation, "LVA", TreatyNAP)
	rel := c.Nations["LVA"].Relations
	if err := c.CancelTreaty(tr.ID); err != nil {
		t.Fatal(err)
	}
	if c.treaty(PlayerNation, "LVA", TreatyNAP) != nil || c.Nations["LVA"].Relations >= rel {
		t.Error("cancelling should remove the treaty and hurt relations")
	}
	// Germany will not ally while Poland is allied with France.
	c.Nations["GER"].Relations = 90
	res, _ = c.ProposeTreaty("GER", TreatyAlliance)
	if res.Accepted {
		t.Error("Germany should refuse while the French alliance stands")
	}
}

func TestIntermarium(t *testing.T) {
	c := NewCampaign(1)
	for _, id := range []string{"ROU", "LVA", "HUN"} {
		c.Nations[id].Relations = 90
		res, err := c.ProposeTreaty(id, TreatyAlliance)
		if err != nil || !res.Accepted {
			t.Fatalf("%s: %+v %v", id, res, err)
		}
	}
	if c.Alignment() != "Intermarium" {
		t.Fatalf("alignment %q", c.Alignment())
	}
	if c.IntermariumStrength() <= c.Player().MilitaryStock {
		t.Error("bloc strength should include allies")
	}
}
