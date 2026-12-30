package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Limits of the document queue.
const (
	MaxImageBytes = 10 << 20
	maxAttempts   = 8
	leaseTime     = 2 * time.Minute
)

// Documents holds the use cases of slips, receipts and invoices: upload,
// read (OCR), then a person says income or expense.
type Documents struct {
	repo     DocumentRepository
	ledger   LedgerRepository
	accounts AccountRepository
	tx       Transactor
	files    FileStore
	reader   SlipReader
	bot      Messenger
	build    func(domain.Workspace, string, domain.Channel, Entry) (domain.Transaction, error)
	env      Env
	log      *slog.Logger
	wake     chan struct{}
}

// NewDocuments returns the document use cases.
func NewDocuments(repo DocumentRepository, l *Ledger, accounts AccountRepository, tx Transactor, files FileStore,
	reader SlipReader, bot Messenger, env Env, log *slog.Logger) *Documents {
	return &Documents{repo: repo, ledger: l.repo, accounts: accounts, tx: tx, files: files, reader: reader, bot: bot,
		build: l.build, env: env, log: log, wake: make(chan struct{}, 1)}
}

// Wake receives when a new document is queued, so the worker need not wait
// for its next check.
func (s *Documents) Wake() <-chan struct{} { return s.wake }

func (s *Documents) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Upload is the input of Documents.Upload.
type Upload struct {
	Source  domain.Channel
	ChatID  string
	Data    []byte
	Caption string
}

var extensions = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

// Upload queues an image for reading. If the same image is already in the
// workspace, it returns that document and true, and nothing new is made.
func (s *Documents) Upload(ctx context.Context, ws domain.Workspace, userID string, in Upload) (domain.Document, bool, error) {
	var none domain.Document
	if len(in.Data) > MaxImageBytes {
		return none, false, domain.Errorf(domain.ErrInvalid, "gambar lebih dari 10 MB")
	}
	mime := http.DetectContentType(in.Data)
	ext, ok := extensions[mime]
	if !ok {
		return none, false, domain.Errorf(domain.ErrInvalid, "kirim gambar JPG, PNG atau WebP (PDF belum bisa)")
	}
	sum := sha256.Sum256(in.Data)
	now, id := s.env.Now(), s.env.NewID()
	d := domain.Document{ID: id, Code: shortCode(), WorkspaceID: ws.ID, UserID: userID, Source: in.Source, ChatID: in.ChatID,
		Status: domain.DocQueued, FilePath: ws.ID + "/" + now.Format("2006-01") + "/" + id + ext, MIME: mime,
		SHA256: hex.EncodeToString(sum[:]), Caption: strings.TrimSpace(in.Caption), RunAfter: now, CreatedAt: now, UpdatedAt: now}
	if r := []rune(d.Caption); len(r) > 500 {
		d.Caption = string(r[:500])
	}

	existed := false
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		// The lock makes uploads of one workspace take turns, so two at once
		// cannot both take the last unit, or both be "new".
		ws, err := s.accounts.LockWorkspace(ctx, ws.ID)
		if err != nil {
			return err
		}
		old, err := s.repo.FindDocumentByHash(ctx, ws.ID, d.SHA256)
		if err == nil {
			d, existed = old, true
			return nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		n, err := s.repo.CountDocumentsSince(ctx, ws.ID, startOfDay(now, ws.Location()))
		if err != nil {
			return err
		}
		if n >= int64(ws.DailyDocLimit) {
			return domain.Errorf(domain.ErrLimited, "batas %d dokumen per hari sudah habis, coba lagi besok", ws.DailyDocLimit)
		}
		if err := s.files.Save(ctx, d.FilePath, in.Data); err != nil {
			return fmt.Errorf("save image: %w", err)
		}
		return s.repo.CreateDocument(ctx, d)
	})
	if err != nil {
		return none, false, err
	}
	if !existed {
		s.poke()
	}
	return d, existed, nil
}

func startOfDay(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// shortCode is three characters that are hard to mix up: always one digit
// in the middle, so it is never a normal word.
func shortCode() string {
	const letters, digits = "ABCDEFGHJKMNPQRSTUVWXYZ", "23456789"
	var b [3]byte
	_, _ = rand.Read(b[:])
	return string([]byte{letters[int(b[0])%len(letters)], digits[int(b[1])%len(digits)], letters[int(b[2])%len(letters)]})
}

// ProcessNext reads the next queued document. It reports false if there was
// none.
func (s *Documents) ProcessNext(ctx context.Context) (bool, error) {
	now := s.env.Now()
	d, err := s.repo.ClaimDocument(ctx, now, now.Add(leaseTime))
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	reading, readErr := s.read(ctx, d)
	if readErr != nil && ctx.Err() != nil {
		return true, ctx.Err() // shutting down: the lease ends and it is read again
	}

	// The document may have been thrown away meanwhile, or taken over by
	// another worker after a very slow read.
	stale := false
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.LockDocument(ctx, d.ID)
		if err != nil {
			return err
		}
		if cur.Status != domain.DocProcessing || cur.Attempts != d.Attempts {
			stale = true
			return nil
		}
		d = cur
		d.UpdatedAt = s.env.Now()
		switch {
		case readErr == nil:
			d.Status, d.Reading, d.Error = domain.DocWaiting, reading, ""
			if len(reading.Reference) >= 6 {
				dup, err := s.repo.FindReference(ctx, d.WorkspaceID, reading.Reference, d.ID)
				if err == nil {
					d.DuplicateOf = dup.ID
				} else if !errors.Is(err, domain.ErrNotFound) {
					return err
				}
			}
		case errors.Is(readErr, domain.ErrInvalid):
			d.Status, d.Error = domain.DocFailed, "Gambar tidak bisa dibaca"
		case d.Attempts >= maxAttempts:
			d.Status, d.Error = domain.DocFailed, "Layanan OCR tidak menjawab"
		default:
			d.Status, d.Error = domain.DocQueued, "Layanan OCR sedang tidak bisa dihubungi, dicoba lagi otomatis"
			d.RunAfter = d.UpdatedAt.Add(min(5*time.Second<<d.Attempts, 10*time.Minute))
		}
		return s.repo.UpdateDocument(ctx, d)
	})
	if err != nil || stale {
		return true, err
	}
	if readErr != nil {
		s.log.WarnContext(ctx, "read document", "document", d.ID, "attempt", d.Attempts, "status", d.Status, "err", readErr)
	}
	if d.Status != domain.DocQueued {
		s.announce(ctx, d)
	}
	return true, nil
}

func (s *Documents) read(ctx context.Context, d domain.Document) (domain.Reading, error) {
	data, err := s.files.Load(ctx, d.FilePath)
	if err != nil {
		return domain.Reading{}, fmt.Errorf("load image: %w", err)
	}
	return s.reader.Read(ctx, data, d.MIME)
}

// announce tells the chat a document came from what was read. If the caption
// already said income or expense and nothing looks wrong, it is recorded.
func (s *Documents) announce(ctx context.Context, d domain.Document) {
	if d.ChatID == "" {
		return
	}
	lang := domain.Indonesian
	if u, err := s.accounts.GetUser(ctx, d.UserID); err == nil {
		lang = u.Language
	}
	msg := documentMessage(lang, d)
	if k := captionKind(d.Caption); k != "" && d.Status == domain.DocWaiting && d.DuplicateOf == "" &&
		len(warnings(lang, d.Reading)) == 0 && d.Reading.AmountFor(k) > 0 {
		ws, err := s.accounts.GetWorkspace(ctx, d.WorkspaceID)
		if err == nil {
			var t domain.Transaction
			if t, err = s.Record(ctx, ws, d.UserID, d.ID, Decision{Entry: Entry{Kind: k, Description: captionText(d.Caption)}, Lang: lang}); err == nil {
				msg = recordedMessage(lang, ws, t)
			}
		}
		if err != nil {
			s.log.ErrorContext(ctx, "record from caption", "document", d.ID, "err", err)
		}
	}
	if err := s.bot.Send(ctx, d.Source, d.ChatID, msg); err != nil {
		s.log.ErrorContext(ctx, "send reading", "document", d.ID, "err", err)
	}
}

// Decision is what a person says about a document. Zero fields of Entry are
// taken from the reading.
type Decision struct {
	Entry Entry
	// Items replaces the items that were read, if not nil.
	Items []domain.Item
	// Lang is the language of a description made from the slip.
	Lang domain.Lang
}

// Record puts a document in the ledger.
func (s *Documents) Record(ctx context.Context, ws domain.Workspace, userID, id string, in Decision) (domain.Transaction, error) {
	var t domain.Transaction
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		d, err := s.lock(ctx, ws, id)
		if err != nil {
			return err
		}
		if err := d.Decidable(); err != nil {
			return err
		}
		e := in.Entry
		if e.Amount == 0 {
			if e.Amount = d.Reading.AmountFor(e.Kind); e.Amount == 0 && e.Kind.Valid() {
				return domain.Errorf(domain.ErrInvalid, "jumlah tidak terbaca, isi jumlahnya")
			}
		}
		if e.Description == "" {
			e.Description = d.Reading.Describe(e.Kind, in.Lang)
		}
		if e.Category == "" && d.Reading.Merchant == "" && len(d.Reading.Items) == 0 && domain.GuessCategory(e.Kind, e.Description) == "Lainnya" {
			e.Category = "Transfer"
		}
		if e.Category == "" && len(d.Reading.Items) > 0 {
			e.Category = map[domain.Kind]string{domain.Income: "Penjualan", domain.Expense: "Belanja"}[e.Kind]
		}
		if e.Date == "" {
			e.Date = d.Reading.SaneDate(ws.Today(s.env.Now()))
		}
		if t, err = s.build(ws, userID, d.Source, e); err != nil {
			return err
		}
		t.DocumentID = d.ID
		if err := s.ledger.CreateTransaction(ctx, t); err != nil {
			return err
		}
		if in.Items != nil {
			if d.Reading.Items, err = cleanItems(in.Items); err != nil {
				return err
			}
		}
		d.Status, d.UpdatedAt = domain.DocRecorded, s.env.Now()
		return s.repo.UpdateDocument(ctx, d)
	})
	return t, err
}

func cleanItems(items []domain.Item) ([]domain.Item, error) {
	if len(items) > 200 {
		return nil, domain.Errorf(domain.ErrInvalid, "maksimal 200 barang")
	}
	out := []domain.Item{}
	for _, it := range items {
		it.Name = strings.Join(strings.Fields(it.Name), " ")
		if it.Name == "" {
			continue
		}
		if len(it.Name) > 200 || it.Qty != nil && (*it.Qty < 0 || *it.Qty > 1_000_000) || it.Price != nil && (*it.Price < 0 || *it.Price > domain.MaxAmount) {
			return nil, domain.Errorf(domain.ErrInvalid, "barang %q tidak valid", it.Name[:min(40, len(it.Name))])
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Documents) lock(ctx context.Context, ws domain.Workspace, id string) (domain.Document, error) {
	d, err := s.repo.LockDocument(ctx, id)
	if err == nil && d.WorkspaceID != ws.ID {
		err = domain.Errorf(domain.ErrNotFound, "dokumen tidak ditemukan")
	}
	return d, err
}

// Discard says a document does not belong in the ledger.
func (s *Documents) Discard(ctx context.Context, ws domain.Workspace, id string) (domain.Document, error) {
	return s.change(ctx, ws, id, func(d *domain.Document) error {
		if d.Status != domain.DocQueued { // a queued one may be thrown away unread
			if err := d.Decidable(); err != nil {
				return err
			}
		}
		d.Status = domain.DocDiscarded
		return nil
	})
}

// Retry reads a document again.
func (s *Documents) Retry(ctx context.Context, ws domain.Workspace, id string) (domain.Document, error) {
	d, err := s.change(ctx, ws, id, func(d *domain.Document) error {
		if err := d.Decidable(); err != nil {
			return err
		}
		d.Status, d.Attempts, d.RunAfter, d.Error = domain.DocQueued, 0, s.env.Now(), ""
		return nil
	})
	s.poke()
	return d, err
}

func (s *Documents) change(ctx context.Context, ws domain.Workspace, id string, fn func(*domain.Document) error) (domain.Document, error) {
	var d domain.Document
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if d, err = s.lock(ctx, ws, id); err != nil {
			return err
		}
		if err := fn(&d); err != nil {
			return err
		}
		d.UpdatedAt = s.env.Now()
		return s.repo.UpdateDocument(ctx, d)
	})
	return d, err
}

// Get returns a document of the workspace.
func (s *Documents) Get(ctx context.Context, ws domain.Workspace, id string) (domain.Document, error) {
	d, err := s.repo.GetDocument(ctx, id)
	if err == nil && d.WorkspaceID != ws.ID {
		return domain.Document{}, domain.Errorf(domain.ErrNotFound, "dokumen tidak ditemukan")
	}
	return d, err
}

// Image returns the uploaded image.
func (s *Documents) Image(ctx context.Context, ws domain.Workspace, id string) ([]byte, string, error) {
	d, err := s.Get(ctx, ws, id)
	if err != nil {
		return nil, "", err
	}
	data, err := s.files.Load(ctx, d.FilePath)
	return data, d.MIME, err
}

// List returns documents, newest first.
func (s *Documents) List(ctx context.Context, ws domain.Workspace, statuses []domain.DocStatus, beforeID string, limit int) ([]domain.Document, error) {
	return s.repo.ListDocuments(ctx, ws.ID, statuses, beforeID, limit)
}

// WaitingInChat returns the documents a chat still has to decide on.
func (s *Documents) WaitingInChat(ctx context.Context, ws domain.Workspace, ch domain.Channel, chatID string) ([]domain.Document, error) {
	return s.repo.ListWaitingInChat(ctx, ws.ID, ch, chatID)
}
