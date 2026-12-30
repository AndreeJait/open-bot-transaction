package postgres

import (
	"context"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres/sqlcgen"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

var _ service.GoalRepository = (*Store)(nil)

func nullDate(d domain.Date) *time.Time {
	if d == "" {
		return nil
	}
	t := d.Time()
	return &t
}

func dateOrNone(t *time.Time) domain.Date {
	if t == nil {
		return ""
	}
	return domain.DateOf(*t)
}

func toGoal(g sqlcgen.GoalTotal) domain.Goal {
	return domain.Goal{ID: g.ID, WorkspaceID: g.WorkspaceID, UserID: g.UserID, Name: g.Name, Target: g.Target, StartedOn: domain.DateOf(g.StartedOn),
		Deadline: dateOrNone(g.Deadline), Source: domain.Channel(g.Source), AlertedOn: dateOrNone(g.AlertedOn), CreatedAt: g.CreatedAt,
		Saved: g.Saved, LastSavedAt: g.LastSavedAt}
}

func toGoalEntry(e sqlcgen.GoalEntry) domain.GoalEntry {
	return domain.GoalEntry{ID: e.ID, GoalID: e.GoalID, UserID: e.UserID, Amount: e.Amount, Source: domain.Channel(e.Source), CreatedAt: e.CreatedAt}
}

// CreateGoal implements service.GoalRepository.
func (s *Store) CreateGoal(ctx context.Context, g domain.Goal) error {
	return check(s.q(ctx).CreateGoal(ctx, sqlcgen.CreateGoalParams{ID: g.ID, WorkspaceID: g.WorkspaceID, UserID: g.UserID, Name: g.Name, Target: g.Target,
		StartedOn: g.StartedOn.Time(), Deadline: nullDate(g.Deadline), Source: string(g.Source), CreatedAt: g.CreatedAt}), "target")
}

// UpdateGoal implements service.GoalRepository.
func (s *Store) UpdateGoal(ctx context.Context, g domain.Goal) error {
	n, err := s.q(ctx).UpdateGoal(ctx, sqlcgen.UpdateGoalParams{WorkspaceID: g.WorkspaceID, ID: g.ID, Name: g.Name, Target: g.Target,
		Deadline: nullDate(g.Deadline), AlertedOn: nullDate(g.AlertedOn)})
	return one(n, err, "target")
}

// DeleteGoal implements service.GoalRepository.
func (s *Store) DeleteGoal(ctx context.Context, ws, id string) error {
	n, err := s.q(ctx).DeleteGoal(ctx, sqlcgen.DeleteGoalParams{WorkspaceID: ws, ID: id})
	return one(n, err, "target")
}

// GetGoal implements service.GoalRepository.
func (s *Store) GetGoal(ctx context.Context, ws, id string) (domain.Goal, error) {
	g, err := s.q(ctx).GetGoal(ctx, sqlcgen.GetGoalParams{WorkspaceID: ws, ID: id})
	if err != nil {
		return domain.Goal{}, check(err, "target")
	}
	return toGoal(g), nil
}

// LockGoal implements service.GoalRepository. The total is read after the
// lock, so it has what the last holder wrote.
func (s *Store) LockGoal(ctx context.Context, ws, id string) (domain.Goal, error) {
	if _, err := s.q(ctx).LockGoal(ctx, sqlcgen.LockGoalParams{WorkspaceID: ws, ID: id}); err != nil {
		return domain.Goal{}, check(err, "target")
	}
	return s.GetGoal(ctx, ws, id)
}

// ListGoals implements service.GoalRepository.
func (s *Store) ListGoals(ctx context.Context, ws string) ([]domain.Goal, error) {
	l, err := s.q(ctx).ListGoals(ctx, ws)
	return convert(l, toGoal), check(err, "target")
}

// ListUnreachedGoals implements service.GoalRepository.
func (s *Store) ListUnreachedGoals(ctx context.Context) ([]domain.Goal, error) {
	l, err := s.q(ctx).ListUnreachedGoals(ctx)
	return convert(l, toGoal), check(err, "target")
}

// SetGoalAlerted implements service.GoalRepository.
func (s *Store) SetGoalAlerted(ctx context.Context, id string, d domain.Date) error {
	return check(s.q(ctx).SetGoalAlerted(ctx, sqlcgen.SetGoalAlertedParams{ID: id, AlertedOn: nullDate(d)}), "target")
}

// CreateGoalEntry implements service.GoalRepository.
func (s *Store) CreateGoalEntry(ctx context.Context, e domain.GoalEntry) error {
	return check(s.q(ctx).CreateGoalEntry(ctx, sqlcgen.CreateGoalEntryParams{ID: e.ID, GoalID: e.GoalID, UserID: e.UserID, Amount: e.Amount,
		Source: string(e.Source), CreatedAt: e.CreatedAt}), "tabungan")
}

// GetGoalEntry implements service.GoalRepository.
func (s *Store) GetGoalEntry(ctx context.Context, goalID, id string) (domain.GoalEntry, error) {
	e, err := s.q(ctx).GetGoalEntry(ctx, sqlcgen.GetGoalEntryParams{GoalID: goalID, ID: id})
	return toGoalEntry(e), check(err, "tabungan")
}

// DeleteGoalEntry implements service.GoalRepository.
func (s *Store) DeleteGoalEntry(ctx context.Context, goalID, id string) error {
	n, err := s.q(ctx).DeleteGoalEntry(ctx, sqlcgen.DeleteGoalEntryParams{GoalID: goalID, ID: id})
	return one(n, err, "tabungan")
}

// ListGoalEntries implements service.GoalRepository.
func (s *Store) ListGoalEntries(ctx context.Context, goalID string, max int) ([]domain.GoalEntry, error) {
	l, err := s.q(ctx).ListGoalEntries(ctx, sqlcgen.ListGoalEntriesParams{GoalID: goalID, Limit: limit(max)})
	return convert(l, toGoalEntry), check(err, "tabungan")
}

// LatestGoalEntryBy implements service.GoalRepository.
func (s *Store) LatestGoalEntryBy(ctx context.Context, ws, userID string, ch domain.Channel, since time.Time) (domain.GoalEntry, error) {
	e, err := s.q(ctx).LatestGoalEntryBy(ctx, sqlcgen.LatestGoalEntryByParams{WorkspaceID: ws, UserID: userID, Source: string(ch), CreatedAt: since})
	return toGoalEntry(e), check(err, "tabungan")
}

// LatestGoalBy implements service.GoalRepository.
func (s *Store) LatestGoalBy(ctx context.Context, ws, userID string, ch domain.Channel, since time.Time) (domain.Goal, error) {
	g, err := s.q(ctx).LatestGoalBy(ctx, sqlcgen.LatestGoalByParams{WorkspaceID: ws, UserID: userID, Source: string(ch), CreatedAt: since})
	if err != nil {
		return domain.Goal{}, check(err, "target")
	}
	return toGoal(g), nil
}

// ListReachableContacts implements service.GoalRepository.
func (s *Store) ListReachableContacts(ctx context.Context, ws string) ([]domain.Contact, error) {
	l, err := s.q(ctx).ListReachableContacts(ctx, ws)
	return convert(l, toContact), check(err, "kontak")
}
