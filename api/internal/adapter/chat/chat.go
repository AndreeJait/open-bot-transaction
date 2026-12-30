// Package chat sends bot messages to the right channel. Its sub-packages
// connect WhatsApp (WAHA), Telegram and Discord.
package chat

import (
	"context"
	"fmt"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// Sender sends messages on one channel.
type Sender interface {
	Send(ctx context.Context, chatID string, m service.Message) error
}

// Router is a service.Messenger that picks the Sender by channel.
type Router map[domain.Channel]Sender

// Send implements service.Messenger.
func (r Router) Send(ctx context.Context, ch domain.Channel, chatID string, m service.Message) error {
	s := r[ch]
	if s == nil {
		return fmt.Errorf("channel %s is not connected", ch)
	}
	return s.Send(ctx, chatID, m)
}

// Handler answers a message (service.Assistant.Handle).
type Handler func(ctx context.Context, in service.Inbound) error

// Cut shortens s to n characters, for channels with a limit.
func Cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
