package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// Inbound is a chat message, whatever the channel.
type Inbound struct {
	Channel   domain.Channel
	MessageID string
	// SenderID is the platform's permanent id of the sender (for WhatsApp,
	// the phone number).
	SenderID string
	// Username is the sender's name on the platform without "@", or "".
	Username   string
	SenderName string
	ChatID     string
	Text       string
	Button     string // Button.Data, if a button was tapped
	// Image loads the attached image. It is called only for senders on the
	// whitelist. Nil means no image.
	Image func(ctx context.Context) ([]byte, error)
	// Unsupported says the message has a file the bot cannot read.
	Unsupported bool
}

const (
	draftLife   = 24 * time.Hour
	historyLife = 30 * time.Minute
	historyLen  = 8
)

// Assistant is the chat bot. It answers only contacts on the whitelist.
type Assistant struct {
	accounts *Accounts
	contacts ContactRepository
	ledger   *Ledger
	docs     *Documents
	goals    *Goals
	bot      Messenger
	llm      Interpreter // nil: rules only
	env      Env
	log      *slog.Logger

	mu    sync.Mutex
	chats map[string]*chat
}

// chat keeps the messages of one contact in order, and remembers the last
// few for the language model.
type chat struct {
	mu      sync.Mutex
	history []Turn
	last    time.Time
}

// NewAssistant returns the chat bot. llm may be nil.
func NewAssistant(accounts *Accounts, contacts ContactRepository, ledger *Ledger, docs *Documents, goals *Goals, bot Messenger,
	llm Interpreter, env Env, log *slog.Logger) *Assistant {
	return &Assistant{accounts: accounts, contacts: contacts, ledger: ledger, docs: docs, goals: goals, bot: bot, llm: llm, env: env, log: log,
		chats: map[string]*chat{}}
}

func (a *Assistant) chat(id string) *chat {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.chats[id]
	if c == nil {
		c = &chat{}
		a.chats[id] = c
	}
	return c
}

// Handle answers one message. Senders who are not on the whitelist get no
// answer; the admin panel lists them. The error is only for the log: the
// message counts as handled either way, so it must not be sent again.
func (a *Assistant) Handle(ctx context.Context, in Inbound) (err error) {
	defer func() {
		if r := recover(); r != nil { // one bad message must not stop the bots
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	contact, user, ok, err := a.admit(ctx, in)
	if err != nil || !ok {
		return err
	}
	c := a.chat(contact.ID)
	c.mu.Lock()
	defer c.mu.Unlock()
	first, err := a.contacts.ClaimMessage(ctx, in.Channel, in.MessageID, a.env.Now())
	if err != nil || !first {
		return err
	}
	// Read it again: the message before this one may have changed the draft.
	if contact, err = a.contacts.GetContact(ctx, contact.ID); err != nil {
		return err
	}
	ws, err := a.accounts.Workspace(ctx, user.ID, contact.WorkspaceID)
	if errors.Is(err, domain.ErrNotFound) {
		return a.bot.Send(ctx, in.Channel, in.ChatID, Message{Text: user.Language.T("Buku untuk kontak ini sudah tidak ada. Hubungi admin.")})
	}
	if err != nil {
		return err
	}

	t := &turn{Assistant: a, in: in, contact: &contact, user: user, ws: ws, chat: c, lang: user.Language, today: ws.Today(a.env.Now())}
	msg, err := t.answer(ctx)
	if err != nil {
		if m, ok := clientMessage(user.Language, err); ok {
			msg, err = Message{Text: "⚠️ " + m}, nil
		} else {
			msg = Message{Text: user.Language.T("Maaf, ada gangguan. Coba kirim lagi sebentar lagi.")}
		}
	}
	if msg.Body() == "" {
		return err
	}
	t.remember(in.Text, msg.Body())
	return errors.Join(err, a.bot.Send(ctx, in.Channel, in.ChatID, msg))
}

// clientMessage returns the message of a domain error that a person can act
// on.
func clientMessage(l domain.Lang, err error) (string, bool) {
	e, ok := errors.AsType[*domain.Error](err)
	if !ok {
		return "", false
	}
	m := e.In(l)
	return strings.ToUpper(m[:1]) + m[1:], true
}

// admit checks the whitelist. An entry made by user name is tied to the
// account's permanent id at its first message: user names can change hands.
func (a *Assistant) admit(ctx context.Context, in Inbound) (domain.Contact, domain.User, bool, error) {
	var none domain.User
	now := a.env.Now()
	c, err := a.contacts.FindContactByExternalID(ctx, in.Channel, in.SenderID)
	if errors.Is(err, domain.ErrNotFound) {
		if in.Username != "" {
			c, err = a.contacts.FindUnclaimedContact(ctx, in.Channel, []string{"@" + strings.ToLower(in.Username)})
		}
		if errors.Is(err, domain.ErrNotFound) {
			s := domain.UnknownSender{Channel: in.Channel, ExternalID: in.SenderID, Name: in.SenderName, LastSeenAt: now}
			if in.Username != "" {
				s.Handle = "@" + in.Username
			}
			return c, none, false, a.contacts.SaveUnknownSender(ctx, s)
		}
	}
	if err != nil {
		return c, none, false, err
	}
	if !c.Active {
		return c, none, false, nil
	}
	u, err := a.accounts.repo.GetUser(ctx, c.UserID)
	if err != nil || !u.Active {
		return c, u, false, err
	}
	return c, u, true, a.contacts.SeenContact(ctx, c.ID, in.SenderID, in.ChatID, now)
}

// turn is one message being answered.
type turn struct {
	*Assistant
	in      Inbound
	contact *domain.Contact
	user    domain.User
	ws      domain.Workspace
	chat    *chat
	today   domain.Date
	lang    domain.Lang
}

func (t *turn) remember(said, answered string) {
	c := t.chat
	if t.env.Now().Sub(c.last) > historyLife {
		c.history = nil
	}
	c.last = t.env.Now()
	if said != "" {
		c.history = append(c.history, Turn{Text: said})
	}
	c.history = append(c.history, Turn{FromBot: true, Text: answered})
	if n := len(c.history) - historyLen; n > 0 {
		c.history = slices.Delete(c.history, 0, n)
	}
}

func (t *turn) answer(ctx context.Context) (Message, error) {
	switch {
	case t.in.Button != "":
		return t.button(ctx)
	case t.in.Image != nil:
		return t.image(ctx)
	case t.in.Unsupported:
		return Message{Text: t.lang.T("Saya baru bisa membaca teks dan gambar JPG/PNG/WebP. Untuk PDF, kirim screenshot-nya.")}, nil
	}
	return t.text(ctx, strings.TrimSpace(t.in.Text))
}

func (t *turn) image(ctx context.Context) (Message, error) {
	data, err := t.in.Image(ctx)
	if err != nil {
		return Message{Text: t.lang.T("Gambarnya gagal diunduh. Coba kirim lagi.")}, fmt.Errorf("download image: %w", err)
	}
	d, existed, err := t.docs.Upload(ctx, t.ws, t.user.ID, Upload{Source: t.in.Channel, ChatID: t.in.ChatID, Data: data, Caption: t.in.Text})
	if err != nil {
		return Message{}, err
	}
	if !existed {
		return Message{Text: t.lang.T("⏳ Sedang dibaca…")}, nil
	}
	switch {
	case d.Status == domain.DocRecorded:
		return Message{Text: t.lang.T("Gambar ini sudah pernah dicatat (%s), jadi tidak saya catat dua kali.", d.Code)}, nil
	case d.Status == domain.DocWaiting && d.Source == t.in.Channel && d.ChatID == t.in.ChatID:
		return documentMessage(t.lang, d), nil
	case d.Status == domain.DocWaiting:
		return Message{Text: t.lang.T("Gambar ini sudah dikirim lewat jalur lain dan menunggu jawaban di panel web (%s).", d.Code)}, nil
	}
	return Message{Text: t.lang.T("Gambar ini sudah masuk dan sedang dibaca (%s).", d.Code)}, nil
}

func (t *turn) button(ctx context.Context) (Message, error) {
	parts := strings.Split(t.in.Button, "|")
	switch {
	case t.in.Button == ButtonUnread:
		m, err := t.listPending(ctx)
		m.Text = t.lang.T("Pilihanmu di polling tidak terbaca.") + "\n\n" + m.Text
		return m, err
	case len(parts) == 3 && parts[0] == "doc":
		return t.decideDocument(ctx, parts[1], answer{Kind: domain.Kind(parts[2]), Discard: parts[2] == "discard"})
	case len(parts) == 3 && parts[0] == "draft":
		d := t.draft()
		if d == nil || d.Code != parts[1] {
			return Message{Text: t.lang.T("Pertanyaan ini sudah tidak berlaku.")}, nil
		}
		return t.decideDraft(ctx, *d, answer{Kind: domain.Kind(parts[2]), Discard: parts[2] == "discard"})
	case len(parts) == 2 && parts[0] == "undo":
		return t.undo(ctx, parts[1])
	case len(parts) == 2 && parts[0] == "goal":
		return t.undoGoal(ctx, parts[1], "")
	case len(parts) == 3 && parts[0] == "saved":
		return t.undoGoal(ctx, parts[1], parts[2])
	case len(parts) == 2 && parts[0] == "book":
		return t.switchBook(ctx, parts[1])
	}
	return Message{Text: t.lang.T("Tombol ini sudah tidak berlaku.")}, nil
}

func (t *turn) text(ctx context.Context, text string) (Message, error) {
	if len(text) > 2000 {
		return Message{Text: t.lang.T("Pesannya terlalu panjang. Kirim lebih singkat, ya.")}, nil
	}
	words := orderedWords(text)
	if len(words) == 0 {
		return helpMessage(t.lang, t.ws), nil
	}
	if len(words) == 1 {
		switch words[0] {
		case "bantuan", "help", "start", "menu", "halo", "hai", "hi", "hello", "p":
			return helpMessage(t.lang, t.ws), nil
		case "english", "inggris":
			return t.speak(ctx, domain.English)
		case "indonesia", "indonesian":
			return t.speak(ctx, domain.Indonesian)
		case "tunggu", "pending", "menunggu", "waiting":
			return t.listPending(ctx)
		}
	}
	if len(words) == 2 && (words[0] == "bahasa" || words[0] == "language") {
		return t.speak(ctx, map[bool]domain.Lang{true: domain.English, false: domain.Indonesian}[words[1] == "inggris" || words[1] == "english"])
	}
	if m := bookCommand.FindStringSubmatch(text); m != nil && len(domain.FindMoney(text)) == 0 {
		return t.book(ctx, strings.TrimSpace(m[1]))
	}

	if m, handled, err := t.goal(ctx, text); handled || err != nil {
		return m, err
	}
	if ans, ok := parseAnswer(text); ok {
		if m, handled, err := t.decide(ctx, ans); handled || err != nil {
			return m, err
		}
	}
	if slices.Contains([]string{"batal", "undo", "cancel", "batalkan", "hapus terakhir", "batalkan terakhir", "hapus yang terakhir"}, strings.Join(words, " ")) {
		if d := t.draft(); d != nil {
			return t.decideDraft(ctx, *d, answer{Discard: true})
		}
		return t.undo(ctx, "")
	}

	if period, isReport, complete := parseReport(text); isReport {
		if complete || t.llm == nil {
			return t.report(ctx, period)
		}
		return t.ask(ctx, text, func() (Message, error) { return t.report(ctx, period) })
	}

	p, hasMoney := parseEntries(text, t.ws, t.today)
	if !hasMoney {
		return t.ask(ctx, text, func() (Message, error) {
			return Message{Text: t.lang.T("Saya belum paham maksudnya.") + "\n\n" + t.lang.T(domain.HelpText)}, nil
		})
	}
	if p.Unsure {
		return t.ask(ctx, text, func() (Message, error) { return t.confirm(ctx, p) })
	}
	return t.confirm(ctx, p)
}

// bookCommand leaves "beli buku 50rb" and "books 50k" alone: with an amount
// it is an entry.
var bookCommand = regexp.MustCompile(`(?i)^\s*(?:(?:ganti|switch|change)\s+)?(?:buku|books?)\b([^,.]{0,60})$`)

// speak switches the person's language, in the panel too.
func (t *turn) speak(ctx context.Context, l domain.Lang) (Message, error) {
	if err := t.accounts.SetLanguage(ctx, t.user.ID, l); err != nil {
		return Message{}, err
	}
	return Message{Text: l.T("👍 Sekarang saya pakai bahasa Indonesia.")}, nil
}

// confirm records the entries if the rules are sure and each says income or
// expense. Otherwise it asks: "mau beli motor 20jt" needs a yes.
func (t *turn) confirm(ctx context.Context, p parsed) (Message, error) {
	switch {
	case !p.Unsure && !slices.ContainsFunc(p.Entries, func(e Entry) bool { return e.Kind == "" }):
		return t.record(ctx, p.Entries...)
	case len(p.Entries) == 1:
		return t.askKind(ctx, p.Entries[0])
	}
	return Message{Text: t.lang.T("Ada beberapa jumlah dan saya belum yakin maksudnya. Kirim satu per satu, misalnya:\nmasuk 50rb jual kopi\nkeluar 20rb beli gula")}, nil
}

func (t *turn) askKind(ctx context.Context, e Entry) (Message, error) {
	d := domain.Draft{Code: shortCode(), Amount: e.Amount, Description: e.Description, Category: e.Category, Date: e.Date, ExpiresAt: t.env.Now().Add(draftLife)}
	t.contact.Draft = &d
	return draftMessage(t.lang, d), t.contacts.UpdateContact(ctx, *t.contact)
}

func (t *turn) record(ctx context.Context, entries ...Entry) (Message, error) {
	list, err := t.ledger.Add(ctx, t.ws, t.user.ID, t.in.Channel, entries...)
	if err != nil {
		return Message{}, err
	}
	return recordedMessage(t.lang, t.ws, list...), nil
}

// draft returns the open chat question, if it has not expired.
func (t *turn) draft() *domain.Draft {
	if d := t.contact.Draft; d != nil && t.env.Now().Before(d.ExpiresAt) {
		return d
	}
	return nil
}

// decide applies "1", "keluar K7Q" and so on to what is waiting in this
// chat. handled is false if nothing is.
func (t *turn) decide(ctx context.Context, ans answer) (_ Message, handled bool, _ error) {
	docs, err := t.docs.WaitingInChat(ctx, t.ws, t.in.Channel, t.in.ChatID)
	if err != nil {
		return Message{}, false, err
	}
	draft := t.draft()
	if ans.Code != "" {
		docs = slices.DeleteFunc(docs, func(d domain.Document) bool { return d.Code != ans.Code })
		if draft != nil && draft.Code != ans.Code {
			draft = nil
		}
		if len(docs) == 0 && draft == nil {
			return Message{Text: t.lang.T("Tidak ada yang menunggu dengan kode %s.", ans.Code)}, true, nil
		}
	} else if ans.Amount > 0 {
		// "keluar 52rb" fills in an amount that could not be read. If none
		// is missing, it is a new entry.
		draft = nil
		docs = slices.DeleteFunc(docs, func(d domain.Document) bool { return d.Reading.AmountFor(domain.Expense) > 0 })
	}
	n := len(docs)
	if draft != nil {
		n++
	}
	switch {
	case n == 0:
		if bare := ans.Amount == 0 && !ans.Discard; bare {
			return Message{Text: t.lang.T("Tidak ada yang sedang menunggu jawaban.")}, true, nil
		}
		return Message{}, false, nil
	case n > 1:
		m, err := t.listPending(ctx)
		return m, true, err
	case draft != nil:
		m, err := t.decideDraft(ctx, *draft, ans)
		return m, true, err
	}
	m, err := t.decideDocument(ctx, docs[0].ID, ans)
	return m, true, err
}

func (t *turn) decideDraft(ctx context.Context, d domain.Draft, ans answer) (Message, error) {
	t.contact.Draft = nil
	if err := t.contacts.UpdateContact(ctx, *t.contact); err != nil {
		return Message{}, err
	}
	if ans.Discard {
		return Message{Text: t.lang.T("Oke, tidak dicatat.")}, nil
	}
	e := Entry{Kind: ans.Kind, Amount: d.Amount, Description: d.Description, Category: d.Category, Date: d.Date}
	if ans.Amount > 0 {
		e.Amount = ans.Amount
	}
	return t.record(ctx, e)
}

func (t *turn) decideDocument(ctx context.Context, id string, ans answer) (Message, error) {
	if ans.Discard {
		d, err := t.docs.Discard(ctx, t.ws, id)
		if err != nil {
			return Message{}, err
		}
		return Message{Text: t.lang.T("🗑 Dokumen %s dibuang, tidak dicatat.", d.Code)}, nil
	}
	tx, err := t.docs.Record(ctx, t.ws, t.user.ID, id, Decision{Entry: Entry{Kind: ans.Kind, Amount: ans.Amount}, Lang: t.lang})
	if err != nil {
		return Message{}, err
	}
	return recordedMessage(t.lang, t.ws, tx), nil
}

func (t *turn) listPending(ctx context.Context) (Message, error) {
	docs, err := t.docs.WaitingInChat(ctx, t.ws, t.in.Channel, t.in.ChatID)
	if err != nil {
		return Message{}, err
	}
	var lines []string
	for _, d := range docs {
		name := d.Reading.Describe(domain.Expense, t.lang)
		if name == "" {
			name = t.lang.T("Dokumen")
		}
		amount := t.lang.T("jumlah belum terbaca")
		if n := d.Reading.AmountFor(domain.Expense); n > 0 {
			amount = domain.Rupiah(n)
		}
		lines = append(lines, fmt.Sprintf("%s · %s · %s", d.Code, name, amount))
	}
	if d := t.draft(); d != nil {
		lines = append(lines, fmt.Sprintf("%s · %s · %s", d.Code, d.Description, domain.Rupiah(d.Amount)))
	}
	if len(lines) == 0 {
		return Message{Text: t.lang.T("Tidak ada yang menunggu jawaban.")}, nil
	}
	code := strings.Fields(lines[0])[0]
	return Message{Text: t.lang.T("⏳ Menunggu jawaban:") + "\n" + strings.Join(lines, "\n") + "\n\n" +
		t.lang.T("Jawab dengan kodenya, misalnya: \"masuk %s\", \"keluar %s\" atau \"buang %s\"", code, code, code)}, nil
}

// undo deletes one entry: the given one, or the last that this person made
// on this channel in the past day, money for a goal and new goals included.
func (t *turn) undo(ctx context.Context, id string) (Message, error) {
	if id == "" {
		since := t.env.Now().Add(-24 * time.Hour)
		last, err := t.ledger.repo.LatestTransactionBy(ctx, t.ws.ID, t.user.ID, t.in.Channel, since)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return Message{}, err
		}
		// Ids sort by time, and "" is before all of them.
		e, eErr := t.goals.repo.LatestGoalEntryBy(ctx, t.ws.ID, t.user.ID, t.in.Channel, since)
		if eErr != nil && !errors.Is(eErr, domain.ErrNotFound) {
			return Message{}, eErr
		}
		g, gErr := t.goals.repo.LatestGoalBy(ctx, t.ws.ID, t.user.ID, t.in.Channel, since)
		if gErr != nil && !errors.Is(gErr, domain.ErrNotFound) {
			return Message{}, gErr
		}
		switch {
		case e.ID > last.ID && e.ID > g.ID:
			return t.undoGoal(ctx, e.GoalID, e.ID)
		case g.ID > last.ID:
			return t.undoGoal(ctx, g.ID, "")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return Message{Text: t.lang.T("Tidak ada catatan dari chat ini dalam 24 jam terakhir.")}, nil
		}
		id = last.ID
	}
	tx, err := t.ledger.Delete(ctx, t.ws, id)
	if errors.Is(err, domain.ErrNotFound) {
		return Message{Text: t.lang.T("Catatan itu sudah tidak ada.")}, nil
	}
	if err != nil {
		return Message{}, err
	}
	m := Message{Text: t.lang.T("↩️ Dibatalkan: %s", transactionLine(t.lang, tx))}
	if tx.DocumentID != "" {
		d, err := t.docs.Get(ctx, t.ws, tx.DocumentID)
		if err != nil {
			return m, err
		}
		m.Text += "\n\n" + t.lang.T("Dokumennya (%s) menunggu jawaban lagi.", d.Code)
		m.Question = question(t.lang, d.Code, documentAmount(d.Reading))
		m.Hint = t.lang.T("Balas 1 = pemasukan, 2 = pengeluaran, 3 = buang.")
		m.Buttons = questionButtons(t.lang, "doc|"+d.ID)
	}
	return m, nil
}

func (t *turn) report(ctx context.Context, period string) (Message, error) {
	p, title := periodDays(period, t.today)
	r, err := t.ledger.Report(ctx, t.ws, p)
	if err != nil {
		return Message{}, err
	}
	return reportMessage(t.lang, t.ws, title, r), nil
}

// book lists the person's workspaces, or switches to one by number or name.
func (t *turn) book(ctx context.Context, want string) (Message, error) {
	list, err := t.accounts.UserWorkspaces(ctx, t.user.ID)
	if err != nil {
		return Message{}, err
	}
	m := Message{Text: t.lang.T("📒 Buku kamu:"), Hint: t.lang.T("Ganti dengan membalas, misalnya: buku 2")}
	for i, w := range list {
		if want != "" && (strings.EqualFold(w.Name, want) || strconv.Itoa(i+1) == want) {
			return t.switchBook(ctx, w.ID)
		}
		mark := ""
		if w.ID == t.ws.ID {
			mark = " ✓"
		}
		m.Text += fmt.Sprintf("\n%d. %s%s", i+1, w.Badge(), mark)
		m.Buttons = append(m.Buttons, []Button{{w.Badge() + mark, "book|" + w.ID}})
	}
	if want != "" {
		m.Text = t.lang.T("Buku \"%s\" tidak ada.", want) + "\n\n" + m.Text
	}
	return m, nil
}

func (t *turn) switchBook(ctx context.Context, id string) (Message, error) {
	w, err := t.accounts.Workspace(ctx, t.user.ID, id)
	if err != nil {
		return Message{}, err
	}
	t.contact.WorkspaceID, t.contact.Draft = w.ID, nil
	if err := t.contacts.UpdateContact(ctx, *t.contact); err != nil {
		return Message{}, err
	}
	return Message{Text: t.lang.T("📒 Sekarang mencatat di: %s", w.Badge())}, nil
}

// ask gives a message the rules did not fully understand to the language
// model. Without one, or if it fails, fallback answers.
func (t *turn) ask(ctx context.Context, text string, fallback func() (Message, error)) (Message, error) {
	if t.llm == nil {
		return fallback()
	}
	month, err := t.ledger.Report(ctx, t.ws, domain.MonthOf(t.today))
	if err != nil {
		return Message{}, err
	}
	goals, err := t.goals.List(ctx, t.ws)
	if err != nil {
		return Message{}, err
	}
	q := Question{Lang: t.lang, Text: text, Today: t.today, Workspace: t.ws, Report: month, Goals: goals}
	if t.env.Now().Sub(t.chat.last) <= historyLife {
		q.History = slices.Clone(t.chat.history)
	}
	got, err := t.llm.Interpret(ctx, q)
	if err != nil {
		t.log.WarnContext(ctx, "language model", "err", err)
		return fallback()
	}
	switch got.Intent {
	case IntentReport:
		return t.report(ctx, got.Period)
	case IntentUndo:
		return t.undo(ctx, "")
	case IntentRecord:
		return t.recordInterpreted(ctx, text, got.Entries, fallback)
	}
	if strings.TrimSpace(got.Reply) == "" {
		return fallback()
	}
	return Message{Text: got.Reply}, nil
}

// recordInterpreted records what the language model understood, but only
// amounts that are really in the message. For anything else the person has
// to confirm.
func (t *turn) recordInterpreted(ctx context.Context, text string, entries []Entry, fallback func() (Message, error)) (Message, error) {
	if len(entries) == 0 || len(entries) > 20 {
		return fallback()
	}
	written := map[int64]int{}
	for _, m := range domain.FindMoney(text) {
		written[m.Amount]++
	}
	sure := true
	for i := range entries {
		e := &entries[i]
		if e.Amount <= 0 || e.Amount > domain.MaxAmount {
			return fallback()
		}
		if e.Date == "" || e.Date > t.today || e.Date < t.today.Add(-366) {
			e.Date = t.today
		}
		written[e.Amount]--
		sure = sure && e.Kind.Valid() && written[e.Amount] >= 0
	}
	switch {
	case sure:
		return t.record(ctx, entries...)
	case len(entries) == 1:
		return t.askKind(ctx, entries[0])
	}
	return Message{Text: t.lang.T("Saya belum yakin dengan jumlahnya. Kirim satu per satu dengan angka, misalnya: beli kopi 25rb")}, nil
}
