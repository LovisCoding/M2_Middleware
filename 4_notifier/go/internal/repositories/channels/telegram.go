package channels

import (
	"context"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	"net/http"
	"regexp"
)

// Telegram sends a message through the Bot API (sendMessage).
// The bot token is common to all subscriptions: it comes from the environment, never from the database.
type Telegram struct {
	httpClient *http.Client
	token      string
}

func NewTelegram(httpClient *http.Client, token string) *Telegram {
	return &Telegram{httpClient: httpClient, token: token}
}

func (t *Telegram) Name() string { return "telegram" }

// A chat id is an integer (negative for groups), or @username for a public channel.
var telegramChatId = regexp.MustCompile(`^(-?[0-9]+|@[A-Za-z][A-Za-z0-9_]{4,31})$`)

func (t *Telegram) ValidateTarget(target string) error {
	if !telegramChatId.MatchString(target) {
		return fmt.Errorf("telegram target %q must be a chat id (e.g. 123456789) or @channel: %w", target, models.ErrUnprocessableEntity)
	}
	return nil
}

func (t *Telegram) Send(ctx context.Context, target string, notification Notification) error {
	return errors.New("telegram: sending is not implemented yet")
}
