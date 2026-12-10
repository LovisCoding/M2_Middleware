package channels

import (
	"context"
	"encoding/json"
	"fmt"
	"middleware/notifier/internal/models"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Telegram limit, in characters, for the whole message
const telegramMessageMax = 4096

// Telegram sends a message through the Bot API.
// https://core.telegram.org/bots/api#sendmessage
// The bot token is common to all subscriptions: it comes from the environment, never from the database.
type Telegram struct {
	httpClient *http.Client
	token      string
	apiBaseUrl string // https://api.telegram.org, replaced in tests
}

func NewTelegram(httpClient *http.Client, token string) *Telegram {
	return &Telegram{httpClient: httpClient, token: token, apiBaseUrl: "https://api.telegram.org"}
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

// telegramAnswer: {"ok": false, "error_code": 429, "description": "...", "parameters": {"retry_after": 5}}
type telegramAnswer struct {
	Ok          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

func (t *Telegram) Send(ctx context.Context, target string, notification Notification) error {
	// Plain text (no parse_mode): nothing to escape, and the 4096 limit is exactly what we count
	answer, err := postJSON(ctx, t.httpClient, "telegram", t.apiBaseUrl+"/bot"+t.token+"/sendMessage", map[string]any{
		"chat_id": target,
		"text":    telegramText(notification),
	})
	if err != nil {
		return err
	}

	var body telegramAnswer
	_ = json.Unmarshal(answer.body, &body)
	if answer.status >= 200 && answer.status < 300 && body.Ok {
		return nil
	}

	failure := fmt.Errorf("telegram answered %d: %s", answer.status, orStatusText(body.Description, answer.status))
	if isTemporaryStatus(answer.status) {
		return Retryable(time.Duration(body.Parameters.RetryAfter)*time.Second, failure)
	}
	// 400 chat not found, 403 bot blocked by the user, 401 invalid token...
	return Permanent(failure)
}

// telegramText
// Title, source, summary, link, tags. The summary is cut so the whole message stays under 4096 characters:
// the link is never cut, an article that is too long is still sent.
func telegramText(notification Notification) string {
	title := truncate(oneLine(notification.Title), 256)
	if title == "" {
		title = "(untitled article)"
	}

	head := []string{title}
	if author := authorLine(notification); author != "" {
		head = append(head, author)
	}
	var tail []string
	if notification.Url != "" {
		tail = append(tail, notification.Url)
	}
	if tags := tagsLine(notification); tags != "" {
		tail = append(tail, tags)
	}

	headText := strings.Join(head, "\n")
	tailText := strings.Join(tail, "\n")
	separators := 4 // "\n\n" between head and summary, and between summary and tail
	budget := telegramMessageMax - length(headText) - length(tailText) - separators

	parts := []string{headText}
	if summary := truncate(notification.Summary, budget); summary != "" {
		parts = append(parts, summary)
	}
	if tailText != "" {
		parts = append(parts, tailText)
	}
	return truncate(strings.Join(parts, "\n\n"), telegramMessageMax)
}
