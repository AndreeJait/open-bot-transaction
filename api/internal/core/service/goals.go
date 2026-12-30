package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Alerts go out in the daytime of the book's time zone.
const alertFromHour, alertToHour = 9, 20

// Goals holds the savings goals of a book. As with Ledger, callers pass a
// workspace that Accounts.Workspace returned.
type Goals struct {
	repo     GoalRepository
	accounts AccountRepository
	tx       Transactor
	bot      Messenger
	env      Env
	log      *slog.Logger
}

// NewGoals returns the goal use cases.
func NewGoals(repo GoalRepository, accounts AccountRepository, tx Transactor, bot Messenger, env Env, log *slog.Logger) *Goals {
	return &Goals{repo: repo, accounts: accounts, tx: tx, bot: bot, env: env, log: log}
}

// NewGoal is a goal as a person gives it. Saved is what they already have.
type NewGoal struct {
	Name     string
	Target   int64
	Deadline domain.Date
	Saved    int64
}

// Create starts a goal today.
func (s *Goals) Create(ctx context.Context, ws domain.Workspace, userID string, src domain.Channel, n NewGoal) (domain.Goal, error) {
	now := s.env.Now()
	g := domain.Goal{ID: s.env.NewID(), WorkspaceID: ws.ID, UserID: userID, Name: n.Name, Target: n.Target, StartedOn: ws.Today(now),
		Deadline: n.Deadline, Source: src, CreatedAt: now}
	if err := g.Normalize(); err != nil {
		return g, err
	}
	if n.Saved < 0 || n.Saved > domain.MaxAmount {
		return g, domain.Errorf(domain.ErrInvalid, "jumlah tidak valid")
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.accounts.LockWorkspace(ctx, ws.ID); err != nil { // for the count
			return err
		}
		list, err := s.repo.ListGoals(ctx, ws.ID)
		if err != nil {
			return err
		}
		if len(list) >= domain.MaxGoals {
			return domain.Errorf(domain.ErrInvalid, "maksimal %d target per buku", domain.MaxGoals)
		}
		if err := s.repo.CreateGoal(ctx, g); err != nil {
			return err
		}
		if n.Saved > 0 {
			if err := s.repo.CreateGoalEntry(ctx, domain.GoalEntry{ID: s.env.NewID(), GoalID: g.ID, UserID: userID, Amount: n.Saved, Source: src, CreatedAt: now}); err != nil {
				return err
			}
		}
		g, err = s.repo.GetGoal(ctx, ws.ID, g.ID)
		return err
	})
	return g, err
}

// Update changes the name, target and deadline.
func (s *Goals) Update(ctx context.Context, ws domain.Workspace, id string, n NewGoal) (domain.Goal, error) {
	var g domain.Goal
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if g, err = s.repo.LockGoal(ctx, ws.ID, id); err != nil {
			return err
		}
		if g.Target != n.Target || g.Deadline != n.Deadline {
			g.AlertedOn = "" // a new plan gets its own alerts
		}
		g.Name, g.Target, g.Deadline = n.Name, n.Target, n.Deadline
		if err := g.Normalize(); err != nil {
			return err
		}
		return s.repo.UpdateGoal(ctx, g)
	})
	return g, err
}

// Delete removes a goal and what was noted for it. The ledger is untouched.
func (s *Goals) Delete(ctx context.Context, ws domain.Workspace, id string) error {
	return s.repo.DeleteGoal(ctx, ws.ID, id)
}

// List returns the goals of a book.
func (s *Goals) List(ctx context.Context, ws domain.Workspace) ([]domain.Goal, error) {
	return s.repo.ListGoals(ctx, ws.ID)
}

// Entries returns the newest entries of a goal.
func (s *Goals) Entries(ctx context.Context, ws domain.Workspace, id string) ([]domain.GoalEntry, error) {
	if _, err := s.repo.GetGoal(ctx, ws.ID, id); err != nil {
		return nil, err
	}
	return s.repo.ListGoalEntries(ctx, id, 100)
}

// Save puts money into a goal, or takes some back if amount is negative.
func (s *Goals) Save(ctx context.Context, ws domain.Workspace, userID string, src domain.Channel, id string, amount int64) (domain.Goal, domain.GoalEntry, error) {
	e := domain.GoalEntry{ID: s.env.NewID(), GoalID: id, UserID: userID, Amount: amount, Source: src, CreatedAt: s.env.Now()}
	var g domain.Goal
	if amount == 0 || amount > domain.MaxAmount || amount < -domain.MaxAmount {
		return g, e, domain.Errorf(domain.ErrInvalid, "jumlah harus lebih dari Rp0")
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if g, err = s.repo.LockGoal(ctx, ws.ID, id); err != nil {
			return err
		}
		if g.Saved+amount < 0 {
			return domain.Errorf(domain.ErrInvalid, "tabungan %s baru %s", g.Name, domain.Rupiah(g.Saved))
		}
		if g.Saved+amount > domain.MaxAmount {
			return domain.Errorf(domain.ErrInvalid, "jumlah tidak valid")
		}
		if err := s.repo.CreateGoalEntry(ctx, e); err != nil {
			return err
		}
		g, err = s.repo.GetGoal(ctx, ws.ID, id)
		return err
	})
	return g, e, err
}

// DeleteEntry takes back one entry.
func (s *Goals) DeleteEntry(ctx context.Context, ws domain.Workspace, id, entryID string) (domain.Goal, domain.GoalEntry, error) {
	var g domain.Goal
	var e domain.GoalEntry
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if g, err = s.repo.LockGoal(ctx, ws.ID, id); err != nil {
			return err
		}
		if e, err = s.repo.GetGoalEntry(ctx, id, entryID); err != nil {
			return err
		}
		if g.Saved-e.Amount < 0 {
			return domain.Errorf(domain.ErrConflict, "sebagian uang ini sudah diambil lagi, jadi tidak bisa dihapus")
		}
		if err := s.repo.DeleteGoalEntry(ctx, id, entryID); err != nil {
			return err
		}
		g, err = s.repo.GetGoal(ctx, ws.ID, id)
		return err
	})
	return g, e, err
}

// SendAlerts warns the members of each book about goals that fell behind,
// all due goals of a book in one message. It is safe to call often.
func (s *Goals) SendAlerts(ctx context.Context) error {
	list, err := s.repo.ListUnreachedGoals(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for len(list) > 0 {
		n := 1
		for n < len(list) && list[n].WorkspaceID == list[0].WorkspaceID {
			n++
		}
		if err := s.alertBook(ctx, list[:n]); err != nil {
			errs = append(errs, err)
		}
		list = list[n:]
	}
	return errors.Join(errs...)
}

func (s *Goals) alertBook(ctx context.Context, goals []domain.Goal) error {
	ws, err := s.accounts.GetWorkspace(ctx, goals[0].WorkspaceID)
	if err != nil {
		return err
	}
	now := s.env.Now()
	if h := now.In(ws.Location()).Hour(); h < alertFromHour || h >= alertToHour {
		return nil
	}
	today := ws.Today(now)
	var due []domain.Goal
	for _, g := range goals {
		if g.AlertDue(today) {
			due = append(due, g)
		}
	}
	if len(due) == 0 {
		return nil
	}
	contacts, err := s.repo.ListReachableContacts(ctx, ws.ID)
	if err != nil || len(contacts) == 0 {
		return err
	}
	// Marked first: after a crash one alert is missing, not sent twice.
	for _, g := range due {
		if err := s.repo.SetGoalAlerted(ctx, g.ID, today); err != nil {
			return err
		}
	}
	reached := map[string]bool{} // by user: one message each, on the first channel that works
	for _, c := range contacts {
		if reached[c.UserID] {
			continue
		}
		u, err := s.accounts.GetUser(ctx, c.UserID)
		if err != nil {
			return err
		}
		if err := s.bot.Send(ctx, c.Channel, c.ChatID, alertMessage(u.Language, ws, due, today)); err != nil {
			s.log.WarnContext(ctx, "send goal alert", "contact", c.ID, "err", err)
			continue
		}
		reached[c.UserID] = true
	}
	if len(reached) > 0 {
		return nil
	}
	for _, g := range due { // nobody got it: the next check tries again
		if err := s.repo.SetGoalAlerted(ctx, g.ID, g.AlertedOn); err != nil {
			return err
		}
	}
	return fmt.Errorf("goal alert of workspace %s reached nobody", ws.ID)
}
