package campaign

import (
	"math/rand"
	"testing"
)

func frenchHeldBy(c *Campaign, who string) (n, total int) {
	for r, reg := range c.Regions {
		if reg.Owner == "FRA" && reg.X > 400 && reg.X < 470 && reg.Y < 110 { // metropolitan France
			total++
			if c.regionController(r) == who {
				n++
			}
		}
	}
	return
}

func TestAIFrontFollowsTheWar(t *testing.T) {
	c := mapCampaign(t)
	w := c.startAIWar("Test War", []string{"GER"}, []string{"FRA"})
	rng := rand.New(rand.NewSource(1))
	w.Progress = 60
	for i := 0; i < 12; i++ {
		c.aiFrontWeek(w, rng)
	}
	taken, total := frenchHeldBy(c, "GER")
	if taken == 0 || len(w.Attacks) == 0 {
		t.Fatalf("Germany winning should take French provinces: %d of %d", taken, total)
	}
	if len(c.aiFront(w)) == 0 {
		t.Fatal("a front line exists")
	}
	// The war turns: France takes land back.
	w.Progress = -10
	for i := 0; i < 40; i++ {
		c.aiFrontWeek(w, rng)
	}
	if back, _ := frenchHeldBy(c, "GER"); back >= taken {
		t.Fatalf("France winning should retake its provinces: %d still German (was %d)", back, taken)
	}
	// Peace: no occupation, all French land is French again.
	w.Progress = 40
	for i := 0; i < 8; i++ {
		c.aiFrontWeek(w, rng)
	}
	c.endAIWar(w, false)
	if n, _ := frenchHeldBy(c, "GER"); n != 0 {
		t.Fatalf("after the war France's land is French: %d German", n)
	}
	for r := range c.RegionControl {
		if c.Regions[r].Owner == PlayerNation {
			t.Fatal("AI wars never take Polish land")
		}
	}
}
