package campaign

import (
	"encoding/json"
	"strings"
	"testing"
)

func germanWarOnPoland(t *testing.T) *Campaign {
	t.Helper()
	c := nationCampaign(t, "GER")
	c.Date = Date{1939, 9}
	c.Flags[FlagNazi] = true
	// The Wehrmacht of 1939, not the Reichswehr of 1921.
	for id := range c.Military.Units {
		c.Military.Units[id] *= 6
	}
	for _, a := range c.Armies {
		for id := range a.Units {
			a.Units[id] *= 6
		}
	}
	if err := c.DeclareWar("POL"); err != nil {
		t.Fatal(err)
	}
	return c
}

// A month can be fought one week at a time; the fourth week ends it.
func TestEndWeek(t *testing.T) {
	c := germanWarOnPoland(t)
	turn, weeks := c.Turn, c.war("POL").Weeks
	if err := c.EndWeek(); err != nil {
		t.Fatal(err)
	}
	if c.Week != 1 || c.Turn != turn || c.war("POL").Weeks != weeks+1 {
		t.Fatalf("after one week: week %d turn %d (was %d), war weeks %d (was %d)", c.Week, c.Turn, turn, c.war("POL").Weeks, weeks)
	}
	// Mid-month saves keep the week.
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var d Campaign
	if err := json.Unmarshal(b, &d); err != nil || d.Week != 1 {
		t.Fatalf("saved week %d (%v)", d.Week, err)
	}
	for i := 0; i < 3 && c.Turn == turn; i++ {
		if len(c.PendingEvents) > 0 {
			c.PendingEvents = nil
		}
		if err := c.EndWeek(); err != nil {
			t.Fatal(err)
		}
	}
	if c.Turn != turn+1 || c.Week != 0 {
		t.Fatalf("after four weeks: turn %d (want %d), week %d", c.Turn, turn+1, c.Week)
	}
	// The rest of a month half fought: End month finishes it.
	c.PendingEvents = nil
	if c.AtWar("POL") {
		c.EndWeek()
		c.PendingEvents = nil
		if err := c.EndTurn(); err != nil {
			t.Fatal(err)
		}
		if c.Turn != turn+2 || c.Week != 0 {
			t.Fatalf("rest of month: turn %d week %d", c.Turn, c.Week)
		}
	}
}

// Attacking wears an army out; rest restores it; the forecast explains an attack.
func TestOrganisationAndForecast(t *testing.T) {
	c := germanWarOnPoland(t)
	var a *Army
	var target int
	for _, v := range c.ArmyViews() {
		if len(v.Forecasts) > 0 {
			a, target = v.Army, v.Forecasts[0].Target
			f := v.Forecasts[0]
			if f.Attack <= 0 || f.Defence <= 0 || f.Chance < 0 || f.Chance > 0.9 || f.Advice == "" || len(f.Factors) == 0 {
				t.Fatalf("forecast %+v", f)
			}
			break
		}
	}
	if a == nil {
		t.Fatal("no army can attack Poland")
	}
	if err := c.OrderArmy(a.ID, OrderAttack, target, false); err != nil {
		t.Fatal(err)
	}
	if err := c.EndWeek(); err != nil {
		t.Fatal(err)
	}
	if a.Fatigue <= 0 || a.Rested != 0 {
		t.Fatalf("after an attack: fatigue %.0f rested %d", a.Fatigue, a.Rested)
	}
	tired := a.Fatigue
	before := attackOrg(a)
	a.Fatigue, a.Rested = 0, 1
	if attackOrg(a) <= before {
		t.Error("a rested army should hit harder than a tired one")
	}
	a.Fatigue = tired
	a.Order, a.Target = OrderHold, 0
	a.Auto = false
	c.PendingEvents = nil
	if err := c.EndWeek(); err == nil && a.Fatigue > tired+fatigueDefend {
		t.Errorf("holding should not tire an army further: %.0f → %.0f", tired, a.Fatigue)
	}
}

// Each week's battles are recorded with their strengths, losses, result
// and the reason; armies remember where they came from.
func TestBattleReport(t *testing.T) {
	c := germanWarOnPoland(t)
	var a *Army
	for _, v := range c.ArmyViews() {
		if len(v.Forecasts) > 0 {
			a = v.Army
			if err := c.OrderArmy(a.ID, OrderAttack, v.Forecasts[0].Target, false); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if a == nil {
		t.Fatal("no army can attack")
	}
	from := a.Location
	if err := c.EndWeek(); err != nil {
		t.Fatal(err)
	}
	var mine *Battle
	for i := range c.Battles {
		b := &c.Battles[i]
		if b.Week != 1 || b.Note == "" || b.Result == "" || b.Attack <= 0 || b.Defence <= 0 {
			t.Errorf("incomplete battle %+v", *b)
		}
		if b.Ours && containsStr(b.Armies, a.Name) {
			mine = b
		}
	}
	if mine == nil {
		t.Fatalf("%s's attack is not in the report: %+v", a.Name, c.Battles)
	}
	if mine.Result == "taken" && (a.From != from || a.Moved != "advance") {
		t.Errorf("an advance should leave a trail: from %d moved %q", a.From, a.Moved)
	}
	// The rest of the month adds its weeks to the same report.
	c.PendingEvents = nil
	if err := c.EndTurn(); err != nil {
		t.Fatal(err)
	}
	last := 0
	for _, b := range c.Battles {
		last = max(last, b.Week)
	}
	if len(c.Wars) > 0 && last < 2 {
		t.Errorf("the rest of the month should add weeks 2-4, last week %d", last)
	}
}

// Armies holding next to an attacked province come to its defence, so the
// enemy can no longer simply strike wherever no army stands.
func TestArmiesSupportNeighbours(t *testing.T) {
	c := nationCampaign(t, "POL")
	if err := c.DeclareWar("SOV"); err != nil {
		t.Fatal(err)
	}
	for _, a := range c.Armies {
		if err := c.OrderArmy(a.ID, OrderHold, 0, false); err != nil {
			t.Fatal(err)
		}
	}
	supported := 0
	for i := 0; i < 8 && !c.GameOver && len(c.Wars) > 0; i++ {
		c.PendingEvents = nil
		if err := c.EndWeek(); err != nil {
			t.Fatal(err)
		}
		for _, b := range c.Battles {
			for _, n := range b.Armies {
				if strings.Contains(n, "(from ") {
					supported++
				}
			}
		}
	}
	if supported == 0 {
		t.Error("no army came to the aid of a neighbouring province")
	}
}
