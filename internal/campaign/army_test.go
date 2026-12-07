package campaign

import (
	"encoding/json"
	"math"
	"testing"
)

func TestArmiesStart(t *testing.T) {
	c := mapCampaign(t)
	if len(c.Armies) != 3 {
		t.Fatalf("%d armies", len(c.Armies))
	}
	for _, a := range c.Armies {
		if c.regionController(a.Location) != PlayerNation || !a.Auto {
			t.Errorf("%s at %d auto=%v", a.Name, a.Location, a.Auto)
		}
	}
	// Armies plus garrison make up the whole army.
	total := c.garrisonPower()
	for _, a := range c.Armies {
		total += c.armyStrength(a)
	}
	if want := c.unitsPower(c.Military.Units) + c.reservePower(); math.Abs(total-want) > 1 {
		t.Errorf("armies + garrison %.0f, want %.0f", total, want)
	}
}

func TestAssignAndOrders(t *testing.T) {
	c := mapCampaign(t)
	a, err := c.CreateArmy("Armia Kraków", c.regionByName("Kraków Voivodeship"))
	if err != nil {
		t.Fatal(err)
	}
	pool := c.pool("infantry")
	if err := c.AssignUnits(a.ID, "infantry", 100); err != nil {
		t.Fatal(err)
	}
	if a.Units["infantry"] != pool || c.pool("infantry") != 0 {
		t.Errorf("assigned %.1f of %.1f, pool left %.1f", a.Units["infantry"], pool, c.pool("infantry"))
	}
	if err := c.AssignUnits(a.ID, "destroyer", 1); err == nil {
		t.Error("ships cannot join an army")
	}
	if err := c.OrderArmy(a.ID, OrderMove, c.regionByName("Wilno Land"), false); err != nil {
		t.Fatal(err)
	}
	if c.Regions[a.Location].Name != "Wilno Land" || a.Auto {
		t.Error("peacetime move should arrive at once and take the army from the staff")
	}
	if err := c.OrderArmy(a.ID, OrderAttack, c.regionByName("Silesia"), false); err == nil {
		t.Error("cannot attack a nation Poland is not at war with")
	}
	// Disbanding units outside the armies' reach keeps the books straight.
	c.Military.Units["infantry"] = 3
	c.normaliseArmies()
	sum := 0.0
	for _, x := range c.Armies {
		sum += x.Units["infantry"]
	}
	if sum > 3+1e-9 {
		t.Errorf("armies hold %.1f infantry, only 3 exist", sum)
	}
}

func TestAttackTakesProvince(t *testing.T) {
	c := mapCampaign(t)
	if err := c.DeclareWar("LTU"); err != nil {
		t.Fatal(err)
	}
	ltu := c.regionByName("Lithuania")
	var a *Army
	for _, x := range c.Armies {
		if c.attackable(x.Location, ltu) {
			a = x
		}
	}
	if a == nil {
		a = c.Armies[1]
		a.Location = c.regionByName("Wilno Land")
	}
	if err := c.OrderArmy(a.ID, OrderAttack, ltu, false); err != nil {
		t.Fatal(err)
	}
	playUntil(t, c, 1921, 3, nil)
	if c.regionController(ltu) != PlayerNation {
		t.Fatalf("Lithuania should fall to the attack; %s is at %s: %s", a.Name, c.Regions[a.Location].Name, a.Report)
	}
}

func TestEncircledArmyIsLost(t *testing.T) {
	c := mapCampaign(t)
	c.startWar("GER", false)
	pom := c.regionByName("Pomeranian Voivodeship")
	a := c.Armies[0]
	a.Location, a.Auto, a.Order = pom, false, OrderHold
	// Every Polish neighbour of Pomerania is lost.
	for _, nb := range c.Regions[pom].Neighbours {
		if c.regionController(nb) == PlayerNation {
			c.setRegionController(nb, "GER")
		}
	}
	inf := c.Military.Units["infantry"]
	c.setRegionController(pom, "GER")
	c.retreat(a, c.supplyNetwork())
	if c.army(a.ID) != nil {
		t.Fatal("a surrounded army has nowhere to go")
	}
	if c.Military.Units["infantry"] > inf-a.Units["infantry"]+1e-6 {
		t.Error("its formations should be lost")
	}
}

func TestArmiesSaveLoad(t *testing.T) {
	c := mapCampaign(t)
	c.CreateArmy("Reserve Army", 0)
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var d Campaign
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Armies) != 4 || d.Armies[3].Name != "Reserve Army" {
		t.Fatalf("armies after load: %+v", d.Armies)
	}
}
