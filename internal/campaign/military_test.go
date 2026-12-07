package campaign

import "testing"

func TestQueueBuildsUnits(t *testing.T) {
	c := NewCampaign(3)
	before := c.Military.Units["infantry"]
	if err := c.QueueUnit("infantry", 1); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && len(c.Military.Queue) > 0; i++ {
		c.militaryTick(c.Military.Upkeep+c.militaryUpkeep()+10, 0)
	}
	if c.Military.Units["infantry"] != before+1 {
		t.Fatalf("infantry %.1f, want %.1f", c.Military.Units["infantry"], before+1)
	}
	if err := c.QueueUnit("motorised", 1); err == nil {
		t.Errorf("motorised brigades need the automotive industry")
	}
}

func TestUnderfundedArmyShrinks(t *testing.T) {
	c := NewCampaign(3)
	p0 := c.militaryPower()
	for i := 0; i < 24; i++ {
		c.militaryTick(10, 0)
	}
	if c.militaryPower() >= p0 {
		t.Fatalf("power should fall when upkeep is not paid: %.0f -> %.0f", p0, c.militaryPower())
	}
}

func TestArmsPurchaseOnCredit(t *testing.T) {
	c := NewCampaign(3)
	c.Date = Date{1931, 1}
	tanks := c.Military.Units["armour"]
	res, err := c.Propose(ProposalRequest{Partner: "FRA", Type: AgreementArms,
		Terms: Terms{Sector: "armour", Quantity: 2, InterestRate: 0.15, DurationMonths: 120}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != "accepted" {
		t.Fatalf("%s: %s", res.Outcome, res.Message)
	}
	if c.Military.Units["armour"] != tanks+2 || res.Agreement.Outstanding != 110 {
		t.Fatalf("units %.1f outstanding %.0f", c.Military.Units["armour"], res.Agreement.Outstanding)
	}
	if c.ForeignDebt() < 110 {
		t.Errorf("arms credit should count as foreign debt")
	}
}

func TestLicenceAdvancesResearch(t *testing.T) {
	c := NewCampaign(3)
	c.Date = Date{1933, 1}
	c.Player().Treasury = 1000
	res, _ := c.Propose(ProposalRequest{Partner: "SWE", Type: AgreementLicence, Terms: Terms{Sector: "anti_aircraft"}})
	if res.Outcome != "accepted" {
		t.Fatalf("%s: %s", res.Outcome, res.Message)
	}
	if c.Tech.Progress["anti_aircraft"] < 0.69*techByID["anti_aircraft"].Cost || c.Player().Treasury != 820 {
		t.Fatalf("progress %.0f treasury %.0f", c.Tech.Progress["anti_aircraft"], c.Player().Treasury)
	}
	res, _ = c.Propose(ProposalRequest{Partner: "GER", Type: AgreementLicence, Terms: Terms{Sector: "chemistry"}})
	if res.Outcome != "rejected" {
		t.Errorf("Germany at -30 should not sell licences")
	}
}
