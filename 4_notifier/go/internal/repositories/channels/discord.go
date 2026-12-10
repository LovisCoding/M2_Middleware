package channels

import (
	"context"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	"net/http"
	"net/url"
	"strings"
)

// Discord sends an embed to a webhook URL (POST JSON).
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

func (d *Discord) Send(ctx context.Context, target string, notification Notification) error {
	return errors.New("discord: sending is not implemented yet")
}
