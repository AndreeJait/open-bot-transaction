package postgres

import (
	"context"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres/sqlcgen"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

func (s *Store) toDocument(ctx context.Context, d sqlcgen.Document, err error) (domain.Document, error) {
	if err != nil {
		return domain.Document{}, check(err, "dokumen")
	}
	out := domain.Document{ID: d.ID, Code: d.Code, WorkspaceID: d.WorkspaceID, UserID: d.UserID, Source: domain.Channel(d.Source), ChatID: d.ChatID,
		Status: domain.DocStatus(d.Status), FilePath: d.FilePath, MIME: d.Mime, SHA256: d.Sha256, Caption: d.Caption,
		DuplicateOf: str(d.DuplicateOf), Error: d.Error, Attempts: int(d.Attempts), RunAfter: d.RunAfter, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
		Reading: domain.Reading{Provider: d.Provider, Merchant: d.Merchant, Reference: d.Reference, Sender: d.Sender, Receiver: d.Receiver,
			Amount: d.Amount, Fee: d.Fee, Total: d.Total, NeedsReview: d.NeedsReview, ReviewReasons: d.ReviewReasons, Raw: d.Raw}}
	if d.DocDate != nil {
		out.Reading.Date = domain.DateOf(*d.DocDate)
	}
	items, err := s.q(ctx).ListItems(ctx, d.ID)
	if err != nil {
		return out, check(err, "barang")
	}
	for _, it := range items {
		v := domain.Item{Name: it.Name, Price: it.Price}
		if it.Qty != nil {
			q := int64(*it.Qty)
			v.Qty = &q
		}
		out.Reading.Items = append(out.Reading.Items, v)
	}
	return out, nil
}

func (s *Store) toDocuments(ctx context.Context, list []sqlcgen.Document, err error) ([]domain.Document, error) {
	if err != nil {
		return nil, check(err, "dokumen")
	}
	out := make([]domain.Document, len(list))
	for i, d := range list {
		if out[i], err = s.toDocument(ctx, d, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// CreateDocument implements service.DocumentRepository.
func (s *Store) CreateDocument(ctx context.Context, d domain.Document) error {
	return check(s.q(ctx).CreateDocument(ctx, sqlcgen.CreateDocumentParams{ID: d.ID, Code: d.Code, WorkspaceID: d.WorkspaceID, UserID: d.UserID,
		Source: string(d.Source), ChatID: d.ChatID, Status: string(d.Status), FilePath: d.FilePath, Mime: d.MIME, Sha256: d.SHA256, Caption: d.Caption,
		RunAfter: d.RunAfter, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}), "dokumen")
}

// GetDocument implements service.DocumentRepository.
func (s *Store) GetDocument(ctx context.Context, id string) (domain.Document, error) {
	d, err := s.q(ctx).GetDocument(ctx, id)
	return s.toDocument(ctx, d, err)
}

// LockDocument implements service.DocumentRepository.
func (s *Store) LockDocument(ctx context.Context, id string) (domain.Document, error) {
	d, err := s.q(ctx).LockDocument(ctx, id)
	return s.toDocument(ctx, d, err)
}

// UpdateDocument implements service.DocumentRepository. Call it in a
// transaction: it replaces the items too.
func (s *Store) UpdateDocument(ctx context.Context, d domain.Document) error {
	r := d.Reading
	var date *time.Time
	if r.Date != "" {
		t := r.Date.Time()
		date = &t
	}
	if r.ReviewReasons == nil {
		r.ReviewReasons = []string{}
	}
	n, err := s.q(ctx).UpdateDocument(ctx, sqlcgen.UpdateDocumentParams{ID: d.ID, Status: string(d.Status), Provider: r.Provider, Merchant: r.Merchant,
		Reference: r.Reference, Sender: r.Sender, Receiver: r.Receiver, Amount: r.Amount, Fee: r.Fee, Total: r.Total, DocDate: date,
		NeedsReview: r.NeedsReview, ReviewReasons: r.ReviewReasons, DuplicateOf: null(d.DuplicateOf), Raw: r.Raw, Error: d.Error,
		Attempts: limit(d.Attempts), RunAfter: d.RunAfter, UpdatedAt: d.UpdatedAt})
	if err := one(n, err, "dokumen"); err != nil {
		return err
	}
	if err := s.q(ctx).DeleteItems(ctx, d.ID); err != nil {
		return check(err, "barang")
	}
	for i, it := range r.Items {
		p := sqlcgen.AddItemParams{DocumentID: d.ID, Position: limit(i), Name: it.Name, Price: it.Price}
		if it.Qty != nil {
			q := limit(int(*it.Qty))
			p.Qty = &q
		}
		if err := s.q(ctx).AddItem(ctx, p); err != nil {
			return check(err, "barang")
		}
	}
	return nil
}

// ClaimDocument implements service.DocumentRepository.
func (s *Store) ClaimDocument(ctx context.Context, now, lease time.Time) (domain.Document, error) {
	d, err := s.q(ctx).ClaimDocument(ctx, sqlcgen.ClaimDocumentParams{Now: now, LeaseUntil: lease})
	return s.toDocument(ctx, d, err)
}

// ListDocuments implements service.DocumentRepository.
func (s *Store) ListDocuments(ctx context.Context, ws string, statuses []domain.DocStatus, beforeID string, n int) ([]domain.Document, error) {
	l, err := s.q(ctx).ListDocuments(ctx, sqlcgen.ListDocumentsParams{WorkspaceID: ws, BeforeID: beforeID, MaxRows: limit(n),
		Statuses: convert(statuses, func(s domain.DocStatus) string { return string(s) })})
	return s.toDocuments(ctx, l, err)
}

// ListWaitingInChat implements service.DocumentRepository.
func (s *Store) ListWaitingInChat(ctx context.Context, ws string, ch domain.Channel, chatID string) ([]domain.Document, error) {
	l, err := s.q(ctx).ListWaitingInChat(ctx, sqlcgen.ListWaitingInChatParams{WorkspaceID: ws, Source: string(ch), ChatID: chatID})
	return s.toDocuments(ctx, l, err)
}

// CountDocumentsSince implements service.DocumentRepository.
func (s *Store) CountDocumentsSince(ctx context.Context, ws string, t time.Time) (int64, error) {
	n, err := s.q(ctx).CountDocumentsSince(ctx, sqlcgen.CountDocumentsSinceParams{WorkspaceID: ws, CreatedAt: t})
	return n, check(err, "dokumen")
}

// FindDocumentByHash implements service.DocumentRepository.
func (s *Store) FindDocumentByHash(ctx context.Context, ws, sha string) (domain.Document, error) {
	d, err := s.q(ctx).FindDocumentByHash(ctx, sqlcgen.FindDocumentByHashParams{WorkspaceID: ws, Sha256: sha})
	return s.toDocument(ctx, d, err)
}

// FindReference implements service.DocumentRepository.
func (s *Store) FindReference(ctx context.Context, ws, ref, exceptID string) (domain.Document, error) {
	d, err := s.q(ctx).FindRecordedReference(ctx, sqlcgen.FindRecordedReferenceParams{WorkspaceID: ws, Reference: ref, ID: exceptID})
	return s.toDocument(ctx, d, err)
}
