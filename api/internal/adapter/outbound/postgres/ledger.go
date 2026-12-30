package postgres

import (
	"context"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres/sqlcgen"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

func toTransaction(t sqlcgen.Transaction) domain.Transaction {
	return domain.Transaction{ID: t.ID, WorkspaceID: t.WorkspaceID, UserID: t.UserID, Kind: domain.Kind(t.Kind), Amount: t.Amount,
		Category: t.Category, Description: t.Description, OccurredOn: domain.DateOf(t.OccurredOn), Source: domain.Channel(t.Source),
		DocumentID: str(t.DocumentID), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}
}

// CreateTransaction implements service.LedgerRepository.
func (s *Store) CreateTransaction(ctx context.Context, t domain.Transaction) error {
	return check(s.q(ctx).CreateTransaction(ctx, sqlcgen.CreateTransactionParams{ID: t.ID, WorkspaceID: t.WorkspaceID, UserID: t.UserID,
		Kind: string(t.Kind), Amount: t.Amount, Category: t.Category, Description: t.Description, OccurredOn: t.OccurredOn.Time(),
		Source: string(t.Source), DocumentID: null(t.DocumentID), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}), "transaksi")
}

// GetTransaction implements service.LedgerRepository.
func (s *Store) GetTransaction(ctx context.Context, ws, id string) (domain.Transaction, error) {
	t, err := s.q(ctx).GetTransaction(ctx, sqlcgen.GetTransactionParams{WorkspaceID: ws, ID: id})
	return toTransaction(t), check(err, "transaksi")
}

// UpdateTransaction implements service.LedgerRepository.
func (s *Store) UpdateTransaction(ctx context.Context, t domain.Transaction) error {
	n, err := s.q(ctx).UpdateTransaction(ctx, sqlcgen.UpdateTransactionParams{WorkspaceID: t.WorkspaceID, ID: t.ID, Kind: string(t.Kind),
		Amount: t.Amount, Category: t.Category, Description: t.Description, OccurredOn: t.OccurredOn.Time(), UpdatedAt: t.UpdatedAt})
	return one(n, err, "transaksi")
}

// DeleteTransaction implements service.LedgerRepository.
func (s *Store) DeleteTransaction(ctx context.Context, ws, id string) error {
	n, err := s.q(ctx).DeleteTransaction(ctx, sqlcgen.DeleteTransactionParams{WorkspaceID: ws, ID: id})
	return one(n, err, "transaksi")
}

// LatestTransactionBy implements service.LedgerRepository.
func (s *Store) LatestTransactionBy(ctx context.Context, ws, userID string, ch domain.Channel, since time.Time) (domain.Transaction, error) {
	t, err := s.q(ctx).LatestTransactionBy(ctx, sqlcgen.LatestTransactionByParams{WorkspaceID: ws, UserID: userID, Source: string(ch), CreatedAt: since})
	return toTransaction(t), check(err, "transaksi")
}

// ListTransactions implements service.LedgerRepository.
func (s *Store) ListTransactions(ctx context.Context, ws string, f service.TransactionFilter) ([]domain.Transaction, error) {
	l, err := s.q(ctx).ListTransactions(ctx, sqlcgen.ListTransactionsParams{WorkspaceID: ws, FromDate: f.Period.From.Time(), ToDate: f.Period.To.Time(),
		Kind: string(f.Kind), Category: f.Category, Search: f.Search, AfterDate: f.AfterDate.Time(), AfterID: f.AfterID, MaxRows: limit(f.Limit)})
	return convert(l, toTransaction), check(err, "transaksi")
}

// Report implements service.LedgerRepository.
func (s *Store) Report(ctx context.Context, ws string, p domain.Period) (domain.Report, error) {
	var r domain.Report
	from, to := p.From.Time(), p.To.Time()
	days, err := s.q(ctx).SumByDay(ctx, sqlcgen.SumByDayParams{WorkspaceID: ws, FromDate: from, ToDate: to})
	if err != nil {
		return r, check(err, "laporan")
	}
	for _, d := range days {
		day := domain.DateOf(d.OccurredOn)
		if n := len(r.Days); n == 0 || r.Days[n-1].Day != day {
			r.Days = append(r.Days, domain.DaySum{Day: day})
		}
		cur := &r.Days[len(r.Days)-1]
		if domain.Kind(d.Kind) == domain.Income {
			cur.Income = d.Amount
			r.Income.Amount += d.Amount
			r.Income.Count += d.Count
		} else {
			cur.Expense = d.Amount
			r.Expense.Amount += d.Amount
			r.Expense.Count += d.Count
		}
	}
	cats, err := s.q(ctx).SumByCategory(ctx, sqlcgen.SumByCategoryParams{WorkspaceID: ws, FromDate: from, ToDate: to})
	if err != nil {
		return r, check(err, "laporan")
	}
	r.Categories = convert(cats, func(c sqlcgen.SumByCategoryRow) domain.CategorySum {
		return domain.CategorySum{Category: c.Category, Kind: domain.Kind(c.Kind), Sum: domain.Sum{Amount: c.Amount, Count: c.Count}}
	})
	items, err := s.q(ctx).SumItems(ctx, sqlcgen.SumItemsParams{WorkspaceID: ws, FromDate: from, ToDate: to})
	if err != nil {
		return r, check(err, "laporan")
	}
	r.Items = convert(items, func(i sqlcgen.SumItemsRow) domain.ItemSum {
		return domain.ItemSum{Name: i.Name, Kind: domain.Kind(i.Kind), Qty: i.Qty, Sum: domain.Sum{Amount: i.Amount, Count: i.Count}}
	})
	r.Waiting, err = s.q(ctx).CountWaiting(ctx, ws)
	return r, check(err, "laporan")
}
