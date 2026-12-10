package notifications

import (
	"context"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/repositories/deliveries"
	"middleware/notifier/internal/repositories/subscriptions"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// ErrInvalidArticle: the message can never be processed (not JSON, no id...), retrying will not change anything
var ErrInvalidArticle = errors.New("invalid article")

// When our own database fails (locked file, full disk...): it may work again soon
const databaseRetryDelay = 10 * time.Second

// Maximum time for one sending: a channel that hangs must not block the others
const sendTimeout = 15 * time.Second

// ProcessArticle
// Sends the article to every enabled subscription that wants it and has not received it yet.
//
//   - nil: every matching subscription has it (or refused it for good, written in its last_error) -> Ack
//   - a retryable error (channels.RetryDelay gives the delay): at least one channel was unavailable -> NakWithDelay.
//     The subscriptions already served are skipped next time thanks to the deliveries table.
//   - ErrInvalidArticle: the article is not usable -> Term
//
// keepAlive is called before each sending: it tells NATS we are still working (resets AckWait).
func ProcessArticle(ctx context.Context, article models.EnrichedArticle, keepAlive func()) error {
	if err := validateArticle(article); err != nil {
		return fmt.Errorf("%s: %w", err.Error(), ErrInvalidArticle)
	}

	enabled := true
	candidates, err := subscriptions.GetAllSubscriptions(models.SubscriptionFilter{Enabled: &enabled})
	if err != nil {
		return channels.Retryable(databaseRetryDelay, fmt.Errorf("reading subscriptions: %w", err))
	}

	notification := toNotification(article)
	var retryDelay time.Duration
	var temporaryFailures []string
	sent, skipped := 0, 0

	for _, subscription := range candidates {
		if !Matches(subscription, article) {
			continue
		}

		delivered, err := deliveries.IsDelivered(*subscription.Id, article.Article.Id)
		if err != nil {
			return channels.Retryable(databaseRetryDelay, fmt.Errorf("reading deliveries: %w", err))
		}
		if delivered {
			skipped++ // already sent during a previous attempt
			continue
		}

		keepAlive()
		err = send(ctx, subscription, notification)
		switch {
		case err == nil:
			// the article is sent: record it, so that a new attempt does not send it twice
			recordErr := deliveries.RecordDelivery(models.Delivery{
				SubscriptionId: *subscription.Id, ArticleId: article.Article.Id, SentAt: time.Now(),
			})
			if recordErr != nil {
				// sent but not recorded: a new attempt may send it twice, but not acking could lose it for the others
				return channels.Retryable(databaseRetryDelay, fmt.Errorf("recording delivery to %s: %w", subscription.Id, recordErr))
			}
			sent++

		case channels.IsPermanent(err):
			// refused for good: noted for the client, the other subscriptions still get the article
			logrus.Warnf("subscription %s refused article %s for good : %s", subscription.Id, article.Article.Id, err.Error())
			setLastError(subscription, err)

		default:
			// unavailable for now: the article will be sent again later, keep the longest delay asked
			setLastError(subscription, err)
			temporaryFailures = append(temporaryFailures, fmt.Sprintf("%s (%s)", subscription.Id, err.Error()))
			retryDelay = max(retryDelay, channels.RetryDelay(err))
		}
	}

	logrus.Infof("article %s : sent to %d subscription(s), %d already served, %d to retry",
		article.Article.Id, sent, skipped, len(temporaryFailures))

	if len(temporaryFailures) > 0 {
		return channels.Retryable(retryDelay, fmt.Errorf("channels unavailable for %s", strings.Join(temporaryFailures, ", ")))
	}
	return nil
}

// send finds the channel of the subscription and sends, within sendTimeout
func send(ctx context.Context, subscription models.Subscription, notification channels.Notification) error {
	channel, found := channels.Get(subscription.Channel)
	if !found {
		// e.g. telegram while its token was removed: nothing will change until the configuration does
		return channels.Permanent(fmt.Errorf("channel %s is not configured on this notifier", subscription.Channel))
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return channel.Send(ctx, subscription.Target, notification)
}

func setLastError(subscription models.Subscription, cause error) {
	if err := subscriptions.SetLastError(*subscription.Id, cause.Error()); err != nil {
		logrus.Errorf("cannot write last_error of subscription %s : %s", subscription.Id, err.Error())
	}
}
