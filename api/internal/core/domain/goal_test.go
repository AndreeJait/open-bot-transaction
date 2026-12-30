package domain

import (
	"testing"
	"time"
)

func TestGoalProgress(t *testing.T) {
	year := Goal{Target: 12_000_000, StartedOn: "2026-01-01", Deadline: "2026-12-27"} // 360 days
	for _, c := range []struct {
		name  string
		saved int64
		end   Date // "" keeps year's
		today Date
		want  Progress
	}{
		{"first day", 0, "", "2026-01-01", Progress{GoalOnTrack, 0, 0, 0, 360, 1_000_000}},
		{"payday is not here yet", 0, "", "2026-01-30", Progress{GoalOnTrack, 0, 0, 0, 331, 1_088_000}},
		{"a month missed", 0, "", "2026-01-31", Progress{GoalBehind, 0, 1_000_000, 1_000_000, 330, 1_091_000}},
		{"kept up", 1_000_000, "", "2026-01-31", Progress{GoalOnTrack, 8, 1_000_000, 0, 330, 1_000_000}},
		{"almost is not 100", 11_999_999, "", "2026-12-20", Progress{GoalOnTrack, 99, 11_000_000, 0, 7, 1}},
		{"the last day", 11_000_000, "", "2026-12-27", Progress{GoalBehind, 91, 12_000_000, 1_000_000, 0, 1_000_000}},
		{"too late", 11_000_000, "", "2026-12-28", Progress{GoalOverdue, 91, 12_000_000, 1_000_000, -1, 0}},
		{"more than enough", 15_000_000, "", "2026-12-28", Progress{GoalReached, 125, 12_000_000, 0, -1, 0}},
		{"weekly steps", 0, "2026-01-29", "2026-01-15", Progress{GoalBehind, 0, 6_000_000, 6_000_000, 14, 12_000_000}},
		{"no deadline", 3_000_000, "none", "2026-06-01", Progress{GoalOpen, 25, 0, 0, 0, 0}},
	} {
		g := year
		g.Saved = c.saved
		if c.end == "none" {
			g.Deadline = ""
		} else if c.end != "" {
			g.Deadline = c.end
		}
		if got := g.Progress(c.today); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	big := Goal{Target: MaxAmount, StartedOn: "2026-01-01", Deadline: "2075-12-31", Saved: 1}
	if p := big.Progress("2070-01-01"); p.Expected <= 0 || p.PerMonth <= 0 {
		t.Errorf("overflow: %+v", p)
	}
}

func TestAlertDue(t *testing.T) {
	g := Goal{Target: 12_000_000, StartedOn: "2026-01-01", Deadline: "2026-12-27"}
	alerts := func(g Goal, from, to Date) (days []Date) {
		for d := from; d <= to; d = d.Add(1) {
			if g.AlertDue(d) {
				g.AlertedOn = d
				days = append(days, d)
			}
		}
		return days
	}
	if got := alerts(g, "2026-01-01", "2026-02-15"); len(got) != 3 || got[0] != "2026-01-31" || got[1] != "2026-02-07" {
		t.Errorf("behind: %v", got)
	}
	if got := alerts(g, "2026-12-28", "2027-12-31"); len(got) != 1 {
		t.Errorf("overdue: %v", got)
	}
	open := Goal{Target: 100, StartedOn: "2026-01-01", LastSavedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	if got := alerts(open, "2026-01-01", "2026-03-05"); len(got) != 2 {
		t.Errorf("forgotten: %v", got)
	}
}
