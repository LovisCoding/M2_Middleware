package taxonomy

import (
	"context"
	"errors"
	"middleware/notifier/internal/helpers"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"
)

const (
	bucketName = "TAXONOMY"
	keyName    = "taxonomy"
	retryDelay = 10 * time.Second
)

// Watch
// Calls onChange with the current value of the key, then with every new value, until ctx is cancelled.
// While the bucket or the key does not exist (the Analyzer was never started), it retries regularly.
// If the watch stops (connection lost), it starts again.
func Watch(ctx context.Context, onChange func(value []byte)) {
	for {
		err := watchOnce(ctx, onChange)
		if ctx.Err() != nil {
			return
		}
		logrus.Warnf("taxonomy : %s, retrying in %s", err.Error(), retryDelay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(retryDelay):
		}
	}
}

func watchOnce(ctx context.Context, onChange func(value []byte)) error {
	bucket, err := helpers.JetStream.KeyValue(ctx, bucketName)
	if errors.Is(err, jetstream.ErrBucketNotFound) {
		return errors.New("bucket TAXONOMY not found, the Analyzer has not published it yet")
	}
	if err != nil {
		return err
	}

	// A watcher first sends the current value (if any), then nil ("you have every existing value"),
	// then every modification: no need for a separate Get.
	watcher, err := bucket.Watch(ctx, keyName)
	if err != nil {
		return err
	}
	defer watcher.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case entry, open := <-watcher.Updates():
			if !open {
				return errors.New("watch stopped")
			}
			if entry == nil {
				continue // end of the existing values: the next ones are modifications
			}
			if entry.Operation() == jetstream.KeyValuePut {
				onChange(entry.Value())
			} else {
				// deleted or purged: we keep the last known list rather than refusing everything
				logrus.Warn("taxonomy key deleted in the KV store, keeping the last known list")
			}
		}
	}
}
