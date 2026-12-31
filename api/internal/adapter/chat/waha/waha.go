// Package waha connects WhatsApp through a WAHA server
// (github.com/devlikeapro/waha).
package waha

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// SignatureHeader carries the HMAC-SHA512 of a webhook's body.
const SignatureHeader = "X-Webhook-Hmac"

const (
	// maxAge drops messages that WhatsApp replays after a long time offline.
	maxAge   = 24 * time.Hour
	maxMedia = 20 << 20
)

// Config says where the WAHA server is.
type Config struct {
	URL     string `env:"URL"`
	APIKey  string `env:"API_KEY"`
	Session string `env:"SESSION" default:"default"`
	// WebhookSecret signs the webhook calls, so nobody else can make them.
	WebhookSecret string `env:"WEBHOOK_SECRET"`
	// WebhookURL is this API as the WAHA server reaches it, like
	// http://slipledger-api:8080/webhooks/waha.
	WebhookURL string `env:"WEBHOOK_URL"`
}

// Enabled reports whether WhatsApp is configured.
func (c Config) Enabled() bool { return c.URL != "" }

// Validate checks an enabled config.
func (c Config) Validate() error {
	if u, err := url.Parse(c.URL); err != nil || u.Host == "" {
		return errors.New("WAHA_URL must be like http://waha:3000")
	}
	if c.APIKey == "" {
		return errors.New("WAHA_API_KEY is required with WAHA_URL")
	}
	if len(c.WebhookSecret) < 16 {
		return errors.New("WAHA_WEBHOOK_SECRET: want at least 16 characters")
	}
	return nil
}

// webhookEvents are what the session has to send here. Without the votes the
// bot asks by text.
var webhookEvents = []string{"message", eventVote, eventVoteFailed}

const (
	eventVote = "poll.vote"
	// eventVoteFailed is a vote that WAHA could not decrypt.
	eventVoteFailed = "poll.vote.failed"
)

// Polls remembers the polls the bot sent. A vote names only the poll and
// the chosen text, and may come after a restart.
type Polls interface {
	// SavePoll keeps what each option of a poll stands for.
	SavePoll(ctx context.Context, id string, options map[string]string, now time.Time) error
	// Poll returns domain.ErrNotFound for polls that are not the bot's.
	Poll(ctx context.Context, id string) (map[string]string, error)
}

// Client talks to the WAHA API and receives its webhook.
type Client struct {
	cfg    Config
	polls  Polls
	http   *http.Client
	handle chat.Handler
	log    *slog.Logger
	slots  chan struct{}
	wg     sync.WaitGroup
	pause  time.Duration // between tries to find a phone number
	phones sync.Map      // hidden id -> phone number
}

// New returns a client. Call SetHandler before serving the webhook.
func New(cfg Config, polls Polls, log *slog.Logger) *Client {
	cfg.URL = strings.TrimRight(cfg.URL, "/")
	if cfg.Session == "" {
		cfg.Session = "default"
	}
	return &Client{cfg: cfg, polls: polls, http: &http.Client{Timeout: 45 * time.Second}, log: log, slots: make(chan struct{}, 8), pause: time.Second}
}

// SetHandler sets what answers incoming messages.
func (c *Client) SetHandler(h chat.Handler) { c.handle = h }

type statusError struct {
	path string
	code int
	body string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("waha: %s: status %d: %.200s", e.path, e.code, e.body)
}

// do calls the server and returns the body of a successful answer.
func (c *Client) do(ctx context.Context, method, path string, in any) ([]byte, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.URL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.cfg.APIKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("waha: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxMedia+1))
	if err != nil {
		return nil, fmt.Errorf("waha: %w", err)
	}
	if resp.StatusCode >= 300 {
		return nil, &statusError{path, resp.StatusCode, string(raw)}
	}
	return raw, nil
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	raw, err := c.do(ctx, method, path, in)
	if err != nil || out == nil {
		return err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("waha: %s: decode: %w", path, err)
	}
	return nil
}

// Send implements chat.Sender. WhatsApp shows no reliable buttons for
// linked devices, so a question is a poll. If that is not possible, the hint
// tells what to type. Typing works with a poll, too.
func (c *Client) Send(ctx context.Context, chatID string, m service.Message) error {
	if !strings.Contains(chatID, "@") {
		chatID += "@c.us" // a phone number
	}
	if m.Title != "" {
		m.Title = "*" + strings.TrimSpace(strings.ReplaceAll(m.Title, "*", "")) + "*" // bold
	}
	if m.Question == "" || len(m.Buttons) == 0 || !c.votesArrive(ctx) {
		return c.sendText(ctx, chatID, withHint(m.Body(), m.Hint))
	}
	question := m.Question
	m.Question = ""
	if err := c.sendText(ctx, chatID, m.Body()); err != nil {
		return err
	}
	if err := c.sendPoll(ctx, chatID, question, m.Buttons); err != nil {
		c.log.WarnContext(ctx, "send poll, asking by text", "err", err)
		return c.sendText(ctx, chatID, withHint(question, m.Hint))
	}
	return nil
}

func withHint(text, hint string) string {
	if hint == "" {
		return text
	}
	return text + "\n" + hint
}

func (c *Client) sendText(ctx context.Context, chatID, text string) error {
	return c.call(ctx, http.MethodPost, "/api/sendText", map[string]any{"session": c.cfg.Session, "chatId": chatID, "text": text, "linkPreview": false}, nil)
}

// votesArrive reports whether WAHA sends votes here. A poll whose votes go
// nowhere would leave the person waiting.
func (c *Client) votesArrive(ctx context.Context) bool {
	u, err := c.Webhook(ctx)
	return err == nil && u != ""
}

func (c *Client) sendPoll(ctx context.Context, chatID, question string, rows [][]service.Button) error {
	var names []string
	options := map[string]string{}
	for _, row := range rows {
		for _, b := range row {
			names = append(names, b.Label)
			options[b.Label] = b.Data
		}
	}
	var sent struct {
		ID string `json:"id"`
	}
	err := c.call(ctx, http.MethodPost, "/api/sendPoll", map[string]any{"session": c.cfg.Session, "chatId": chatID,
		"poll": map[string]any{"name": chat.Cut(question, 250), "options": names, "multipleAnswers": false}}, &sent)
	if err != nil {
		return err
	}
	id := messageKey(sent.ID)
	if id == "" {
		return errors.New("waha: the poll has no id")
	}
	return c.polls.SavePoll(ctx, id, options, time.Now().UTC())
}

// messageKey is WhatsApp's own id in "true_628…@c.us_3EB0…". The chat in the
// middle is a phone number when sending, but a hidden id in a vote.
func messageKey(id string) string { return id[strings.LastIndex(id, "_")+1:] }

// session is GET /api/sessions/{name}. Config stays as it came, so writing
// it back loses nothing this code does not know.
type session struct {
	Status string                     `json:"status"`
	Config map[string]json.RawMessage `json:"config"`
}

type webhook struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	HMAC   *struct {
		Key string `json:"key"`
	} `json:"hmac"`
}

func (c *Client) sessionPath() string { return "/api/sessions/" + url.PathEscape(c.cfg.Session) }

func (c *Client) session(ctx context.Context) (s session, err error) {
	err = c.call(ctx, http.MethodGet, c.sessionPath(), nil, &s)
	if e, ok := errors.AsType[*statusError](err); ok && e.code == http.StatusNotFound {
		return s, domain.Errorf(domain.ErrNotFound, "sesi WAHA %q belum dibuat. Buat dan pindai QR di dashboard WAHA", c.cfg.Session)
	}
	return s, err
}

// State reports whether the session is connected to WhatsApp, and if not,
// what is wrong.
func (c *Client) State(ctx context.Context) error {
	s, err := c.session(ctx)
	switch {
	case err != nil:
		return err
	case s.Status == "WORKING":
		return nil
	case s.Status == "SCAN_QR_CODE":
		return domain.Errorf(domain.ErrConflict, "pindai QR di dashboard WAHA dengan nomor bot")
	}
	return domain.Errorf(domain.ErrConflict, "status sesi WAHA: %s", s.Status)
}

func (s session) webhooks() (list []json.RawMessage, err error) {
	if raw := s.Config["webhooks"]; len(raw) > 0 {
		err = json.Unmarshal(raw, &list)
	}
	return list, err
}

// Webhook returns this API's URL if the session sends messages and votes here
// with the right signature, else "".
func (c *Client) Webhook(ctx context.Context) (string, error) {
	s, err := c.session(ctx)
	if err != nil {
		return "", err
	}
	list, err := s.webhooks()
	if err != nil {
		return "", err
	}
	for _, raw := range list {
		var w webhook
		if json.Unmarshal(raw, &w) == nil && w.URL == c.cfg.WebhookURL && hasAll(w.Events, webhookEvents) &&
			w.HMAC != nil && w.HMAC.Key == c.cfg.WebhookSecret {
			return w.URL, nil
		}
	}
	return "", nil
}

func hasAll(have, want []string) bool {
	return !slices.ContainsFunc(want, func(e string) bool { return !slices.Contains(have, e) })
}

// WantWebhook is the URL ConnectWebhook sets.
func (c *Client) WantWebhook() string { return c.cfg.WebhookURL }

// ConnectWebhook adds this API to the webhooks of the session. The others
// stay. WAHA restarts the session, which takes a few seconds.
func (c *Client) ConnectWebhook(ctx context.Context) error {
	if c.cfg.WebhookURL == "" {
		return domain.Errorf(domain.ErrInvalid, "WAHA_WEBHOOK_URL belum diisi")
	}
	s, err := c.session(ctx)
	if err != nil {
		return err
	}
	list, err := s.webhooks()
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(raw json.RawMessage) bool {
		var w webhook
		return json.Unmarshal(raw, &w) == nil && w.URL == c.cfg.WebhookURL
	})
	own, err := json.Marshal(map[string]any{"url": c.cfg.WebhookURL, "events": webhookEvents, "hmac": map[string]string{"key": c.cfg.WebhookSecret}})
	if err != nil {
		return err
	}
	all, err := json.Marshal(append(list, own))
	if err != nil {
		return err
	}
	if s.Config == nil {
		s.Config = map[string]json.RawMessage{}
	}
	s.Config["webhooks"] = all
	return c.call(ctx, http.MethodPut, c.sessionPath(), map[string]any{"config": s.Config}, nil)
}

type event struct {
	Event   string  `json:"event"`
	Session string  `json:"session"`
	Payload message `json:"payload"`
}

type message struct {
	ID        string  `json:"id"`
	Timestamp float64 `json:"timestamp"` // seconds
	From      string  `json:"from"`
	FromMe    bool    `json:"fromMe"`
	Body      string  `json:"body"`
	HasMedia  bool    `json:"hasMedia"`
	Media     *struct {
		URL      string `json:"url"`
		MIME     string `json:"mimetype"`
		Filename string `json:"filename"`
	} `json:"media"`
	// Data is what the engine behind WAHA got. Each engine has its own
	// shape; only names are read from it.
	Data json.RawMessage `json:"_data"`
}

// ServeHTTP receives the webhook. It answers at once and works after that,
// so WAHA does not send the message again.
func (c *Client) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMedia))
	if err != nil {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	mac := hmac.New(sha512.New, []byte(c.cfg.WebhookSecret))
	mac.Write(raw)
	if got, err := hex.DecodeString(r.Header.Get(SignatureHeader)); err != nil || !hmac.Equal(got, mac.Sum(nil)) {
		http.Error(w, "wrong "+SignatureHeader, http.StatusUnauthorized)
		return
	}
	var head struct{ Event, Session string }
	if err := json.Unmarshal(raw, &head); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	if head.Session != c.cfg.Session {
		return
	}
	if head.Event == eventVote || head.Event == eventVoteFailed {
		c.vote(r.Context(), raw)
		return
	}
	if head.Event != "message" {
		return
	}
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		c.log.ErrorContext(r.Context(), "whatsapp message has an unknown shape", "err", err)
		return
	}
	in, ok := c.inbound(e.Payload, time.Now())
	if !ok {
		return
	}
	c.later(r.Context(), func(ctx context.Context) { c.answer(ctx, in, e.Payload.From) })
}

// later runs f after the webhook was answered.
func (c *Client) later(ctx context.Context, f func(context.Context)) {
	ctx = context.WithoutCancel(ctx)
	c.wg.Go(func() {
		c.slots <- struct{}{}
		defer func() { <-c.slots }()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		f(ctx)
	})
}

// answer finds out who wrote from this chat and hands the message on.
func (c *Client) answer(ctx context.Context, in service.Inbound, from string) {
	in.SenderID = c.sender(ctx, from)
	in.ChatID = in.SenderID
	if strings.HasPrefix(in.SenderID, "lid:") {
		in.ChatID = from
	}
	if err := c.handle(ctx, in); err != nil {
		c.log.ErrorContext(ctx, "whatsapp message", "id", in.MessageID, "err", err)
	}
}

type voteEvent struct {
	Event   string `json:"event"`
	Payload struct {
		Vote struct {
			ID       string   `json:"id"`
			From     string   `json:"from"`
			FromMe   bool     `json:"fromMe"`
			Selected []string `json:"selectedOptions"`
		} `json:"vote"`
		Poll struct {
			ID string `json:"id"`
		} `json:"poll"`
	} `json:"payload"`
}

// vote turns a vote on one of the bot's polls into the button it stands for.
// The session sends the votes of all polls of this number; others are
// ignored, and so is taking a vote back.
func (c *Client) vote(ctx context.Context, raw []byte) {
	var e voteEvent
	if err := json.Unmarshal(raw, &e); err != nil {
		c.log.ErrorContext(ctx, "whatsapp vote has an unknown shape", "err", err)
		return
	}
	v, key := e.Payload.Vote, messageKey(e.Payload.Poll.ID)
	if v.ID == "" || v.FromMe || key == "" || !private(v.From) {
		return
	}
	if e.Event == eventVote && len(v.Selected) == 0 {
		return
	}
	c.later(ctx, func(ctx context.Context) {
		options, err := c.polls.Poll(ctx, key)
		if errors.Is(err, domain.ErrNotFound) {
			return
		}
		if err != nil {
			c.log.ErrorContext(ctx, "whatsapp vote", "id", v.ID, "err", err)
			return
		}
		in := service.Inbound{Channel: domain.WhatsApp, MessageID: v.ID, Button: service.ButtonUnread}
		if len(v.Selected) == 1 && options[v.Selected[0]] != "" {
			in.Button = options[v.Selected[0]]
		}
		c.answer(ctx, in, v.From)
	})
}

// private reports whether a chat is with one person.
func private(from string) bool {
	user, server, _ := strings.Cut(from, "@")
	return user != "" && (server == "c.us" || server == "s.whatsapp.net" || server == "lid")
}

// Wait returns when the messages being answered are done.
func (c *Client) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// inbound reads a message; the sender is looked up later. ok is false for
// what the bot ignores: its own messages, groups, channels, status updates,
// stickers, reactions and old messages.
func (c *Client) inbound(m message, now time.Time) (in service.Inbound, ok bool) {
	if m.ID == "" || m.FromMe || !private(m.From) {
		return in, false
	}
	if now.Sub(time.Unix(int64(m.Timestamp), 0)) > maxAge {
		return in, false
	}
	in = service.Inbound{Channel: domain.WhatsApp, MessageID: m.ID, SenderName: pushName(m.Data), Text: m.Body}
	switch {
	case !m.HasMedia:
		return in, in.Text != ""
	case m.Media == nil: // WAHA could not download it, and does not say what it was
		in.Image = func(context.Context) ([]byte, error) {
			return nil, errors.New("waha: the server has no media for this message")
		}
	case m.Media.MIME == "image/webp" && m.Media.Filename == "":
		return in, false // a sticker; photos are JPEG
	case strings.HasPrefix(m.Media.MIME, "image/"):
		at := m.Media.URL
		in.Image = func(ctx context.Context) ([]byte, error) { return c.download(ctx, at) }
	default:
		in.Unsupported = true
	}
	return in, true
}

func pushName(data json.RawMessage) string {
	var d struct {
		PushName   string `json:"pushName"`   // NOWEB
		NotifyName string `json:"notifyName"` // WEBJS, WPP
		Info       struct {
			PushName string
		} // GOWS
	}
	_ = json.Unmarshal(data, &d) // an unknown shape has no name
	for _, s := range []string{d.PushName, d.NotifyName, d.Info.PushName} {
		if s != "" {
			return s
		}
	}
	return ""
}

// sender returns the phone number behind a chat. WhatsApp often hides it
// behind an "@lid" id; the whitelist has numbers, so WAHA is asked for it.
// If it does not know, the id itself is the sender, as "lid:...".
func (c *Client) sender(ctx context.Context, from string) string {
	user, server, _ := strings.Cut(from, "@")
	user, _, _ = strings.Cut(user, ":") // the device
	if server != "lid" {
		return user
	}
	if p, ok := c.phones.Load(user); ok {
		return p.(string) //nolint:forcetypeassert // only strings are stored
	}
	var err error
	for try := range 3 {
		if try > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(c.pause):
			}
		}
		var out struct {
			PN string `json:"pn"`
		}
		if err = c.call(ctx, http.MethodGet, "/api/"+url.PathEscape(c.cfg.Session)+"/lids/"+url.PathEscape(user), nil, &out); err != nil {
			continue
		}
		phone, _, _ := strings.Cut(out.PN, "@")
		if phone, _, _ = strings.Cut(phone, ":"); phone != "" {
			c.phones.Store(user, phone)
			return phone
		}
		return "lid:" + user
	}
	c.log.WarnContext(ctx, "find the phone number of a hidden id", "err", err)
	return "lid:" + user
}

// download gets an image. The address in the message is built from WAHA's
// own base URL, often localhost, so only its path is used. That also keeps
// the API key from going anywhere else.
func (c *Client) download(ctx context.Context, at string) ([]byte, error) {
	u, err := url.Parse(at)
	if err != nil {
		return nil, fmt.Errorf("waha: media address: %w", err)
	}
	path := u.EscapedPath()
	i := strings.Index(path, "/api/files/")
	if i < 0 || slices.Contains(strings.Split(u.Path, "/"), "..") {
		return nil, fmt.Errorf("waha: the media is not on the WAHA server (%q)", u.Host+u.Path)
	}
	data, err := c.do(ctx, http.MethodGet, path[i:], nil)
	if err == nil && len(data) == 0 {
		err = errors.New("waha: empty media")
	}
	return data, err
}
