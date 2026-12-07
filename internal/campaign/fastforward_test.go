package campaign

import (
	"encoding/json"
	"sort"
	"testing"
)

// Every playable nation can start at every suggested date; Poland meets
// Germany's ultimatum in September 1939 and is at war after it.
func TestNewCampaignAt(t *testing.T) {
	m := loadWorld(t)
	var ids []string
	for id := range nationPacks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, sd := range StartDates[1:] {
			c := NewCampaignAt(m, 7, id, false, sd.Date)
			if c.GameOver {
				t.Logf("%s: over before %s", id, sd.Label)
				continue
			}
			if c.Date != sd.Date {
				t.Fatalf("%s at %s: date is %s", id, sd.Label, c.Date)
			}
			if _, err := json.Marshal(c); err != nil {
				t.Fatalf("%s at %s: %v", id, sd.Label, err)
			}
		}
	}
	c := NewCampaignAt(m, 7, PlayerNation, false, Date{1939, 9})
	pending := false
	for _, p := range c.PendingEvents {
		if p.ID == "ultimatum:GER" {
			pending = true
		}
	}
	if !pending && !c.AtWar("GER") {
		t.Fatalf("Poland in September 1939: no German ultimatum and no war; pending %v", c.PendingEvents)
	}
	c = NewCampaignAt(m, 7, PlayerNation, false, Date{1940, 5})
	if !c.GameOver && !c.AtWar("GER") {
		t.Fatalf("Poland in May 1940 is not at war with Germany")
	}
}
