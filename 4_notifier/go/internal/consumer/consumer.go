package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/services/notifications"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"
)

const (
	consumerName = "notifier"
	// Sending to several subscriptions takes longer than storing in a database (Archiver: 30s)
	ackWait    = 60 * time.Second
	maxDeliver = 5
)

// Run
// Entry point, like the controllers: consumes ARTICLES.enriched until ctx is cancelled. Started in a goroutine.
// The consumer is durable: NATS remembers what "notifier" already processed, a restart goes on where it stopped.
// The Archiver has its own durable consumer: each one receives every message, independently.
func Run(ctx context.Context) {
	setupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	consumer, err := helpers.JetStream.CreateOrUpdateConsumer(setupCtx, "ARTICLES", jetstream.ConsumerConfig{
		Durable:       consumerName,                // name of the consumer, remembered by the server
		FilterSubject: "ARTICLES.enriched",         // only the enriched articles
		AckPolicy:     jetstream.AckExplicitPolicy, // every message must be acknowledged
		AckWait:       ackWait,                     // without answer after this delay, the message is sent again
		MaxDeliver:    maxDeliver,                  // maximum number of deliveries of a same message
	})
	if err != nil {
		logrus.Fatalf("error while creating the consumer : %s", err.Error())
	}

	// The callback is called for each message, one after the other
	consumeContext, err := consumer.Consume(func(message jetstream.Msg) {
		handleMessage(ctx, message)
	})
	if err != nil {
		logrus.Fatalf("error while consuming : %s", err.Error())
	}
	logrus.Infof("consumer %s started on ARTICLES.enriched", consumerName)

	<-ctx.Done()
	consumeContext.Stop()
}

// handleMessage
// Reads, sends, then answers NATS, last:
//
//	everything sent (or refused for good)  -> Ack()               NATS will not send it again
//	a channel is unavailable (429, 5xx...)  -> NakWithDelay(d)     sent again after d (120s max)
//	invalid message                         -> Term()              retrying will not change anything
func handleMessage(ctx context.Context, message jetstream.Msg) {
	attempt := deliveryAttempt(message)

	var article models.EnrichedArticle
	if err := json.Unmarshal(message.Data(), &article); err != nil {
		terminate(message, "message is not a valid enriched article JSON : "+err.Error())
		return
	}

	// InProgress resets the AckWait timer: many slow channels must not make NATS think we died
	keepAlive := func() { _ = message.InProgress() }

	err := notifications.ProcessArticle(ctx, article, keepAlive)
	switch {
	case err == nil:
		if ackErr := message.Ack(); ackErr != nil {
			logrus.Errorf("cannot ack article %s : %s", article.Article.Id, ackErr.Error())
		}

	case errors.Is(err, notifications.ErrInvalidArticle):
		terminate(message, err.Error())

	case attempt >= maxDeliver:
		// NATS will not send it again: without this log, the article would silently never arrive
		logrus.Errorf("article %s given up after %d attempts, last error : %s", article.Article.Id, attempt, err.Error())
		terminate(message, "max deliveries reached")

	default:
		delay := channels.RetryDelay(err)
		logrus.Warnf("article %s : attempt %d/%d failed (%s), sent again in %s", article.Article.Id, attempt, maxDeliver, err.Error(), delay)
		if nakErr := message.NakWithDelay(delay); nakErr != nil {
			logrus.Errorf("cannot nak article %s : %s", article.Article.Id, nakErr.Error())
		}
	}
}

func terminate(message jetstream.Msg, reason string) {
	logrus.Errorf("message refused (Term) : %s", reason)
	if err := message.Term(); err != nil {
		logrus.Errorf("cannot term the message : %s", err.Error())
	}
}

// deliveryAttempt: 1 the first time NATS sends the message, 2 the second...
func deliveryAttempt(message jetstream.Msg) uint64 {
	metadata, err := message.Metadata()
	if err != nil {
		return 1
	}
	return metadata.NumDelivered
}
