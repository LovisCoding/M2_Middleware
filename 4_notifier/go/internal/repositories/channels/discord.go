package channels

import (
	"context"
	"encoding/json"
	"fmt"
	"middleware/notifier/internal/models"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Discord limits, in characters
const (
	discordTitleMax       = 256
	discordDescriptionMax = 4096
	discordAuthorMax      = 256
	discordFooterMax      = 2048
)

// Discord sends an embed to a webhook URL (POST JSON).
// https://discord.com/developers/docs/resources/webhook#execute-webhook
type Discord struct {
	httpClient *http.Client
}

func NewDiscord(httpClient *http.Client) *Discord {
	return &Discord{httpClient: httpClient}
}

func (d *Discord) Name() string { return "discord" }

// ValidateTarget
// A webhook URL looks like https://discord.com/api/webhooks/{id}/{token}
func (d *Discord) ValidateTarget(target string) error {
	webhook, err := url.Parse(target)
	if err != nil || webhook.Scheme != "https" {
		return fmt.Errorf("discord target must be an https webhook URL: %w", models.ErrUnprocessableEntity)
	}
	host := strings.ToLower(webhook.Hostname())
	if host != "discord.com" && host != "discordapp.com" && !strings.HasSuffix(host, ".discord.com") {
		return fmt.Errorf("discord target must be a discord.com webhook URL: %w", models.ErrUnprocessableEntity)
	}
	parts := strings.Split(strings.Trim(webhook.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "webhooks" || parts[2] == "" || parts[3] == "" {
		return fmt.Errorf("discord target must look like https://discord.com/api/webhooks/{id}/{token}: %w", models.ErrUnprocessableEntity)
	}
	return nil
}

type discordEmbed struct {
	Title       string         `json:"title"`
	Url         string         `json:"url,omitempty"`
	Description string         `json:"description,omitempty"`
	Author      *discordName   `json:"author,omitempty"`
	Footer      *discordFooter `json:"footer,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
}

type discordName struct {
	Name string `json:"name"`
}

type discordFooter struct {
	Text string `json:"text"`
}

// discordAnswer is what Discord answers on an error (message, code), or on a 429 (retry_after)
type discordAnswer struct {
	Message    string  `json:"message"`
	RetryAfter float64 `json:"retry_after"`
}

func (d *Discord) Send(ctx context.Context, target string, notification Notification) error {
	answer, err := postJSON(ctx, d.httpClient, "discord", target, map[string]any{
		"embeds": []discordEmbed{buildDiscordEmbed(notification)},
	})
	if err != nil {
		return err
	}
	if answer.status >= 200 && answer.status < 300 {
		return nil
	}

	var body discordAnswer
	_ = json.Unmarshal(answer.body, &body)
	failure := fmt.Errorf("discord answered %d: %s", answer.status, orStatusText(body.Message, answer.status))

	if isTemporaryStatus(answer.status) {
		// The delay is in the Retry-After header, and in retry_after in the body (seconds, with decimals)
		delay := secondsToDuration(answer.header.Get("Retry-After"))
		if body.RetryAfter > 0 {
			delay = time.Duration(body.RetryAfter * float64(time.Second))
		}
		return Retryable(delay, failure)
	}
	// 400, 401, 403, 404...: deleted webhook, invalid token, message refused
	return Permanent(failure)
}

func buildDiscordEmbed(notification Notification) discordEmbed {
	embed := discordEmbed{
		Title:       truncate(oneLine(notification.Title), discordTitleMax),
		Description: truncate(notification.Summary, discordDescriptionMax),
	}
	if embed.Title == "" {
		embed.Title = "(untitled article)"
	}
	// Discord refuses the whole message when the URL of the embed is not a valid http(s) URL
	if isHttpUrl(notification.Url) {
		embed.Url = notification.Url
	}
	if author := authorLine(notification); author != "" {
		embed.Author = &discordName{Name: truncate(author, discordAuthorMax)}
	}
	if footer := tagsLine(notification); footer != "" {
		embed.Footer = &discordFooter{Text: truncate(footer, discordFooterMax)}
	}
	if !notification.PublishedAt.IsZero() {
		embed.Timestamp = notification.PublishedAt.UTC().Format(time.RFC3339)
	}
	return embed
}

func orStatusText(message string, status int) string {
	if strings.TrimSpace(message) != "" {
		return message
	}
	if text := http.StatusText(status); text != "" {
		return text
	}
	return "status " + strconv.Itoa(status)
}
