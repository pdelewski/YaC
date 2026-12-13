package campaign

import (
	"strings"
	"testing"
)

// The computer lands on a coast it can reach: America on Germany's.
func TestEnemyLandsOnGermany(t *testing.T) {
	c := autopilotWorld(t, "GER", 1944, 1, nil)
	landed, warned := false, false
	for _, e := range c.Log {
		landed = landed || strings.HasPrefix(e.Text, "United States lands in") || strings.HasPrefix(e.Text, "United States tries to land")
		warned = warned || strings.Contains(e.Text, "a landing on our coast is coming")
	}
	if !landed || !warned {
		t.Errorf("America should warn of and attempt a landing on Germany's coast by 1944: landed %v, warned %v", landed, warned)
	}
}

// Japan, played as history went, is beaten by 1946 and goes on.
func TestJapanBeatenFromTheSea(t *testing.T) {
	c := autopilotWorld(t, "JPN", 1946, 1, nil)
	if !c.Flags[FlagJapanDefeated] || c.GameOver {
		t.Errorf("Japan should be defeated and occupied: defeated %v, game over %v", c.Flags[FlagJapanDefeated], c.GameOver)
	}
}

// Poland's campaign is calibrated without landings on its coast.
func TestNoLandingsOnPoland(t *testing.T) {
	c := autopilotWorld(t, "POL", 1940, 1, nil)
	for _, w := range c.Wars {
		if c.canInvade(w) || w.Invasion != "" {
			t.Errorf("%s plans a landing in Poland", w.Enemy)
		}
	}
}
