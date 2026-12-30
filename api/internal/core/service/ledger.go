package service

import (
	"context"
	"errors"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Ledger holds the transaction and report use cases. Callers pass a
// workspace they got from Accounts.Workspace, which checks membership.
type Ledger struct {
	repo LedgerRepository
	docs DocumentRepository
	tx   Transactor
	env  Env
}

// NewLedger returns the ledger use cases.
func NewLedger(repo LedgerRepository, docs DocumentRepository, tx Transactor, env Env) *Ledger {
	return &Ledger{repo: repo, docs: docs, tx: tx, env: env}
}

// Entry is a transaction as a person gives it. An empty Date is today, an
// empty Category is guessed.
type Entry struct {
	Kind        domain.Kind
	Amount      int64
	Category    string
	Description string
	Date        domain.Date
}

func (s *Ledger) build(ws domain.Workspace, userID string, src domain.Channel, e Entry) (domain.Transaction, error) {
	now := s.env.Now()
	if e.Date == "" {
		e.Date = ws.Today(now)
	}
	t := domain.Transaction{ID: s.env.NewID(), WorkspaceID: ws.ID, UserID: userID, Kind: e.Kind, Amount: e.Amount,
		Category: e.Category, Description: e.Description, OccurredOn: e.Date, Source: src, CreatedAt: now, UpdatedAt: now}
	return t, t.Normalize()
}

// Add records entries, all or none.
func (s *Ledger) Add(ctx context.Context, ws domain.Workspace, userID string, src domain.Channel, entries ...Entry) ([]domain.Transaction, error) {
	out := make([]domain.Transaction, len(entries))
	for i, e := range entries {
		t, err := s.build(ws, userID, src, e)
		if err != nil {
			return nil, err
		}
		out[i] = t
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		for _, t := range out {
			if err := s.repo.CreateTransaction(ctx, t); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

// Update replaces what an entry says.
func (s *Ledger) Update(ctx context.Context, ws domain.Workspace, id string, e Entry) (domain.Transaction, error) {
	t, err := s.repo.GetTransaction(ctx, ws.ID, id)
	if err != nil {
		return t, err
	}
	if e.Date == "" {
		e.Date = t.OccurredOn
	}
	t.Kind, t.Amount, t.Category, t.Description, t.OccurredOn, t.UpdatedAt = e.Kind, e.Amount, e.Category, e.Description, e.Date, s.env.Now()
	if err := t.Normalize(); err != nil {
		return t, err
	}
	return t, s.repo.UpdateTransaction(ctx, t)
}

// Delete removes an entry. Its document, if any, waits for a decision
// again, so a wrong "income or expense" can be redone.
func (s *Ledger) Delete(ctx context.Context, ws domain.Workspace, id string) (domain.Transaction, error) {
	var t domain.Transaction
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if t, err = s.repo.GetTransaction(ctx, ws.ID, id); err != nil {
			return err
		}
		if err := s.repo.DeleteTransaction(ctx, ws.ID, id); err != nil {
			return err
		}
		if t.DocumentID == "" {
			return nil
		}
		d, err := s.docs.LockDocument(ctx, t.DocumentID)
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		d.Status, d.UpdatedAt = domain.DocWaiting, s.env.Now()
		return s.docs.UpdateDocument(ctx, d)
	})
	return t, err
}

// List returns entries, newest day first.
func (s *Ledger) List(ctx context.Context, ws domain.Workspace, f TransactionFilter) ([]domain.Transaction, error) {
	if err := f.Period.Valid(); err != nil {
		return nil, err
	}
	if f.Kind != "" && !f.Kind.Valid() {
		return nil, domain.Errorf(domain.ErrInvalid, "jenis transaksi tidak dikenal")
	}
	if f.AfterID == "" {
		f.AfterDate = "9999-12-31"
	}
	return s.repo.ListTransactions(ctx, ws.ID, f)
}

// Each calls fn for every entry that matches f, in pages, for exports.
func (s *Ledger) Each(ctx context.Context, ws domain.Workspace, f TransactionFilter, fn func(domain.Transaction) error) error {
	f.Limit, f.AfterID = 500, ""
	for {
		list, err := s.List(ctx, ws, f)
		if err != nil {
			return err
		}
		for _, t := range list {
			if err := fn(t); err != nil {
				return err
			}
		}
		if len(list) < f.Limit {
			return nil
		}
		last := list[len(list)-1]
		f.AfterDate, f.AfterID = last.OccurredOn, last.ID
	}
}

// Report adds up a period.
func (s *Ledger) Report(ctx context.Context, ws domain.Workspace, p domain.Period) (domain.Report, error) {
	if err := p.Valid(); err != nil {
		return domain.Report{}, err
	}
	r, err := s.repo.Report(ctx, ws.ID, p)
	r.Period = p
	return r, err
}
