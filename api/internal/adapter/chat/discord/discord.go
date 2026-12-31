// Package discord connects a Discord bot. It answers direct messages only,
// which needs no privileged intent.
package discord

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/AndreeJait/open-bot-transaction/api/internal/adapter/chat"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// Bot is a Discord bot. It runs as an app.Component.
type Bot struct {
	s      *discordgo.Session
	http   *http.Client
	handle chat.Handler
	log    *slog.Logger
}

// New returns a bot. Call SetHandler before Run.
func New(token string, log *slog.Logger) (*Bot, error) {
	s, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("discord: %w", err)
	}
	s.Identify.Intents = discordgo.IntentsDirectMessages
	b := &Bot{s: s, http: &http.Client{Timeout: 30 * time.Second}, log: log}
	s.AddHandler(b.onMessage)
	s.AddHandler(b.onButton)
	return b, nil
}

// SetHandler sets what answers incoming messages.
func (b *Bot) SetHandler(h chat.Handler) { b.handle = h }

// Status returns nil if the bot is connected.
func (b *Bot) Status() error {
	b.s.RLock()
	defer b.s.RUnlock()
	if !b.s.DataReady {
		return errors.New("belum terhubung")
	}
	return nil
}

// Run connects and stays connected until ctx ends. A failure is tried again
// after a pause: it must not stop the web panel or the other bots.
func (b *Bot) Run(ctx context.Context) error {
	for pause := 5 * time.Second; ; pause = min(pause*2, 5*time.Minute) {
		err := b.s.Open() // reconnects by itself after this
		if err == nil {
			break
		}
		b.log.WarnContext(ctx, "discord connect", "err", err, "retry_in", pause)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(pause):
		}
	}
	<-ctx.Done()
	return b.s.Close()
}

// Send implements chat.Sender.
func (b *Bot) Send(ctx context.Context, chatID string, m service.Message) error {
	msg := &discordgo.MessageSend{Content: chat.Cut(m.Body(), 1900), AllowedMentions: &discordgo.MessageAllowedMentions{}}
	for i, row := range m.Buttons {
		if i == 5 { // Discord's limit
			break
		}
		var r discordgo.ActionsRow
		for _, x := range row {
			r.Components = append(r.Components, discordgo.Button{Label: chat.Cut(x.Label, 80), CustomID: x.Data, Style: discordgo.SecondaryButton})
		}
		msg.Components = append(msg.Components, r)
	}
	_, err := b.s.ChannelMessageSendComplex(chatID, msg, discordgo.WithContext(ctx))
	return err
}

func (b *Bot) run(in service.Inbound) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := b.handle(ctx, in); err != nil {
		b.log.ErrorContext(ctx, "discord message", "id", in.MessageID, "err", err)
	}
}

func from(id, channelID string, u *discordgo.User) service.Inbound {
	name := u.GlobalName
	if name == "" {
		name = u.Username
	}
	return service.Inbound{Channel: domain.Discord, MessageID: id, SenderID: u.ID, Username: u.Username, SenderName: name, ChatID: channelID}
}

func (b *Bot) onMessage(_ *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot || m.GuildID != "" {
		return
	}
	in := from(m.ID, m.ChannelID, m.Author)
	in.Text = m.Content
	if len(m.Attachments) == 0 {
		if in.Text != "" {
			b.run(in)
		}
		return
	}
	for i, a := range m.Attachments { // each image is its own document
		one := in
		one.MessageID = fmt.Sprintf("%s:%d", m.ID, i)
		if strings.HasPrefix(a.ContentType, "image/") {
			one.Image = func(ctx context.Context) ([]byte, error) { return b.download(ctx, a.URL, a.Size) }
		} else {
			one.Unsupported = true
		}
		b.run(one)
	}
}

func (b *Bot) onButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionMessageComponent || i.User == nil || i.Message == nil { // User is set in direct messages only
		return
	}
	// Show the same message without its buttons, so it is answered once.
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{Content: i.Message.Content, Components: []discordgo.MessageComponent{}}})
	in := from(i.ID, i.ChannelID, i.User)
	in.Button = i.MessageComponentData().CustomID
	b.run(in)
}

func (b *Bot) download(ctx context.Context, link string, size int) ([]byte, error) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.Host != "cdn.discordapp.com" && u.Host != "media.discordapp.net" {
		return nil, errors.New("discord: attachment is not on Discord")
	}
	if size > service.MaxImageBytes {
		return nil, fmt.Errorf("discord: file has %d bytes", size)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	resp, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discord: attachment: status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, service.MaxImageBytes+1))
}
