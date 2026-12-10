package notifications

import (
	"context"
	"fmt"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/services/subscriptions"
	"time"

	"github.com/google/uuid"
)

// A test is sent while the client waits for the HTTP answer: it must not hang
const testTimeout = 15 * time.Second

// SendTest
// Sends a fake article right now to the subscription, to check its configuration (webhook, address, chat id).
// It is a dry run: no delivery is recorded, last_sent_at and last_error are not changed, the error is answered instead.
func SendTest(ctx context.Context, id uuid.UUID) error {
	subscription, err := subscriptions.GetSubscriptionById(id)
	if err != nil {
		return err
	}

	channel, found := channels.Get(subscription.Channel)
	if !found {
		// e.g. a telegram subscription while the bot token was removed from the configuration
		return fmt.Errorf("channel %s is not configured on this notifier: %w", subscription.Channel, models.ErrServiceUnavailable)
	}

	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()

	err = channel.Send(ctx, subscription.Target, testNotification(*subscription))
	if err == nil {
		return nil
	}
	if channels.IsPermanent(err) {
		// the channel refused: the problem is on its side (or in the target), 502 Bad Gateway
		return fmt.Errorf("%s: %w", err.Error(), models.ErrBadGateway)
	}
	return fmt.Errorf("%s, retry later: %w", err.Error(), models.ErrServiceUnavailable)
}

func testNotification(subscription models.Subscription) channels.Notification {
	category := "news"
	if len(subscription.Categories) > 0 {
		category = subscription.Categories[0]
	}
	tags := subscription.Tags
	if len(tags) == 0 {
		tags = []string{"other"}
	}
	return channels.Notification{
		ArticleId:   uuid.Nil.String(),
		Title:       "Test notification: " + subscription.Label,
		Url:         "https://edu.forestier.re/m2-middleware",
		Summary:     "This is a fake article sent by POST /subscriptions/{id}/test. If you can read it, your subscription is well configured.",
		SourceName:  "Notifier",
		Category:    category,
		Tags:        tags,
		PublishedAt: time.Now().UTC(),
	}
}
