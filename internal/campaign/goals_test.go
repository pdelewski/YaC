package campaign

import (
	"encoding/json"
	"testing"
)

func TestGoalsAndReportPassive(t *testing.T) {
	c := mapCampaign(t)
	playUntil(t, c, 1941, 1, map[string]int{"danzig_demands": 1, "hitler": 2})
	status := map[string]string{}
	for _, g := range c.GoalStatuses() {
		status[g.ID] = g.Status
	}
	if status["stable_currency"] != "failed" {
		t.Errorf("passive play never reforms the currency: %s", status["stable_currency"])
	}
	if !c.GameOver || status["survive_1939"] == "achieved" {
		t.Errorf("passive Poland should not survive 1939: over=%v %s", c.GameOver, status["survive_1939"])
	}
	r := c.MakeReport()
	if r.Wars < 2 || r.Territory >= 1 || len(r.Losses) == 0 || r.Verdict == "" {
		t.Errorf("report: %+v", r)
	}
	if len(r.Benchmarks) < 3 {
		t.Errorf("benchmarks: %+v", r.Benchmarks)
	}
	if _, err := json.Marshal(r); err != nil {
		t.Fatal(err)
	}
}

func TestGoalAchievedEarly(t *testing.T) {
	c := NewCampaign(1)
	c.Player().CurrencyReformed = true
	c.checkGoals()
	if c.Achievements["stable_currency"] != "Jan 1921" {
		t.Errorf("achievements: %v", c.Achievements)
	}
}
