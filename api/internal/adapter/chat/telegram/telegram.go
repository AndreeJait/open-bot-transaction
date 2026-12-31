// Package telegram connects a Telegram bot. It asks for new messages itself
// (long polling), so the server needs no public address.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

const pollSeconds = 50

// Bot is a Telegram bot. It runs as an app.Component.
type Bot struct {
	base   string // the API server; tests change it
	token  string
	http   *http.Client
	handle chat.Handler
	log    *slog.Logger

	mu   sync.Mutex
	last error
}

// New returns a bot. Call SetHandler before Run.
func New(token string, log *slog.Logger) *Bot {
	return &Bot{base: "https://api.telegram.org", token: token, http: &http.Client{Timeout: (pollSeconds + 20) * time.Second}, log: log,
		last: errors.New("belum terhubung")}
}

// SetHandler sets what answers incoming messages.
func (b *Bot) SetHandler(h chat.Handler) { b.handle = h }

// safe takes the token out of an error: it is part of every URL.
func (b *Bot) safe(err error) error {
	if err == nil || !strings.Contains(err.Error(), b.token) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), b.token, "***"))
}

func (b *Bot) call(ctx context.Context, method string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.base+"/bot"+b.token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return b.safe(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.http.Do(req)
	if err != nil {
		return b.safe(err)
	}
	defer resp.Body.Close()
	var r struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(&r); err != nil {
		return fmt.Errorf("telegram: %s: status %d: %w", method, resp.StatusCode, err)
	}
	if !r.OK {
		return fmt.Errorf("telegram: %s: %s", method, r.Description)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(r.Result, out)
}

type button struct {
	Text string `json:"text"`
	Data string `json:"callback_data"`
}

// Send implements chat.Sender.
func (b *Bot) Send(ctx context.Context, chatID string, m service.Message) error {
	in := map[string]any{"chat_id": chatID, "text": chat.Cut(m.Body(), 4000), "link_preview_options": map[string]bool{"is_disabled": true}}
	if len(m.Buttons) > 0 {
		rows := make([][]button, len(m.Buttons))
		for i, row := range m.Buttons {
			for _, x := range row {
				rows[i] = append(rows[i], button{x.Label, x.Data})
			}
		}
		in["reply_markup"] = map[string]any{"inline_keyboard": rows}
	}
	return b.call(ctx, "sendMessage", in, nil)
}

type user struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type file struct {
	ID   string `json:"file_id"`
	MIME string `json:"mime_type"`
	Size int64  `json:"file_size"`
}

type message struct {
	ID   int64 `json:"message_id"`
	From *user `json:"from"`
	Chat struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	} `json:"chat"`
	Text     string           `json:"text"`
	Caption  string           `json:"caption"`
	Photo    []file           `json:"photo"`
	Document *file            `json:"document"`
	Voice    *json.RawMessage `json:"voice"`
	Video    *json.RawMessage `json:"video"`
	Audio    *json.RawMessage `json:"audio"`
}

type update struct {
	ID       int64    `json:"update_id"`
	Message  *message `json:"message"`
	Callback *struct {
		ID      string   `json:"id"`
		From    user     `json:"from"`
		Message *message `json:"message"`
		Data    string   `json:"data"`
	} `json:"callback_query"`
}

// Status returns nil if the last poll worked.
func (b *Bot) Status() error { b.mu.Lock(); defer b.mu.Unlock(); return b.last }

func (b *Bot) setStatus(err error) { b.mu.Lock(); b.last = err; b.mu.Unlock() }

// Run polls until ctx ends. A failure is tried again after a pause: it must
// not stop the web panel or the other bots.
func (b *Bot) Run(ctx context.Context) error {
	offset, pause := int64(0), time.Second
	for ctx.Err() == nil {
		var updates []update
		err := b.call(ctx, "getUpdates", map[string]any{"offset": offset, "timeout": pollSeconds, "allowed_updates": []string{"message", "callback_query"}}, &updates)
		if ctx.Err() != nil {
			return nil
		}
		b.setStatus(err)
		if err != nil {
			b.log.WarnContext(ctx, "telegram poll", "err", err, "retry_in", pause)
			select {
			case <-ctx.Done():
			case <-time.After(pause):
			}
			pause = min(pause*2, time.Minute)
			continue
		}
		pause = time.Second
		b.answerAll(context.WithoutCancel(ctx), updates)
		if n := len(updates); n > 0 {
			offset = updates[n-1].ID + 1
		}
	}
	return nil
}

// answerAll answers the messages of each chat in order, and the chats at
// the same time.
func (b *Bot) answerAll(ctx context.Context, updates []update) {
	chats := map[string][]service.Inbound{}
	for _, u := range updates {
		if in, ok := b.inbound(ctx, u); ok {
			chats[in.ChatID] = append(chats[in.ChatID], in)
		}
	}
	var wg sync.WaitGroup
	for _, list := range chats {
		wg.Go(func() {
			for _, in := range list {
				ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
				if err := b.handle(ctx, in); err != nil {
					b.log.ErrorContext(ctx, "telegram message", "id", in.MessageID, "err", b.safe(err))
				}
				cancel()
			}
		})
	}
	wg.Wait()
}

func (b *Bot) inbound(ctx context.Context, u update) (service.Inbound, bool) {
	in := service.Inbound{Channel: domain.Telegram, MessageID: strconv.FormatInt(u.ID, 10)}
	from := func(f user, chatID int64) {
		in.SenderID, in.Username, in.ChatID = strconv.FormatInt(f.ID, 10), f.Username, strconv.FormatInt(chatID, 10)
		in.SenderName = strings.TrimSpace(f.FirstName + " " + f.LastName)
	}
	if q := u.Callback; q != nil {
		_ = b.call(ctx, "answerCallbackQuery", map[string]string{"callback_query_id": q.ID}, nil) // stops the button's spinner
		if q.Message == nil || q.Message.Chat.Type != "private" {
			return in, false
		}
		_ = b.call(ctx, "editMessageReplyMarkup", map[string]any{"chat_id": q.Message.Chat.ID, "message_id": q.Message.ID}, nil)
		from(q.From, q.Message.Chat.ID)
		in.Button = q.Data
		return in, true
	}
	m := u.Message
	if m == nil || m.From == nil || m.Chat.Type != "private" {
		return in, false
	}
	from(*m.From, m.Chat.ID)
	in.Text = m.Text
	switch {
	case len(m.Photo) > 0:
		best := m.Photo[0]
		for _, p := range m.Photo {
			if p.Size > best.Size {
				best = p
			}
		}
		in.Text, in.Image = m.Caption, b.loader(best)
	case m.Document != nil && strings.HasPrefix(m.Document.MIME, "image/"):
		in.Text, in.Image = m.Caption, b.loader(*m.Document)
	case m.Document != nil, m.Voice != nil, m.Video != nil, m.Audio != nil:
		in.Unsupported = true
	}
	return in, in.Text != "" || in.Image != nil || in.Unsupported
}

func (b *Bot) loader(f file) func(context.Context) ([]byte, error) {
	return func(ctx context.Context) ([]byte, error) {
		if f.Size > service.MaxImageBytes {
			return nil, fmt.Errorf("telegram: file has %d bytes", f.Size)
		}
		var out struct {
			Path string `json:"file_path"`
		}
		if err := b.call(ctx, "getFile", map[string]string{"file_id": f.ID}, &out); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.base+"/file/bot"+b.token+"/"+out.Path, nil)
		if err != nil {
			return nil, b.safe(err)
		}
		resp, err := b.http.Do(req)
		if err != nil {
			return nil, b.safe(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("telegram: file: status %d", resp.StatusCode)
		}
		return io.ReadAll(io.LimitReader(resp.Body, service.MaxImageBytes+1))
	}
}
