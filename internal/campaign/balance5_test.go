package campaign

import "testing"

// An occupied power loses the arms production of its lost provinces; the
// Soviet Union, which moved its factories east, only half of it.
func TestWarEconomyLeft(t *testing.T) {
	c := NewCampaignAs(1, "GER")
	c.initProvinces(loadWorld(t))
	if got := c.warEconomyLeft("FRA"); got != 1 {
		t.Fatalf("an unoccupied France keeps everything, got %.2f", got)
	}
	paris := c.regionByName("Île-de-France")
	c.setRegionController(paris, "GER")
	fr := c.warEconomyLeft("FRA")
	if fr >= 1 || fr < 0.5 {
		t.Errorf("France without Paris: %.2f", fr)
	}
	moscow := c.regionByName("Moscow")
	c.setRegionController(moscow, "GER")
	share := c.Regions[moscow].Value
	total := 0.0
	for i, r := range c.Regions {
		if i > 0 && r.Owner == "SOV" {
			total += r.Value
		}
	}
	if want := 1 - 0.5*share/total; c.warEconomyLeft("SOV") < want-0.001 {
		t.Errorf("the Soviet Union keeps half of what it loses: %.3f, want %.3f", c.warEconomyLeft("SOV"), want)
	}
}

// Case Yellow overruns the Low Countries' home provinces, not their colonies.
func TestCaseYellowOverrunsLowCountries(t *testing.T) {
	c := NewCampaignAs(1, "GER")
	c.initProvinces(loadWorld(t))
	c.Flags[FlagNazi] = true
	c.westOffensive(true)
	for _, n := range []string{"Belgium", "Netherlands", "Luxembourg"} {
		if r := c.regionByName(n); c.regionController(r) != "GER" {
			t.Errorf("%s should be overrun, held by %s", n, c.regionController(r))
		}
	}
	if r := c.regionByName("Belgian Congo"); c.regionController(r) != "BEL" {
		t.Error("the Congo stays Belgian")
	}
	if !c.landNeighbours("GER", "FRA") {
		t.Error("Germany should now border France")
	}
}

// The phoney war: a quiet western front in its first months.
func TestPhoneyWar(t *testing.T) {
	if !phoneyWar(&AIWar{Months: 2, Progress: 3}) {
		t.Error("two quiet months are a phoney war")
	}
	if phoneyWar(&AIWar{Months: 2, Progress: 25}) || phoneyWar(&AIWar{Months: 10}) {
		t.Error("a moving front or a long war is not")
	}
}
