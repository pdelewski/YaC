package campaign

import "testing"

// endMonth resolves events (first choice) and ends the turn.
func endMonth(t *testing.T, c *Campaign) {
	t.Helper()
	for len(c.PendingEvents) > 0 {
		if err := c.ResolveEvent(c.PendingEvents[0].ID, 1); err != nil {
			if err := c.ResolveEvent(c.PendingEvents[0].ID, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := c.EndTurn(); err != nil {
		t.Fatal(err)
	}
}

func TestFleetSailsAndFights(t *testing.T) {
	c := mapCampaign(t)
	if _, home := c.homePort(); home != "baltic_s" {
		t.Fatalf("Gdynia's waters are the South Baltic, got %q", home)
	}
	f, err := c.CreateFleet("Baltic Fleet")
	if err != nil {
		t.Fatal(err)
	}
	if f.Ships["destroyer"] != 2 {
		t.Fatalf("the fleet takes the ships in port: %v", f.Ships)
	}
	// In peace a fleet is where it is sent at once.
	if err := c.OrderFleet(f.ID, FleetMove, "north_sea", 0); err != nil {
		t.Fatal(err)
	}
	if f.Zone != "north_sea" {
		t.Fatalf("peacetime move: %s", f.Zone)
	}
	if err := c.OrderFleet(f.ID, FleetMove, "baltic_s", 0); err != nil {
		t.Fatal(err)
	}
	// War with Germany: a strong Polish fleet wins the South Baltic.
	c.Military.Units["destroyer"] = 60
	if err := c.AssignShips(f.ID, "destroyer", 58); err != nil {
		t.Fatal(err)
	}
	c.startWar("GER", true)
	navyBefore := c.navy("GER")
	c.navalMonth()
	if len(c.SeaBattles) == 0 || c.SeaControl["baltic_s"] != PlayerNation {
		t.Fatalf("a battle won in the South Baltic expected: %+v control %v", c.SeaBattles, c.SeaControl)
	}
	if c.Navies["GER"] >= navyBefore || c.Military.Units["destroyer"] >= 60 {
		t.Fatal("both sides lose ships")
	}
	if c.seaLane() == 0 && c.SeaControl["straits"] == "" {
		t.Fatal("with the South Baltic held and the straits open, imports come through Gdynia")
	}
}

func TestLandingFromTheSea(t *testing.T) {
	c := mapCampaign(t)
	c.Free = true
	c.Military.Units["destroyer"] = 80
	c.Military.Units["infantry"] += 40
	f, err := c.CreateFleet("Baltic Fleet")
	if err != nil {
		t.Fatal(err)
	}
	pom := c.regionByName("Pomeranian Voivodeship")
	a, err := c.CreateArmy("Landing Army", pom)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AssignUnits(a.ID, "infantry", 40); err != nil {
		t.Fatal(err)
	}
	if err := c.DeclareWar("SWE"); err != nil {
		t.Fatal(err)
	}
	sweden := 0
	for r, reg := range c.Regions {
		if reg.Owner == "SWE" && containsStr(reg.Zones, "baltic_s") {
			sweden = r
		}
	}
	if sweden == 0 {
		t.Fatal("Sweden has a coast on the South Baltic")
	}
	if !c.war("SWE").Distant {
		t.Fatal("no land front with Sweden")
	}
	if err := c.OrderArmy(a.ID, OrderLand, sweden, false); err != nil {
		t.Fatal(err)
	}
	_ = f
	for i := 0; i < 4 && c.regionController(sweden) != PlayerNation; i++ {
		endMonth(t, c)
	}
	if c.regionController(sweden) != PlayerNation {
		t.Fatalf("the landing in Sweden should succeed with a strong army and fleet: %s / %v", a.Report, c.SeaControl)
	}
	if a.Location != sweden {
		t.Fatal("the army is ashore")
	}
	if c.war("SWE") != nil && !c.hasPendingPeace("SWE") {
		t.Fatal("Sweden, all of it occupied, should sue for peace")
	}
	if _, ok := c.supplyNetwork()[sweden]; !ok && c.seaHeld("baltic_s") {
		t.Fatal("the beachhead is supplied over the sea")
	}
}

func TestAirdrop(t *testing.T) {
	c := mapCampaign(t)
	c.Tech.Researched["aviation"] = true
	c.Military.Units["paratroopers"] = 30
	war := c.regionByName("Warsaw Voivodeship")
	a, err := c.CreateArmy("1st Airborne", war)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AssignUnits(a.ID, "paratroopers", 30); err != nil {
		t.Fatal(err)
	}
	if len(c.airdropOptions(a)) != 0 {
		t.Fatal("no targets in peace")
	}
	c.startWar("LTU", true)
	opts := c.airdropOptions(a)
	if len(opts) == 0 {
		t.Fatal("Lithuania is within reach")
	}
	if err := c.OrderArmy(a.ID, OrderAirdrop, opts[0], false); err != nil {
		t.Fatal(err)
	}
	c.Military.Units["infantry"] += 1 // not airborne any more: the order is refused
	if err := c.AssignUnits(a.ID, "infantry", 1); err != nil {
		t.Fatal(err)
	}
	if err := c.OrderArmy(a.ID, OrderAirdrop, opts[0], false); err == nil {
		t.Fatal("only airborne brigades can be dropped")
	}
}
