package domain

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxGoals is how many goals a book can have.
const MaxGoals = 50

// Goal is something a book saves for: "Jepang, Rp25.000.000, by December
// 2027". Money set aside for it stays the owner's, so it is not an expense.
type Goal struct {
	ID          string
	WorkspaceID string
	UserID      string
	Name        string
	Target      int64
	StartedOn   Date
	Deadline    Date // "" is none
	Source      Channel
	AlertedOn   Date // when the bot last warned about it, or ""
	CreatedAt   time.Time

	Saved       int64     // the sum of its entries
	LastSavedAt time.Time // of the last money put in, or CreatedAt
}

// GoalEntry is money put into a goal, or taken back (negative).
type GoalEntry struct {
	ID        string
	GoalID    string
	UserID    string
	Amount    int64
	Source    Channel
	CreatedAt time.Time
}

// Normalize cleans the name of g and checks it.
func (g *Goal) Normalize() error {
	g.Name = strings.Join(strings.Fields(g.Name), " ")
	if g.Name == "" || utf8.RuneCountInString(g.Name) > 60 {
		return Errorf(ErrInvalid, "nama target wajib diisi, maksimal 60 karakter")
	}
	r, n := utf8.DecodeRuneInString(g.Name)
	g.Name = string(unicode.ToUpper(r)) + g.Name[n:]
	if g.Target <= 0 || g.Target > MaxAmount {
		return Errorf(ErrInvalid, "jumlah harus lebih dari Rp0")
	}
	if g.Deadline == "" {
		return nil
	}
	if _, err := ParseDate(string(g.Deadline)); err != nil {
		return err
	}
	if g.Deadline <= g.StartedOn || g.Deadline > g.StartedOn.Add(50*366) {
		return Errorf(ErrInvalid, "tenggat target harus setelah tanggal mulai, maksimal 50 tahun")
	}
	return nil
}

// GoalStatus says how a goal is doing.
type GoalStatus string

// Goal statuses.
const (
	GoalReached GoalStatus = "reached"
	GoalOpen    GoalStatus = "open"     // no deadline, so there is no pace to keep
	GoalOnTrack GoalStatus = "on_track" // at least what the pace asks for
	GoalBehind  GoalStatus = "behind"
	GoalOverdue GoalStatus = "overdue" // the deadline passed
)

// Progress is where a goal stands on a day.
type Progress struct {
	Status   GoalStatus
	Percent  int64 // rounded down: 100 means really reached
	Expected int64 // what should be saved by now; 0 without a deadline
	Behind   int64 // how much of Expected is missing
	DaysLeft int
	// PerMonth reaches the target in time. In the last month it is all that
	// is missing. 0 without a deadline or once it passed.
	PerMonth int64
}

// Progress compares g with an even pace from its start to its deadline. The
// pace moves in steps of a month (a week for goals under two months, a day
// under two weeks), so someone who saves on payday is not late the week
// before it.
func (g Goal) Progress(today Date) Progress {
	p := Progress{Status: GoalOpen, Percent: g.Saved * 100 / g.Target}
	left := g.Target - g.Saved
	if left <= 0 {
		p.Status = GoalReached
	}
	if g.Deadline == "" {
		return p
	}
	total, elapsed := days(g.StartedOn, g.Deadline), max(days(g.StartedOn, today), 0)
	p.DaysLeft = total - elapsed
	step := 1
	switch {
	case total >= 60:
		step = 30
	case total >= 14:
		step = 7
	}
	p.Expected = g.Target
	if p.DaysLeft > 0 {
		p.Expected = g.Target * int64(elapsed/step*step) / int64(total)
	}
	if left <= 0 {
		return p
	}
	p.Behind = max(p.Expected-g.Saved, 0)
	switch {
	case p.DaysLeft < 0:
		p.Status = GoalOverdue
		return p
	case p.Behind > 0:
		p.Status = GoalBehind
	default:
		p.Status = GoalOnTrack
	}
	p.PerMonth = left
	if p.DaysLeft > 30 {
		perMonth := (left*30 + int64(p.DaysLeft) - 1) / int64(p.DaysLeft)
		p.PerMonth = min((perMonth+999)/1000*1000, left)
	}
	return p
}

func days(from, to Date) int { return int(to.Time().Sub(from.Time()).Hours() / 24) }

// AlertDue reports whether the bot should warn about g today: once a week
// while it is behind, once after the deadline, and once a month if a goal
// without a deadline is forgotten.
func (g Goal) AlertDue(today Date) bool {
	switch g.Progress(today).Status {
	case GoalBehind:
		return g.AlertedOn <= today.Add(-7)
	case GoalOverdue:
		return g.AlertedOn <= g.Deadline
	case GoalOpen:
		return DateOf(g.LastSavedAt) <= today.Add(-30) && g.AlertedOn <= today.Add(-30)
	}
	return false
}
