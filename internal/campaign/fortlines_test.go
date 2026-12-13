package campaign

import (
	"strings"
	"testing"
)

// Every historical line names regions that exist on the map.
func TestFortLinesOnTheMap(t *testing.T) {
	c := NewCampaign(1)
	c.initProvinces(loadWorld(t))
	for _, l := range fortLines {
		for name := range l.Regions {
			r := c.regionByName(name)
			if r <= 0 {
				t.Errorf("%s: no region %q", l.Name, name)
				continue
			}
			if c.Regions[r].Owner != l.Owner {
				t.Errorf("%s: %s belongs to %s, not %s", l.Name, name, c.Regions[r].Owner, l.Owner)
			}
		}
	}
}

// The Maginot Line stands from 1936, for France only.
func TestMaginotLine(t *testing.T) {
	c := NewCampaign(1)
	c.initProvinces(loadWorld(t))
	r := c.regionByName("Alsace-Lorraine")
	if c.fortLevel(r) != 0 {
		t.Fatal("no Maginot Line in 1921")
	}
	c.Date = Date{1936, 3}
	if c.fortLevel(r) != 5 || c.heldDefence(r) < 1.9*c.Regions[r].Defence {
		t.Fatalf("the Maginot Line should double the defence of Alsace-Lorraine: level %d", c.fortLevel(r))
	}
	if c.refreshFortLines(); !strings.Contains(c.FortLines[r], "Maginot") {
		t.Errorf("the map should show the Maginot Line: %q", c.FortLines[r])
	}
	c.setRegionController(r, "GER")
	if c.fortLevel(r) != 0 {
		t.Error("captured forts face the wrong way")
	}
}
