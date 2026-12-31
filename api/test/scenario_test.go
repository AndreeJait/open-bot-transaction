// Package test runs the use cases against a real PostgreSQL. Set
// TEST_POSTGRES_URL to an empty database that the tests may wipe:
//
//	TEST_POSTGRES_URL=postgres://app:app@localhost:5432/app_test?sslmode=disable go test ./test/
package test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/AndreeJait/go-corekit/id"
	"github.com/AndreeJait/go-corekit/sql/migrate"
	pg "github.com/AndreeJait/go-corekit/sql/postgres"

	"github.com/AndreeJait/open-bot-transaction/api/db"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/files"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/password"
	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/outbound/postgres"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		fmt.Println("skipped: TEST_POSTGRES_URL is not set")
		os.Exit(0)
	}
	ctx := context.Background()
	var err error
	if pool, err = pg.Open(ctx, pg.Config{URL: url, MaxConns: 10}); err != nil {
		panic(err)
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	mig, err := migrate.New(sqlDB, migrate.Postgres, db.Migrations, migrate.WithDir("migrations"))
	if err != nil {
		panic(err)
	}
	if err := mig.Up(ctx); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// outbox records what the bot says.
type outbox struct {
	mu   sync.Mutex
	sent []service.Message
	down bool
}

func (o *outbox) Send(_ context.Context, _ domain.Channel, _ string, m service.Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.down {
		return errors.New("gateway down")
	}
	o.sent = append(o.sent, m)
	return nil
}

type reader struct {
	reading domain.Reading
	err     error
}

func (r *reader) Read(context.Context, []byte, string) (domain.Reading, error) {
	return r.reading, r.err
}

type model struct {
	got    service.Question
	answer service.Interpretation
	err    error
}

func (m *model) Interpret(_ context.Context, q service.Question) (service.Interpretation, error) {
	m.got = q
	return m.answer, m.err
}

type world struct {
	t         *testing.T
	now       time.Time
	accounts  *service.Accounts
	ledger    *service.Ledger
	docs      *service.Documents
	goals     *service.Goals
	bot       *service.Assistant
	out       *outbox
	ocr       *reader
	user      domain.User
	shop, own domain.Workspace
	seq       int
}

const phone = "6281234567890"

func newWorld(t *testing.T, llm service.Interpreter) *world {
	t.Helper()
	ctx := t.Context()
	if _, err := pool.Exec(ctx, "TRUNCATE users, workspaces, contacts, unknown_senders, inbound_messages, documents, transactions CASCADE"); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, now: time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC), out: &outbox{}, ocr: &reader{}}
	env := service.Env{Now: func() time.Time { return w.now }, NewID: id.New}
	txm := pg.NewTxManager(pool)
	store := postgres.New(txm)
	dir, err := files.Open(t.TempDir())
	must(t, err)
	w.accounts, err = service.NewAccounts(store, store, txm, password.New(), env)
	must(t, err)
	log := slog.New(slog.DiscardHandler)
	w.ledger = service.NewLedger(store, store, txm, env)
	w.docs = service.NewDocuments(store, w.ledger, store, txm, dir, w.ocr, w.out, env, log)
	w.goals = service.NewGoals(store, store, txm, w.out, env, log)
	w.bot = service.NewAssistant(w.accounts, store, w.ledger, w.docs, w.goals, w.out, llm, env, log)
	_, err = w.accounts.Bootstrap(ctx, "admin@example.com", "rahasia-sekali")
	must(t, err)
	w.user, err = w.accounts.CreateUser(ctx, service.NewUser{User: domain.User{Name: "Budi", Phone: "0812-3456-7890"}, Password: "kata-sandi-budi",
		WorkspaceName: "Toko Maju", WorkspaceKind: domain.Merchant})
	must(t, err)
	list, err := w.accounts.UserWorkspaces(ctx, w.user.ID)
	must(t, err)
	w.shop = list[0]
	w.own, err = w.accounts.CreateWorkspace(ctx, domain.Workspace{Name: "Pribadi", Kind: domain.Personal, DailyDocLimit: 50})
	must(t, err)
	must(t, w.accounts.AddMember(ctx, w.own.ID, w.user.ID))
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) allow(ws domain.Workspace) domain.Contact {
	w.t.Helper()
	c, err := w.accounts.SaveContact(w.t.Context(), domain.Contact{Channel: domain.WhatsApp, Handle: "0812 3456 7890", UserID: w.user.ID, WorkspaceID: ws.ID})
	must(w.t, err)
	return c
}

// say sends a message and returns everything the bot answered.
func (w *world) say(in service.Inbound) string {
	w.t.Helper()
	w.seq++
	if in.MessageID == "" {
		in.MessageID = fmt.Sprint("m", w.seq)
	}
	if in.Channel == "" {
		in.Channel, in.SenderID, in.ChatID = domain.WhatsApp, phone, phone
	}
	w.out.sent = nil
	must(w.t, w.bot.Handle(w.t.Context(), in))
	return w.said()
}

func (w *world) said() string {
	parts := []string{}
	for _, m := range w.out.sent {
		parts = append(parts, m.Body())
	}
	return strings.Join(parts, "\n---\n")
}

func (w *world) text(s string) string { w.t.Helper(); return w.say(service.Inbound{Text: s}) }

func picture(n int) []byte {
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	img.SetGray(n%8, n/8%8, color.Gray{Y: uint8(1 + n)}) //nolint:gosec // small
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// photo sends an image, lets the OCR read it, and returns the bot's question.
func (w *world) photo(n int, caption string, r domain.Reading) string {
	w.t.Helper()
	w.ocr.reading = r
	w.say(service.Inbound{Text: caption, Image: func(context.Context) ([]byte, error) { return picture(n), nil }})
	w.out.sent = nil
	_, err := w.docs.ProcessNext(w.t.Context())
	must(w.t, err)
	return w.said()
}

func (w *world) report(ws domain.Workspace) domain.Report {
	w.t.Helper()
	r, err := w.ledger.Report(w.t.Context(), ws, domain.MonthOf("2026-12-30"))
	must(w.t, err)
	return r
}

func (w *world) want(ws domain.Workspace, income, expense int64) {
	w.t.Helper()
	if r := w.report(ws); r.Income.Amount != income || r.Expense.Amount != expense {
		w.t.Fatalf("%s: income %d expense %d, want %d %d", ws.Name, r.Income.Amount, r.Expense.Amount, income, expense)
	}
}

func contains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, s := range wants {
		if !strings.Contains(got, s) {
			t.Fatalf("answer lacks %q:\n%s", s, got)
		}
	}
}

func n(v int64) *int64 { return &v }

var slip = domain.Reading{Provider: "BCA", Reference: "FT24120612345", Sender: "ANI", Receiver: "BUDI", Amount: n(50000), Fee: n(2500), Total: n(52500), Date: "2026-12-29"}

var code = regexp.MustCompile(`kode ([A-Z][2-9][A-Z])`)

func TestStrangersGetNoAnswer(t *testing.T) {
	w := newWorld(t, nil)
	fetched := false
	in := service.Inbound{Channel: domain.WhatsApp, SenderID: "628999", ChatID: "628999", SenderName: "X", Text: "beli kopi 25rb",
		Image: func(context.Context) ([]byte, error) { fetched = true; return nil, nil }}
	if got := w.say(in); got != "" || fetched {
		t.Fatalf("answered a stranger: %q, fetched=%v", got, fetched)
	}
	in.MessageID = ""
	w.say(in)
	list, err := w.accounts.ListUnknownSenders(t.Context())
	must(t, err)
	if len(list) != 1 || list[0].MessageCount != 2 {
		t.Fatalf("unknown senders = %+v", list)
	}
	// Blocked contacts and switched-off users are strangers too.
	c := w.allow(w.own)
	c.Active = false
	_, err = w.accounts.SaveContact(t.Context(), c)
	must(t, err)
	if got := w.text("halo"); got != "" {
		t.Fatalf("answered a blocked contact: %q", got)
	}
	c.Active = true
	_, err = w.accounts.SaveContact(t.Context(), c)
	must(t, err)
	w.user.Active = false
	_, err = w.accounts.UpdateUser(t.Context(), w.user)
	must(t, err)
	if got := w.text("halo"); got != "" {
		t.Fatalf("answered a switched-off user: %q", got)
	}
}

// A user name on the whitelist belongs to the first account that uses it.
func TestUsernameIsPinned(t *testing.T) {
	w := newWorld(t, nil)
	_, err := w.accounts.SaveContact(t.Context(), domain.Contact{Channel: domain.Telegram, Handle: "BudiJaya", UserID: w.user.ID, WorkspaceID: w.own.ID})
	must(t, err)
	tg := func(id, name string) string {
		return w.say(service.Inbound{Channel: domain.Telegram, SenderID: id, Username: name, ChatID: id, Text: "halo"})
	}
	contains(t, tg("111111", "budijaya"), "Buku aktif: 🟪 Pribadi")
	contains(t, tg("111111", "renamed"), "Buku aktif")
	if got := tg("222222", "budijaya"); got != "" {
		t.Fatalf("the name's next owner got in: %q", got)
	}
}

// A vote can be unreadable, and people change their vote.
func TestPollAnswers(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	first := code.FindStringSubmatch(w.photo(1, "", slip))[1]
	asked := w.out.sent[0]
	contains(t, w.say(service.Inbound{Button: service.ButtonUnread}), "tidak terbaca", "Menunggu jawaban", "keluar "+first)
	contains(t, w.say(service.Inbound{Button: asked.Buttons[0][1].Data}), "Tercatat", "Pengeluaran Rp52.500")
	w.say(service.Inbound{Button: asked.Buttons[0][0].Data}) // the first vote counts
	w.want(w.shop, 0, 52500)
	contains(t, w.text("batal"), "menunggu jawaban lagi", first+" ini pemasukan atau pengeluaran?")
	w.want(w.shop, 0, 0)

	// The database keeps polls and forgets old ones.
	store := postgres.New(pg.NewTxManager(pool))
	must(t, store.SavePoll(t.Context(), "P1", map[string]string{"⬇️ Masuk": "doc|1|income"}, w.now))
	if got, err := store.Poll(t.Context(), "P1"); err != nil || got["⬇️ Masuk"] != "doc|1|income" {
		t.Fatal(got, err)
	}
	must(t, store.CleanUp(t.Context(), w.now.AddDate(0, 0, 91)))
	if _, err := store.Poll(t.Context(), "P1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestPersonalChat(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.own)
	contains(t, w.text("beli kopi 25rb"), "Pengeluaran Rp25.000 · Makan & Minum", "Beli kopi")
	contains(t, w.text("gaji 5 juta"), "Pemasukan Rp5.000.000 · Gaji")
	contains(t, w.text("nasi padang 20rb dan parkir 2rb"), "Rp20.000", "Rp2.000")
	w.want(w.own, 5000000, 47000)
	contains(t, w.text("laporan bulan ini"), "Pemasukan: Rp5.000.000 (1)", "Pengeluaran: Rp47.000 (3)", "Selisih: Rp4.953.000")
	contains(t, w.text("berapa pengeluaran minggu ini?"), "Minggu ini", "Rp47.000")
	contains(t, w.text("kemarin bensin 30rb"), "29 Des 2026", "Transportasi")
	contains(t, w.text("batal"), "Dibatalkan", "Rp30.000")
	w.want(w.own, 5000000, 47000)
	contains(t, w.text("masuk 100rb dari ibu"), "Pemasukan Rp100.000")

	// Plans and questions are never recorded without a yes.
	for _, s := range []string{"mau beli motor 20jt", "kalau nabung 50rb sehari gimana?", "ga jadi beli baju 100rb"} {
		contains(t, w.text(s), "pemasukan atau pengeluaran?")
		w.want(w.own, 5100000, 47000)
	}
	contains(t, w.text("3"), "tidak dicatat")
	contains(t, w.text("1"), "Tidak ada yang sedang menunggu")
	contains(t, w.text("dari 50rb jadi 40rb"), "satu per satu")
	w.want(w.own, 5100000, 47000)
}

// In a shop "kopi 25rb" may be a sale or a purchase.
func TestMerchantTextAsks(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	contains(t, w.text("kopi 25rb"), "pemasukan atau pengeluaran?")
	w.want(w.shop, 0, 0)
	contains(t, w.text("1"), "Pemasukan Rp25.000")
	contains(t, w.text("jual 3 kaos @75rb"), "Pemasukan Rp225.000 · Penjualan")
	contains(t, w.text("bayar gaji karyawan 2jt"), "Pengeluaran Rp2.000.000 · Gaji Karyawan")
	contains(t, w.text("transfer dari Ani 100rb"), "Pemasukan Rp100.000")
	w.want(w.shop, 350000, 2000000)
}

func TestSlipAsksThenRecords(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	q := w.photo(1, "", slip)
	contains(t, q, "🧾 Slip BCA · Rp52.500\nANI → BUDI\nRp50.000 + admin Rp2.500\n29 Des 2026 · kode ", "ini pemasukan atau pengeluaran?")
	w.want(w.shop, 0, 0)
	if r := w.report(w.shop); r.Waiting != 1 {
		t.Fatalf("waiting = %d", r.Waiting)
	}
	contains(t, w.text("1"), "Pemasukan Rp50.000", "Transfer dari ANI", "29 Des 2026") // without the payer's fee
	w.want(w.shop, 50000, 0)

	// Wrong answer: undo asks again.
	contains(t, w.text("batal"), "Dibatalkan", "menunggu jawaban lagi")
	contains(t, w.text("2"), "Pengeluaran Rp52.500", "Transfer ke BUDI")
	w.want(w.shop, 0, 52500)

	// The same image is not recorded twice; the same reference warns.
	contains(t, w.say(service.Inbound{Image: func(context.Context) ([]byte, error) { return picture(1), nil }}), "sudah pernah dicatat")
	contains(t, w.photo(2, "masuk", slip), "sudah pernah dikirim", "pemasukan atau pengeluaran?")
	w.want(w.shop, 0, 52500)
	contains(t, w.text("buang"), "dibuang")
}

func TestTwoWaitingNeedACode(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	first := code.FindStringSubmatch(w.photo(1, "", slip))[1]
	receipt := domain.Reading{Merchant: "Toko Grosir", Total: n(80000), Items: []domain.Item{{Name: "Gula", Qty: n(2), Price: n(80000)}}, ReviewReasons: []string{"provider_not_verified"}}
	second := code.FindStringSubmatch(w.photo(2, "", receipt))[1]
	if first == second {
		t.Skip("same random code")
	}
	contains(t, w.text("1"), "Menunggu jawaban", first, second)
	w.want(w.shop, 0, 0)
	contains(t, w.text("keluar "+strings.ToLower(second)), "Toko Grosir", "Rp80.000", "Belanja")
	contains(t, w.text("masuk"), "Rp50.000")
	w.want(w.shop, 50000, 80000)
	if r := w.report(w.shop); len(r.Items) != 1 || r.Items[0].Qty != 2 || r.Items[0].Kind != domain.Expense {
		t.Fatalf("items = %+v", r.Items)
	}
}

func TestUnreadableAmount(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	contains(t, w.photo(1, "masuk", domain.Reading{Merchant: "Warung", ReviewReasons: []string{"amount_missing"}}), "Jumlah tidak terbaca", "keluar 52rb")
	contains(t, w.text("keluar 52rb"), "Pengeluaran Rp52.000", "Warung")
	contains(t, w.text("keluar 10rb"), "Pengeluaran Rp10.000") // nothing waits now: a new entry
	w.want(w.shop, 0, 62000)
}

func TestCaptionAnswers(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	r := slip
	r.Reference = "OTHER12345"
	contains(t, w.photo(1, "masuk DP pesanan kue", r), "Tercatat", "Pemasukan Rp50.000", "DP pesanan kue")
	w.want(w.shop, 50000, 0)
}

func TestRepeatedWebhookAndDoubleTap(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.own)
	in := service.Inbound{Channel: domain.WhatsApp, SenderID: phone, ChatID: phone, MessageID: "same", Text: "beli kopi 25rb"}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = w.bot.Handle(context.Background(), in) })
	}
	wg.Wait()
	w.want(w.own, 0, 25000)

	w.photo(1, "", slip)
	docs, err := w.docs.List(t.Context(), w.own, nil, "", 10)
	must(t, err)
	for i := range 10 {
		wg.Go(func() {
			_ = w.bot.Handle(context.Background(), service.Inbound{Channel: domain.WhatsApp, SenderID: phone, ChatID: phone, MessageID: fmt.Sprint("tap", i), Button: "doc|" + docs[0].ID + "|expense"})
		})
		wg.Go(func() { // and from the web at the same time
			_, _ = w.docs.Record(context.Background(), w.own, w.user.ID, docs[0].ID, service.Decision{Entry: service.Entry{Kind: domain.Expense}})
		})
	}
	wg.Wait()
	w.want(w.own, 0, 77500)
}

func TestDailyLimitHoldsUnderLoad(t *testing.T) {
	w := newWorld(t, nil)
	w.shop.DailyDocLimit = 3
	_, err := w.accounts.UpdateWorkspace(t.Context(), w.shop)
	must(t, err)
	var wg sync.WaitGroup
	var mu sync.Mutex
	good, limited := 0, 0
	for i := range 10 {
		wg.Go(func() {
			_, _, err := w.docs.Upload(context.Background(), w.shop, w.user.ID, service.Upload{Source: domain.Web, Data: picture(i)})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				good++
			} else if errors.Is(err, domain.ErrLimited) {
				limited++
			}
		})
	}
	wg.Wait()
	if good != 3 || limited != 7 {
		t.Fatalf("good %d limited %d", good, limited)
	}
	w.now = w.now.Add(8 * time.Hour) // 01:00 WIB, the next day
	if _, _, err := w.docs.Upload(t.Context(), w.shop, w.user.ID, service.Upload{Source: domain.Web, Data: picture(20)}); err != nil {
		t.Fatalf("after midnight: %v", err)
	}
}

func TestOCRDownThenUp(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	w.ocr.err = errors.New("connection refused")
	w.photo(1, "", slip)
	if w.said() != "" {
		t.Fatalf("spoke too early: %s", w.said())
	}
	w.now = w.now.Add(time.Minute)
	w.ocr.err = nil
	did, err := w.docs.ProcessNext(t.Context())
	must(t, err)
	if !did {
		t.Fatal("not tried again")
	}
	contains(t, w.said(), "Slip BCA")
	w.ocr.err = fmt.Errorf("%w: broken", domain.ErrInvalid)
	contains(t, w.photo(2, "", slip), "tidak bisa dibaca")
}

func TestLedgersAreSeparate(t *testing.T) {
	w := newWorld(t, nil)
	ctx := t.Context()
	other, err := w.accounts.CreateUser(ctx, service.NewUser{User: domain.User{Name: "Eve", Email: "eve@example.com", IsAdmin: true}, Password: "kata-sandi-eve",
		WorkspaceName: "Eve", WorkspaceKind: domain.Personal})
	must(t, err)
	if _, err := w.accounts.Workspace(ctx, other.ID, w.shop.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("an admin opened someone's ledger: %v", err)
	}
	eves, err := w.accounts.UserWorkspaces(ctx, other.ID)
	must(t, err)
	list, err := w.ledger.Add(ctx, w.shop, w.user.ID, domain.Web, service.Entry{Kind: domain.Income, Amount: 1000})
	must(t, err)
	if _, err := w.ledger.Delete(ctx, eves[0], list[0].ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted across ledgers: %v", err)
	}
	d, _, err := w.docs.Upload(ctx, w.shop, w.user.ID, service.Upload{Source: domain.Web, Data: picture(1)})
	must(t, err)
	if _, _, err := w.docs.Image(ctx, eves[0], d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("read an image across ledgers: %v", err)
	}
	if _, err := w.docs.Discard(ctx, eves[0], d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("discarded across ledgers: %v", err)
	}
}

func TestLogin(t *testing.T) {
	w := newWorld(t, nil)
	ctx := t.Context()
	token, _, err := w.accounts.Login(ctx, "+62 812-3456-7890", "kata-sandi-budi")
	must(t, err)
	_, err = w.accounts.Authenticate(ctx, token)
	must(t, err)
	for _, c := range [][2]string{{"081234567890", "salah-salah-salah"}, {"nobody@example.com", "x"}} {
		if _, _, err := w.accounts.Login(ctx, c[0], c[1]); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("%v: %v", c, err)
		}
	}
	must(t, w.accounts.SetPassword(ctx, w.user.ID, "kata-sandi-baru"))
	if _, err := w.accounts.Authenticate(ctx, token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("old session still works: %v", err)
	}
	users, err := w.accounts.ListUsers(ctx)
	must(t, err)
	admin := users[0]
	admin.Active = false
	if _, err := w.accounts.UpdateUser(ctx, admin); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("switched off the last admin: %v", err)
	}
	if made, err := w.accounts.Bootstrap(ctx, "x@example.com", "rahasia-sekali"); made || err != nil {
		t.Fatalf("second bootstrap: %v %v", made, err)
	}
}

func TestLanguageModel(t *testing.T) {
	m := &model{}
	w := newWorld(t, m)
	w.allow(w.own)

	m.answer = service.Interpretation{Intent: service.IntentChat, Reply: "Coba sisihkan 10% dulu ya."}
	contains(t, w.text("gimana cara nabung?"), "sisihkan")
	w.text("terus gimana lagi?")
	if len(m.got.History) != 2 {
		t.Fatalf("history = %+v", m.got.History)
	}

	// The amount is in the message: recorded.
	m.answer = service.Interpretation{Intent: service.IntentRecord, Entries: []service.Entry{{Kind: domain.Expense, Amount: 50000, Description: "Makan"}}}
	contains(t, w.text("kemarin nggak jadi ke mall, cuma makan 50rb"), "Rp50.000")
	w.want(w.own, 0, 50000)

	// The model made the amount up, or read it from words: ask first.
	contains(t, w.text("tadi habis lima puluh ribu buat makan, kayaknya"), "pemasukan atau pengeluaran?")
	w.want(w.own, 0, 50000)
	contains(t, w.text("2"), "Tercatat")
	w.want(w.own, 0, 100000)

	// Simple entries do not need the model, and it may be down.
	m.err = errors.New("down")
	contains(t, w.text("beli teh 5rb"), "Rp5.000")
	contains(t, w.text("apa kabar kamu?"), "belum paham")
}

func TestEnglish(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	contains(t, w.text("english"), "I'll use English")
	contains(t, w.text("help"), "What I can do", "Active book: 🟦 Toko Maju")
	contains(t, w.text("sold 3 shirts @75k"), "Recorded in 🟦 Toko Maju", "Income Rp225.000 · Sales", "Date: 30 Dec 2026")
	contains(t, w.text("in 50k coffee beans"), "Income Rp50.000", "Coffee beans")
	contains(t, w.text("out 20k sugar"), "Expense Rp20.000", "Sugar")
	contains(t, w.text("coffee 25k"), "Is Rp25.000 (", ") income or expense?")
	contains(t, w.text("out"), "Expense Rp25.000 · Food & drink")
	w.want(w.shop, 275000, 45000)

	// The slip is read in the background, and still answered in English.
	r := slip
	r.ReviewReasons = []string{"amounts_do_not_add_up", "receiver_incomplete"}
	q := w.photo(1, "", r)
	contains(t, q, "Rp50.000 + fee Rp2.500", "ANI", "Amount plus fee is not the total", "Part of the receiver's name may be missing", "income or expense?")
	contains(t, w.text("pending"), "Waiting for an answer", "Answer with the code")
	contains(t, w.text("in"), "Income Rp50.000 · Transfer", "Transfer from ANI")
	contains(t, w.text("undo"), "Undone: ", "waits for an answer again")
	contains(t, w.text("discard"), "discarded, not recorded")
	contains(t, w.text("report this month"), "This month", "Income: Rp275.000 (2)", "Difference:", "Largest expenses")
	contains(t, w.text("how much did I spend this week?"), "This week")
	contains(t, w.text("books"), "Your books", "2. 🟪 Pribadi")
	contains(t, w.text("book 2"), "Now recording in: 🟪 Pribadi")
	contains(t, w.text("bought book 50k"), "Expense Rp50.000 · Education")
	contains(t, w.text("book 30k"), "Expense Rp30.000")
	contains(t, w.say(service.Inbound{Unsupported: true}), "I can read text")

	// The category is stored once, whatever the language.
	list, err := w.ledger.Add(t.Context(), w.shop, w.user.ID, domain.Web, service.Entry{Kind: domain.Expense, Amount: 1000, Category: "food & Drink"})
	must(t, err)
	if list[0].Category != "Makan & Minum" {
		t.Fatalf("category = %q", list[0].Category)
	}
	_, _, err = w.docs.Upload(t.Context(), w.shop, w.user.ID, service.Upload{Data: []byte("text")})
	if e, ok := errors.AsType[*domain.Error](err); !ok || !strings.Contains(e.In(domain.English), "PDF is not supported") {
		t.Fatalf("%v", err)
	}
	contains(t, w.text("bahasa indonesia"), "bahasa Indonesia")
	contains(t, w.text("bantuan"), "Yang bisa saya bantu")
}

func TestSwitchBook(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.shop)
	contains(t, w.text("buku"), "1. 🟦 Toko Maju ✓", "2. 🟪 Pribadi")
	contains(t, w.text("buku 2"), "Pribadi")
	w.text("kopi 25rb")
	w.want(w.own, 0, 25000)
	w.want(w.shop, 0, 0)
}

func TestGoals(t *testing.T) {
	w := newWorld(t, nil)
	w.allow(w.own)
	contains(t, w.text("nabung 500rb"), "Belum ada target di 🟪 Pribadi")
	contains(t, w.text("target ke jepang"), "Berapa targetnya?")
	contains(t, w.text("i want target go to japan 25 million by dec 2027"), "Target baru di 🟪 Pribadi", "🎯 Japan · 0%", "Rp0 dari Rp25.000.000", "Tenggat: 31 Des 2027 (366 hari lagi)", "per bulan")
	contains(t, w.text("target japan 10jt"), "sudah ada")
	contains(t, w.text("nabung 5jt"), "Nabung Rp5.000.000 untuk Japan", "· 20%", "▓▓░░░░░░░░")
	contains(t, w.text("target motor 20jt"), "Belum ada tenggat")
	contains(t, w.text("nabung 500rb"), "yang mana?", "• Japan", "• Motor")
	contains(t, w.text("nabung 500rb korea"), "yang mana?")
	contains(t, w.text("saved 1jt japan"), "Rp6.000.000 dari Rp25.000.000", "24%")
	contains(t, w.text("ambil tabungan 7jt japan"), "Tabungan Japan baru Rp6.000.000")
	contains(t, w.text("ambil tabungan 1jt japan"), "Diambil Rp1.000.000 dari Japan", "20%")
	contains(t, w.text("target"), "Japan · 20%", "Motor · 0%")
	if got := w.text("berapa persen target japan sudah tercapai?"); !strings.Contains(got, "20%") || strings.Contains(got, "Motor") {
		t.Fatal(got)
	}
	contains(t, w.text("target penjualan 50jt"), "untuk menabung")
	w.want(w.own, 0, 0) // saving is not spending

	// "batal" takes back the last thing, whatever it was.
	w.text("beli kopi 25rb")
	w.text("nabung 2jt motor")
	contains(t, w.text("batal"), "Dibatalkan: Nabung Rp2.000.000 untuk Motor", "Motor · 0%")
	w.want(w.own, 0, 25000)
	contains(t, w.text("batal"), "Dibatalkan", "kopi")
	w.want(w.own, 0, 0)
	contains(t, w.text("batal"), "Diambil Rp1.000.000 dari Japan", "24%")
	contains(t, w.text("nabung 19jt japan"), "🎉 Target Japan tercapai!", "100%")

	// Other books neither see nor change it.
	list, err := w.goals.List(t.Context(), w.own)
	must(t, err)
	if other, _ := w.goals.List(t.Context(), w.shop); len(other) != 0 {
		t.Fatal("goal visible in another book")
	}
	if _, _, err := w.goals.Save(t.Context(), w.shop, w.user.ID, domain.Web, list[0].ID, 1000); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("saved into another book: %v", err)
	}

	// Taking out at the same moment never goes below zero.
	g, err := w.goals.Create(t.Context(), w.own, w.user.ID, domain.Web, service.NewGoal{Name: "Laptop", Target: 1000000, Saved: 300000})
	must(t, err)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _, _, _ = w.goals.Save(t.Context(), w.own, w.user.ID, domain.Web, g.ID, -100000) })
	}
	wg.Wait()
	list, err = w.goals.List(t.Context(), w.own)
	must(t, err)
	for _, x := range list {
		if x.ID == g.ID && x.Saved != 0 {
			t.Fatalf("saved = %d", x.Saved)
		}
	}
}

func TestGoalAlerts(t *testing.T) {
	w := newWorld(t, nil)
	w.now = time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC) // 10:00 WIB
	_, err := w.goals.Create(t.Context(), w.own, w.user.ID, domain.Web, service.NewGoal{Name: "Jepang", Target: 12000000, Deadline: "2027-12-27", Saved: 500000})
	must(t, err)
	check := func() string {
		t.Helper()
		w.out.sent = nil
		must(t, w.goals.SendAlerts(t.Context()))
		return w.said()
	}
	quiet := func(why string) {
		t.Helper()
		if got := check(); got != "" {
			t.Fatalf("%s: %s", why, got)
		}
	}
	w.allow(w.shop) // the contact writes to another book; alerts still come
	w.now = w.now.AddDate(0, 0, 30)
	quiet("never wrote to the bot")
	w.text("halo")
	contains(t, check(), "🔔 Pengingat target di 🟪 Pribadi", "🎯 Jepang · 4%", "Tertinggal Rp500.000", "nabung 500rb jepang", "stop alert")
	quiet("twice a day")
	w.now = w.now.AddDate(0, 0, 6)
	quiet("within a week")
	w.now = w.now.AddDate(0, 0, 1).Add(12 * time.Hour)
	quiet("at 22:00")
	w.now = w.now.Add(12 * time.Hour)
	w.out.down = true
	if err := w.goals.SendAlerts(t.Context()); err == nil {
		t.Fatal("no error although nobody was reached")
	}
	w.out.down = false
	contains(t, w.text("english"), "English")
	contains(t, check(), "Goal reminder for", "behind plan", "stop alerts")
	contains(t, w.text("stop alerts"), "no more reminders")
	w.now = w.now.AddDate(0, 0, 8)
	quiet("switched off")
	contains(t, w.text("start alerts"), "falls behind")
	contains(t, check(), "Jepang")
	must(t, w.accounts.RemoveMember(t.Context(), w.own.ID, w.user.ID))
	w.now = w.now.AddDate(0, 0, 8)
	quiet("no longer a member")
}
