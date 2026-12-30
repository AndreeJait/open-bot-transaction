package httpapi

import (
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AndreeJait/go-corekit/httpx"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

const pageSize = 50

// period reads ?from= and ?to=. The default is this month.
func (h *Handler) period(r *http.Request, ws domain.Workspace) domain.Period {
	p := domain.MonthOf(ws.Today(h.now()))
	if v := r.URL.Query().Get("from"); v != "" {
		p.From = domain.Date(v)
	}
	if v := r.URL.Query().Get("to"); v != "" {
		p.To = domain.Date(v)
	}
	return p
}

type sumJSON struct {
	Amount int64 `json:"amount"`
	Count  int64 `json:"count"`
}

type dayJSON struct {
	Day     domain.Date `json:"day"`
	Income  int64       `json:"income"`
	Expense int64       `json:"expense"`
}

type groupJSON struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Qty    int64  `json:"qty,omitempty"`
	Amount int64  `json:"amount"`
	Count  int64  `json:"count"`
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	rep, err := h.ledger.Report(r.Context(), ws, h.period(r, ws))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{
		"from": rep.Period.From, "to": rep.Period.To,
		"income": sumJSON(rep.Income), "expense": sumJSON(rep.Expense), "net": rep.Net(), "waiting": rep.Waiting,
		"days": convert(rep.Days, func(d domain.DaySum) dayJSON { return dayJSON(d) }),
		"categories": convert(rep.Categories, func(c domain.CategorySum) groupJSON {
			return groupJSON{Name: c.Category, Kind: string(c.Kind), Amount: c.Amount, Count: c.Count}
		}),
		"items": convert(rep.Items, func(i domain.ItemSum) groupJSON {
			return groupJSON{Name: i.Name, Kind: string(i.Kind), Qty: i.Qty, Amount: i.Amount, Count: i.Count}
		}),
	})
}

// Transaction is the JSON form of a ledger entry.
type Transaction struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`
	Amount      int64       `json:"amount"`
	Category    string      `json:"category"`
	Description string      `json:"description"`
	Date        domain.Date `json:"date"`
	Source      string      `json:"source"`
	DocumentID  string      `json:"document_id,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

func toTransaction(t domain.Transaction) Transaction {
	return Transaction{ID: t.ID, Kind: string(t.Kind), Amount: t.Amount, Category: t.Category, Description: t.Description,
		Date: t.OccurredOn, Source: string(t.Source), DocumentID: t.DocumentID, CreatedAt: t.CreatedAt}
}

func (h *Handler) filter(r *http.Request, ws domain.Workspace) service.TransactionFilter {
	q := r.URL.Query()
	return service.TransactionFilter{Period: h.period(r, ws), Kind: domain.Kind(q.Get("kind")), Category: q.Get("category"), Search: strings.TrimSpace(q.Get("q"))}
}

func (h *Handler) listTransactions(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	f := h.filter(r, ws)
	f.Limit = pageSize + 1 // one more shows whether there is a next page
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		date, id, _ := strings.Cut(cursor, "~")
		d, err := domain.ParseDate(date)
		if err != nil || id == "" {
			return domain.Errorf(domain.ErrInvalid, "cursor tidak valid")
		}
		f.AfterDate, f.AfterID = d, id
	}
	list, err := h.ledger.List(r.Context(), ws, f)
	if err != nil {
		return err
	}
	next := ""
	if len(list) > pageSize {
		list = list[:pageSize]
		last := list[pageSize-1]
		next = string(last.OccurredOn) + "~" + last.ID
	}
	return ok(w, map[string]any{"items": convert(list, toTransaction), "next": next})
}

// cell keeps spreadsheets from running text as a formula.
func cell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func (h *Handler) exportTransactions(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	f := h.filter(r, ws)
	if err := f.Period.Valid(); err != nil {
		return err
	}
	lang := caller(r).Language
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+lang.T("transaksi_")+string(f.Period.From)+`_`+string(f.Period.To)+`.csv"`)
	_, _ = io.WriteString(w, "\ufeff") // so Excel reads it as UTF-8
	out := csv.NewWriter(w)
	_ = out.Write([]string{lang.T("Tanggal"), lang.T("Jenis"), lang.T("Kategori"), lang.T("Keterangan"), lang.T("Jumlah"), lang.T("Sumber")})
	names := map[domain.Kind]string{domain.Income: lang.T("Pemasukan"), domain.Expense: lang.T("Pengeluaran")}
	err := h.ledger.Each(r.Context(), ws, f, func(t domain.Transaction) error {
		return out.Write([]string{string(t.OccurredOn), names[t.Kind], cell(lang.Category(t.Category)), cell(t.Description), strconv.FormatInt(t.Amount, 10), string(t.Source)})
	})
	out.Flush()
	return err
}

type entryRequest struct {
	Kind        string `json:"kind"`
	Amount      int64  `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

func (e entryRequest) entry() service.Entry {
	return service.Entry{Kind: domain.Kind(e.Kind), Amount: e.Amount, Category: e.Category, Description: e.Description, Date: domain.Date(e.Date)}
}

func (h *Handler) createTransaction(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req entryRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	list, err := h.ledger.Add(r.Context(), ws, caller(r).ID, domain.Web, req.entry())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, toTransaction(list[0]))
	return nil
}

func (h *Handler) updateTransaction(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req entryRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	t, err := h.ledger.Update(r.Context(), ws, r.PathValue("id"), req.entry())
	if err != nil {
		return err
	}
	return ok(w, toTransaction(t))
}

func (h *Handler) deleteTransaction(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	if _, err := h.ledger.Delete(r.Context(), ws, r.PathValue("id")); err != nil {
		return err
	}
	return none(w)
}

// Item is the JSON form of a product line.
type Item struct {
	Name  string `json:"name"`
	Qty   *int64 `json:"qty"`
	Price *int64 `json:"price"`
}

// Document is the JSON form of a document.
type Document struct {
	ID            string      `json:"id"`
	Code          string      `json:"code"`
	Status        string      `json:"status"`
	Source        string      `json:"source"`
	Caption       string      `json:"caption"`
	Provider      string      `json:"provider"`
	Merchant      string      `json:"merchant"`
	Reference     string      `json:"reference"`
	Sender        string      `json:"sender"`
	Receiver      string      `json:"receiver"`
	Amount        *int64      `json:"amount"`
	Fee           *int64      `json:"fee"`
	Total         *int64      `json:"total"`
	Date          domain.Date `json:"date"`
	Items         []Item      `json:"items"`
	ReviewReasons []string    `json:"review_reasons"`
	DuplicateOf   string      `json:"duplicate_of,omitempty"`
	Error         string      `json:"error,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
	// Suggested is what the ledger entry will be for each answer.
	Suggested map[string]suggestion `json:"suggested"`
}

type suggestion struct {
	Amount      int64       `json:"amount"`
	Description string      `json:"description"`
	Date        domain.Date `json:"date"`
}

func (h *Handler) toDocument(r *http.Request, ws domain.Workspace) func(domain.Document) Document {
	today := ws.Today(h.now())
	lang := language(r)
	return func(d domain.Document) Document {
		r := d.Reading
		out := Document{ID: d.ID, Code: d.Code, Status: string(d.Status), Source: string(d.Source), Caption: d.Caption, Provider: r.Provider,
			Merchant: r.Merchant, Reference: r.Reference, Sender: r.Sender, Receiver: r.Receiver, Amount: r.Amount, Fee: r.Fee, Total: r.Total,
			Date: r.Date, Items: convert(r.Items, func(i domain.Item) Item { return Item(i) }), ReviewReasons: r.ReviewReasons,
			DuplicateOf: d.DuplicateOf, Error: lang.T(d.Error), CreatedAt: d.CreatedAt, Suggested: map[string]suggestion{}}
		if out.ReviewReasons == nil {
			out.ReviewReasons = []string{}
		}
		for _, k := range []domain.Kind{domain.Income, domain.Expense} {
			out.Suggested[string(k)] = suggestion{r.AmountFor(k), r.Describe(k, lang), r.SaneDate(today)}
		}
		return out
	}
}

func (h *Handler) listDocuments(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var statuses []domain.DocStatus
	for s := range strings.SplitSeq(r.URL.Query().Get("status"), ",") {
		if s != "" {
			statuses = append(statuses, domain.DocStatus(s))
		}
	}
	list, err := h.docs.List(r.Context(), ws, statuses, r.URL.Query().Get("cursor"), pageSize+1)
	if err != nil {
		return err
	}
	next := ""
	if len(list) > pageSize {
		list = list[:pageSize]
		next = list[pageSize-1].ID
	}
	return ok(w, map[string]any{"items": convert(list, h.toDocument(r, ws)), "next": next})
}

func (h *Handler) uploadDocument(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxImageBytes+1<<20)
	file, _, err := r.FormFile("file")
	if err != nil {
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
			return domain.Errorf(domain.ErrInvalid, "gambar lebih dari 10 MB")
		}
		return domain.Errorf(domain.ErrInvalid, "pilih gambar dulu")
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return domain.Errorf(domain.ErrInvalid, "gambar gagal diunggah, coba lagi")
	}
	d, existed, err := h.docs.Upload(r.Context(), ws, caller(r).ID, service.Upload{Source: domain.Web, Data: data, Caption: r.FormValue("caption")})
	if err != nil {
		return err
	}
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}
	httpx.WriteJSON(w, status, map[string]any{"document": h.toDocument(r, ws)(d), "existed": existed})
	return nil
}

func (h *Handler) getDocument(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	d, err := h.docs.Get(r.Context(), ws, r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, h.toDocument(r, ws)(d))
}

func (h *Handler) documentImage(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	data, mime, err := h.docs.Image(r.Context(), ws, r.PathValue("id"))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(data)
	return nil
}

func (h *Handler) recordDocument(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req struct {
		entryRequest
		Items []Item `json:"items"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	in := service.Decision{Entry: req.entry(), Lang: language(r)}
	if req.Items != nil {
		in.Items = convert(req.Items, func(i Item) domain.Item { return domain.Item(i) })
	}
	t, err := h.docs.Record(r.Context(), ws, caller(r).ID, r.PathValue("id"), in)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, toTransaction(t))
	return nil
}

func (h *Handler) discardDocument(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	d, err := h.docs.Discard(r.Context(), ws, r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, h.toDocument(r, ws)(d))
}

func (h *Handler) retryDocument(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	d, err := h.docs.Retry(r.Context(), ws, r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, h.toDocument(r, ws)(d))
}
