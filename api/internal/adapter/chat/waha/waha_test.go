package waha

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

const secret = "0123456789abcdef"

// memory stands in for the database.
type memory map[string]map[string]string

func (m memory) SavePoll(_ context.Context, id string, options map[string]string, _ time.Time) error {
	m[id] = options
	return nil
}

func (m memory) Poll(_ context.Context, id string) (map[string]string, error) {
	if o, ok := m[id]; ok {
		return o, nil
	}
	return nil, domain.ErrNotFound
}

// server stands in for WAHA.
type server struct {
	mu       sync.Mutex
	calls    map[string]string // method and path -> last body
	count    map[string]int
	status   string
	config   string
	lidFails int
	poll     string // the answer to a new poll; "" fails
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("X-Api-Key") != "key" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	b, _ := io.ReadAll(r.Body)
	at := r.Method + " " + r.URL.EscapedPath()
	s.calls[at] = string(b)
	s.count[at]++
	switch at {
	case "GET /api/sessions/my%20bot":
		if s.status == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprintf(w, `{"name":"my bot","status":%q,"config":%s,"me":null}`, s.status, s.config)
	case "GET /api/my%20bot/lids/999":
		if s.lidFails > 0 {
			s.lidFails--
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, `{"lid":"999@lid","pn":"6281234567890@c.us"}`)
	case "GET /api/my%20bot/lids/888":
		_, _ = io.WriteString(w, `{"lid":"888@lid","pn":null}`)
	case "POST /api/sendPoll":
		if s.poll == "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, s.poll)
	case "GET /api/files/my%20bot/A1.jpeg":
		_, _ = io.WriteString(w, "hello")
	default:
		_, _ = io.WriteString(w, `{}`)
	}
}

func setup(t *testing.T) (*Client, *server) {
	t.Helper()
	s := &server{calls: map[string]string{}, count: map[string]int{}, status: "WORKING", config: "null"}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	cfg := Config{URL: srv.URL + "/", APIKey: "key", Session: "my bot", WebhookSecret: secret, WebhookURL: "http://api/webhooks/waha"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	c := New(cfg, memory{}, slog.New(slog.DiscardHandler))
	c.pause = time.Millisecond
	return c, s
}

func sign(body, key string) string {
	m := hmac.New(sha512.New, []byte(key))
	m.Write([]byte(body))
	return hex.EncodeToString(m.Sum(nil))
}

func hook(t *testing.T, c *Client, body, signature string) (int, []service.Inbound) {
	t.Helper()
	var got []service.Inbound
	c.SetHandler(func(_ context.Context, in service.Inbound) error { got = append(got, in); return nil })
	r := httptest.NewRequest(http.MethodPost, "/webhooks/waha", strings.NewReader(body))
	r.Header.Set(SignatureHeader, signature)
	w := httptest.NewRecorder()
	c.ServeHTTP(w, r)
	if err := c.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	return w.Code, got
}

func body(from, rest string) string {
	return fmt.Sprintf(`{"id":"evt_1","event":"message","session":"my bot","engine":"GOWS","payload":{"id":"false_%s_A1","timestamp":%d,"from":%q,"fromMe":false,%s}}`,
		from, time.Now().Unix(), from, rest)
}

const (
	pn   = "6281234567890@c.us"
	text = `"body":"beli kopi 25rb","hasMedia":false,"media":null`
)

// The example in WAHA's documentation.
func TestSignature(t *testing.T) {
	const want = "208f8a55dde9e05519e898b10b89bf0d0b3b0fdf11fdbf09b6b90476301b98d8097c462b2b17a6ce93b6b47a136cf2e78a33a63f6752c2c1631777076153fa89"
	if got := sign(`{"event":"message","session":"default","engine":"WEBJS"}`, "my-secret-key"); got != want {
		t.Fatal(got)
	}
}

func TestWebhook(t *testing.T) {
	c, _ := setup(t)
	good := body(pn, text)
	for _, signature := range []string{"", "zz", sign(good, "another key 1234"), sign(good+" ", secret)} {
		if code, got := hook(t, c, good, signature); code != http.StatusUnauthorized || len(got) != 0 {
			t.Fatalf("signature %q: %d %v", signature, code, got)
		}
	}
	for name, x := range map[string]struct {
		body         string
		sender, chat string // sender "" means ignored
		text, name   string
	}{
		"text":     {good, "6281234567890", "6281234567890", "beli kopi 25rb", ""},
		"jid":      {body("6281234567890:12@s.whatsapp.net", text), "6281234567890", "6281234567890", "beli kopi 25rb", ""},
		"hidden":   {body("999@lid", text), "6281234567890", "6281234567890", "beli kopi 25rb", ""},
		"unknown":  {body("888@lid", text), "lid:888", "888@lid", "beli kopi 25rb", ""},
		"gows":     {body(pn, text+`,"_data":{"Info":{"PushName":"Budi"},"Message":{}}`), "6281234567890", "6281234567890", "beli kopi 25rb", "Budi"},
		"noweb":    {body(pn, text+`,"_data":{"key":{},"pushName":"Budi"}`), "6281234567890", "6281234567890", "beli kopi 25rb", "Budi"},
		"webjs":    {body(pn, text+`,"_data":{"id":{},"notifyName":"Budi"}`), "6281234567890", "6281234567890", "beli kopi 25rb", "Budi"},
		"odd data": {body(pn, text+`,"_data":"x"`), "6281234567890", "6281234567890", "beli kopi 25rb", ""},
		"own":      {strings.Replace(good, `"fromMe":false`, `"fromMe":true`, 1), "", "", "", ""},
		"group":    {body("123-456@g.us", text), "", "", "", ""},
		"status":   {body("status@broadcast", text), "", "", "", ""},
		"channel":  {body("1@newsletter", text), "", "", "", ""},
		"empty":    {body(pn, `"body":null,"hasMedia":false`), "", "", "", ""},
		"sticker":  {body(pn, `"body":null,"hasMedia":true,"media":{"url":"http://localhost:3000/api/files/my%20bot/A1.webp","mimetype":"image/webp","filename":null}`), "", "", "", ""},
		"old":      {strings.Replace(good, `"timestamp":1`, `"timestamp":1,"was":1`, 1), "", "", "", ""},
		"session":  {strings.Replace(good, `"session":"my bot"`, `"session":"other"`, 1), "", "", "", ""},
		"event":    {strings.Replace(good, `"event":"message"`, `"event":"message.any"`, 1), "", "", "", ""},
	} {
		code, got := hook(t, c, x.body, sign(x.body, secret))
		if code != http.StatusOK || (len(got) == 1) != (x.sender != "") {
			t.Errorf("%s: %d, %d messages", name, code, len(got))
			continue
		}
		if x.sender != "" && (got[0].SenderID != x.sender || got[0].ChatID != x.chat || got[0].Text != x.text || got[0].SenderName != x.name) {
			t.Errorf("%s: %+v", name, got[0])
		}
	}
}

func TestHiddenNumber(t *testing.T) {
	c, s := setup(t)
	s.lidFails = 2
	b := body("999@lid", text)
	for range 3 {
		if _, got := hook(t, c, b, sign(b, secret)); len(got) != 1 || got[0].SenderID != "6281234567890" {
			t.Fatalf("%+v", got)
		}
	}
	if n := s.count["GET /api/my%20bot/lids/999"]; n != 3 { // two failures and one answer, then remembered
		t.Fatalf("asked %d times", n)
	}
}

func TestMedia(t *testing.T) {
	c, _ := setup(t)
	media := func(u, mime string) string {
		return body(pn, fmt.Sprintf(`"body":"masuk","hasMedia":true,"media":{"url":%s,"mimetype":%q,"filename":null}`, u, mime))
	}
	one := func(b string) service.Inbound {
		t.Helper()
		_, got := hook(t, c, b, sign(b, secret))
		if len(got) != 1 {
			t.Fatalf("%d messages for %s", len(got), b)
		}
		return got[0]
	}
	// WAHA calls itself localhost; the file still comes from WAHA_URL.
	in := one(media(`"http://localhost:3000/api/files/my%20bot/A1.jpeg"`, "image/jpeg"))
	data, err := in.Image(t.Context())
	if in.Text != "masuk" || err != nil || string(data) != "hello" {
		t.Fatalf("%q %q %v", in.Text, data, err)
	}
	for _, u := range []string{`null`, `"http://evil.example/steal"`, `"http://x/api/files/../../api/sessions"`} {
		if in := one(media(u, "image/jpeg")); in.Image == nil {
			t.Fatalf("%s: no image", u)
		} else if _, err := in.Image(t.Context()); err == nil {
			t.Fatalf("%s: no error", u)
		}
	}
	if in := one(body(pn, `"body":"","hasMedia":true,"media":null`)); in.Image == nil {
		t.Fatal("a failed download was ignored")
	}
	if in := one(media(`null`, "application/pdf")); !in.Unsupported || in.Image != nil {
		t.Fatalf("pdf: %+v", in)
	}
}

func TestSend(t *testing.T) {
	c, s := setup(t)
	for to, want := range map[string]string{"628": "628@c.us", "888@lid": "888@lid"} {
		if err := c.Send(t.Context(), to, service.Message{Text: "Halo", Hint: "Balas 1", Buttons: [][]service.Button{{{Label: "x"}}}}); err != nil {
			t.Fatal(err)
		}
		var sent struct{ Session, ChatID, Text string }
		_ = json.Unmarshal([]byte(s.calls["POST /api/sendText"]), &sent)
		if sent.Session != "my bot" || sent.ChatID != want || sent.Text != "Halo\nBalas 1" {
			t.Fatalf("%+v", sent)
		}
	}
}

const connected = `{"webhooks":[{"url":"http://api/webhooks/waha","events":["message","poll.vote","poll.vote.failed"],"hmac":{"key":"` + secret + `"}}]}`

var ask = service.Message{Title: "🧾 Toko *A*", Text: "kode K7Q", Question: "K7Q ini apa?", Hint: "Balas 1",
	Buttons: [][]service.Button{{{Label: "Masuk", Data: "doc|1|income"}, {Label: "Keluar", Data: "doc|1|expense"}}, {{Label: "Buang", Data: "doc|1|discard"}}}}

func TestPoll(t *testing.T) {
	c, s := setup(t)
	text := func() string {
		var sent struct{ Text string }
		_ = json.Unmarshal([]byte(s.calls["POST /api/sendText"]), &sent)
		return sent.Text
	}
	send := func() {
		t.Helper()
		if err := c.Send(t.Context(), "628", ask); err != nil {
			t.Fatal(err)
		}
	}
	// Votes would not arrive: no poll.
	s.config = strings.Replace(connected, `,"poll.vote"`, "", 1)
	send()
	if s.count["POST /api/sendPoll"] != 0 || text() != "*🧾 Toko A*\nkode K7Q\n\nK7Q ini apa?\nBalas 1" {
		t.Fatalf("%q", text())
	}
	// The poll cannot be sent: ask by text.
	s.config = connected
	send()
	if s.count["POST /api/sendPoll"] != 1 || text() != "K7Q ini apa?\nBalas 1" {
		t.Fatalf("%q", text())
	}
	s.poll = `{"id":"true_628@c.us_3EB0AA"}`
	send()
	var sent struct {
		ChatID string
		Poll   struct {
			Name            string
			Options         []string
			MultipleAnswers bool
		}
	}
	_ = json.Unmarshal([]byte(s.calls["POST /api/sendPoll"]), &sent)
	if p := sent.Poll; text() != "*🧾 Toko A*\nkode K7Q" || sent.ChatID != "628@c.us" || p.Name != "K7Q ini apa?" || strings.Join(p.Options, ",") != "Masuk,Keluar,Buang" || p.MultipleAnswers {
		t.Fatalf("%q %+v", text(), sent)
	}

	vote := func(event, poll, from, me, selected string) string {
		return fmt.Sprintf(`{"event":%q,"session":"my bot","payload":{"vote":{"id":"false_999@lid_3B81","from":%q,"fromMe":%s,"to":null,"participant":null,"selectedOptions":%s,"timestamp":1},"poll":{"id":%q,"to":"999@lid","from":"me","fromMe":true},"_data":{}}}`,
			event, from, me, selected, poll)
	}
	const mine = "true_999@lid_3EB0AA" // the same poll, now with the hidden id
	for name, x := range map[string]struct{ body, button string }{
		"vote":       {vote("poll.vote", mine, "999@lid", "false", `["Keluar"]`), "doc|1|expense"},
		"unreadable": {vote("poll.vote.failed", mine, "999@lid", "false", `[]`), service.ButtonUnread},
		"odd option": {vote("poll.vote", mine, "999@lid", "false", `["?"]`), service.ButtonUnread},
		"taken back": {vote("poll.vote", mine, "999@lid", "false", `[]`), ""},
		"other poll": {vote("poll.vote", "true_999@lid_3EB0BB", "999@lid", "false", `["Keluar"]`), ""},
		"other fail": {vote("poll.vote.failed", "true_999@lid_3EB0BB", "999@lid", "false", `[]`), ""},
		"own":        {vote("poll.vote", mine, "999@lid", "true", `["Keluar"]`), ""},
		"group":      {vote("poll.vote", mine, "1-2@g.us", "false", `["Keluar"]`), ""},
	} {
		code, got := hook(t, c, x.body, sign(x.body, secret))
		if code != http.StatusOK || (len(got) == 1) != (x.button != "") {
			t.Errorf("%s: %d, %+v", name, code, got)
			continue
		}
		if x.button != "" && (got[0].Button != x.button || got[0].SenderID != "6281234567890" || got[0].ChatID != "6281234567890" || got[0].MessageID != "false_999@lid_3B81") {
			t.Errorf("%s: %+v", name, got[0])
		}
	}
}

func TestSession(t *testing.T) {
	c, s := setup(t)
	if err := c.State(t.Context()); err != nil {
		t.Fatal(err)
	}
	for status, want := range map[string]string{"SCAN_QR_CODE": "pindai QR", "FAILED": "FAILED", "": "belum dibuat"} {
		s.status = status
		if err := c.State(t.Context()); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v", status, err)
		}
	}
	s.status = "WORKING"

	// Everything else in the session's config stays.
	s.config = `{"debug":true,"proxy":{"server":"p:1"},"webhooks":[{"url":"http://n8n/hook","events":["message","session.status"],"hmac":null,"retries":{"attempts":3}},{"url":"http://api/webhooks/waha","events":["message"],"hmac":{"key":"an old key"}}]}`
	if u, err := c.Webhook(t.Context()); u != "" || err != nil {
		t.Fatalf("a wrong key counts as connected: %q %v", u, err)
	}
	s.config = strings.Replace(s.config, "an old key", secret, 1)
	if u, err := c.Webhook(t.Context()); u != "" || err != nil {
		t.Fatalf("connected without votes: %q %v", u, err)
	}
	if err := c.ConnectWebhook(t.Context()); err != nil {
		t.Fatal(err)
	}
	var put struct {
		Config struct {
			Debug    bool
			Proxy    struct{ Server string }
			Webhooks []json.RawMessage
		}
	}
	raw := s.calls["PUT /api/sessions/my%20bot"]
	if err := json.Unmarshal([]byte(raw), &put); err != nil {
		t.Fatal(err)
	}
	if w := put.Config.Webhooks; !put.Config.Debug || put.Config.Proxy.Server != "p:1" || len(w) != 2 || !strings.Contains(string(w[0]), `"attempts":3`) || !strings.Contains(string(w[1]), secret) {
		t.Fatal(raw)
	}
	s.config = raw[len(`{"config":`) : len(raw)-1]
	if u, err := c.Webhook(t.Context()); u != c.WantWebhook() || err != nil {
		t.Fatal(u, err)
	}
	s.config = "null"
	if err := c.ConnectWebhook(t.Context()); err != nil || !strings.Contains(s.calls["PUT /api/sessions/my%20bot"], secret) {
		t.Fatal(err)
	}
}
