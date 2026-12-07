package campaign

import "testing"

func airWar(t *testing.T, fighters, bombers float64) *Campaign {
	t.Helper()
	c := mapCampaign(t)
	c.Date = Date{1939, 9}
	c.Flags[FlagNazi] = true
	c.Military.Units["fighter"] = fighters
	c.Military.Units["bomber"] = bombers
	for _, a := range c.Armies {
		delete(a.Units, "fighter")
	}
	c.startWar("GER", false)
	return c
}

func TestAirSuperiority(t *testing.T) {
	weak := airWar(t, 2, 0)
	weak.airMonth()
	strong := airWar(t, 600, 0)
	strong.airMonth()
	ww, sw := weak.war("GER"), strong.war("GER")
	if ww.Sky >= 0 || sw.Sky <= 0 {
		t.Fatalf("few fighters lose the sky (%.2f), many win it (%.2f)", ww.Sky, sw.Sky)
	}
	if weak.enemyEdge(ww) <= strong.enemyEdge(sw) {
		t.Fatal("the enemy fights better under its own sky")
	}
	if weak.Military.Units["fighter"] >= 2 {
		t.Fatal("fighters are lost in the air war")
	}
}

func TestStrategicBombing(t *testing.T) {
	c := airWar(t, 300, 200)
	if err := c.SetAirMissions(AirFront, AirStrategic, "GER"); err != nil {
		t.Fatal(err)
	}
	gdp := c.Nations["GER"].GDP
	c.airMonth()
	if c.Nations["GER"].GDP >= gdp {
		t.Fatal("bombing German industry lowers its GDP")
	}
	polish := false
	for _, r := range c.Air.Raids {
		polish = polish || r.Polish
	}
	if !polish {
		t.Fatalf("a Polish raid on the map: %+v", c.Air.Raids)
	}
}

func TestDefendTheCities(t *testing.T) {
	front := airWar(t, 60, 0)
	front.airMonth()
	home := airWar(t, 60, 0)
	if err := home.SetAirMissions(AirDefend, AirReserve, ""); err != nil {
		t.Fatal(err)
	}
	home.airMonth()
	start := mapCampaign(t).Player().Capital
	if start-home.Player().Capital >= start-front.Player().Capital {
		t.Fatalf("defending the cities saves capital: home %.0f, front %.0f", start-home.Player().Capital, start-front.Player().Capital)
	}
}
