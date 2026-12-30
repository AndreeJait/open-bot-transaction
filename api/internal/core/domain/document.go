package domain

import (
	"strings"
	"time"
)

// DocStatus is where a document is on its way into the ledger.
type DocStatus string

// Document statuses.
const (
	DocQueued     DocStatus = "queued"     // waiting for the OCR
	DocProcessing DocStatus = "processing" // the OCR is reading it
	DocWaiting    DocStatus = "waiting"    // read; a person must say income or expense
	DocRecorded   DocStatus = "recorded"   // has a transaction
	DocDiscarded  DocStatus = "discarded"  // a person said no
	DocFailed     DocStatus = "failed"     // the OCR could not read it
)

// Item is a product line of a receipt or invoice.
type Item struct {
	Name  string
	Qty   *int64
	Price *int64 // of the whole line, as printed
}

// Reading is what the OCR read. Nil and "" mean "not printed".
type Reading struct {
	Provider      string
	Merchant      string
	Reference     string
	Sender        string
	Receiver      string
	Amount        *int64
	Fee           *int64
	Total         *int64
	Date          Date
	Items         []Item
	NeedsReview   bool
	ReviewReasons []string
	Raw           []byte // the answer as received, JSON
}

// AmountFor returns the money that really moved for the workspace's owner.
// Someone who paid also paid the bank's fee; someone who received did not
// get it.
func (r Reading) AmountFor(k Kind) int64 {
	val := func(p *int64) int64 {
		if p == nil {
			return 0
		}
		return *p
	}
	amount, fee, total := val(r.Amount), val(r.Fee), val(r.Total)
	if k == Income {
		if amount > 0 {
			return amount
		}
		return max(total-fee, 0)
	}
	if total > 0 {
		return total
	}
	if amount > 0 {
		return amount + fee
	}
	return 0
}

// Describe is a short description for the ledger entry.
func (r Reading) Describe(k Kind, l Lang) string {
	if r.Merchant != "" {
		return r.Merchant
	}
	if k == Income && r.Sender != "" {
		return l.T("Transfer dari %s", r.Sender)
	}
	if k == Expense && r.Receiver != "" {
		return l.T("Transfer ke %s", r.Receiver)
	}
	if len(r.Items) > 0 {
		names := make([]string, 0, 3)
		for _, it := range r.Items[:min(3, len(r.Items))] {
			names = append(names, it.Name)
		}
		return strings.Join(names, ", ")
	}
	if r.Provider != "" {
		return "Transfer " + r.Provider
	}
	return ""
}

// Document is an uploaded slip, receipt or invoice.
type Document struct {
	ID          string
	Code        string // short, for chat replies
	WorkspaceID string
	UserID      string
	Source      Channel
	ChatID      string
	Status      DocStatus
	FilePath    string
	MIME        string
	SHA256      string
	Caption     string
	Reading     Reading
	DuplicateOf string
	Error       string
	Attempts    int
	RunAfter    time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Decidable returns an error if d cannot be recorded or discarded now.
func (d Document) Decidable() error {
	switch d.Status {
	case DocWaiting, DocFailed: // a failed one can be typed in by hand
		return nil
	case DocQueued, DocProcessing:
		return Errorf(ErrConflict, "dokumen masih dibaca, tunggu sebentar")
	case DocRecorded:
		return Errorf(ErrConflict, "dokumen sudah dicatat")
	}
	return Errorf(ErrConflict, "dokumen sudah dibuang")
}

// SaneDate returns the printed date if it is believable: not in the future
// and at most a year old. Otherwise it returns today.
func (r Reading) SaneDate(today Date) Date {
	if r.Date == "" || r.Date > today || r.Date < today.Add(-366) {
		return today
	}
	return r.Date
}

// Draft is a chat entry waiting for "income or expense?".
type Draft struct {
	Code        string    `json:"code"`
	Amount      int64     `json:"amount"`
	Description string    `json:"description"`
	Category    string    `json:"category,omitempty"`
	Date        Date      `json:"date"`
	Kind        Kind      `json:"kind,omitempty"` // what the assistant thinks, if it only needs a yes
	ExpiresAt   time.Time `json:"expires_at"`
}
