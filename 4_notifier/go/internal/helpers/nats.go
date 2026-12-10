package helpers

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"
)

// The connection is set by a goroutine and read by the health check: atomic, to avoid a data race
var natsConnection atomic.Pointer[nats.Conn]

// JetStream is set once connected, before the taxonomy watcher and the consumer are started
var JetStream jetstream.JetStream

// How long to wait between two attempts when NATS is not reachable yet
const natsRetryDelay = 5 * time.Second

// ConnectNats
// Connects to NATS, retrying until it works or ctx is cancelled: the notifier may start before NATS
// (docker compose does not wait), its API keeps working in the meantime.
// Once connected, the client reconnects by itself if the connection is lost.
func ConnectNats(ctx context.Context, url string) error {
	for {
		connection, err := nats.Connect(url,
			nats.Name("notifier"),
			nats.MaxReconnects(-1), // never give up reconnecting once connected
			nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
				logrus.Warnf("disconnected from NATS : %v", err)
			}),
			nats.ReconnectHandler(func(c *nats.Conn) {
				logrus.Infof("reconnected to NATS (%s)", c.ConnectedUrl())
			}),
		)
		if err == nil {
			JetStream, err = jetstream.New(connection)
			if err != nil {
				connection.Close()
				return err
			}
			natsConnection.Store(connection)
			logrus.Infof("connected to NATS (%s)", connection.ConnectedUrl())
			return nil
		}

		logrus.Warnf("NATS unreachable (%s), retrying in %s", err.Error(), natsRetryDelay)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(natsRetryDelay):
		}
	}
}

// IsNatsConnected is used by the health check
func IsNatsConnected() bool {
	connection := natsConnection.Load()
	return connection != nil && connection.IsConnected()
}

// CreateArticlesStream
// Creates the stream ARTICLES if it does not exist yet, with the same configuration as the Ingestor:
// whichever service starts first creates it. If it already exists, it is kept as it is.
func CreateArticlesStream(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := JetStream.CreateStream(ctx, jetstream.StreamConfig{
		Name:       "ARTICLES",             // name of the stream
		Subjects:   []string{"ARTICLES.>"}, // every subject ARTICLES.*
		Storage:    jetstream.FileStorage,
		MaxAge:     72 * time.Hour,  // a message stays readable 3 days
		Duplicates: 2 * time.Minute, // duplicate window of Nats-Msg-Id
	})
	if errors.Is(err, jetstream.ErrStreamNameAlreadyInUse) {
		return nil
	}
	return err
}

// CloseNats
// Drain: stops receiving new messages, lets the ones in progress finish, then closes.
func CloseNats() {
	connection := natsConnection.Load()
	if connection == nil {
		return
	}
	if err := connection.Drain(); err != nil {
		logrus.Errorf("error while closing NATS : %s", err.Error())
	}
}
