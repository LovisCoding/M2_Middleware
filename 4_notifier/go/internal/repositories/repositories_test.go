package repositories_test

import (
	"database/sql"
	"errors"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/deliveries"
	"middleware/notifier/internal/repositories/subscriptions"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

// openTestDB opens a fresh database in a temporary directory, removed after the test
func openTestDB(t *testing.T) {
	t.Helper()
	if err := helpers.OpenDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	if err := helpers.CreateTables(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(helpers.CloseDB)
}

func newSubscription(channel string, enabled bool) models.Subscription {
	id := uuid.New()
	return models.Subscription{
		Id:         &id,
		Label:      "test",
		Channel:    channel,
		Target:     "someone@example.org",
		Tags:       []string{"ai", "security"},
		Categories: nil,
		Enabled:    enabled,
		CreatedAt:  time.Now().UTC().Truncate(time.Second),
	}
}

func TestSubscriptionCrud(t *testing.T) {
	openTestDB(t)

	subscription := newSubscription("mail", true)
	if err := subscriptions.InsertSubscription(subscription); err != nil {
		t.Fatal(err)
	}

	read, err := subscriptions.GetSubscriptionById(*subscription.Id)
	if err != nil {
		t.Fatal(err)
	}
	if read.Label != "test" || len(read.Tags) != 2 || read.Categories == nil || len(read.Categories) != 0 {
		t.Fatalf("unexpected subscription read back: %+v", read)
	}
	if !read.CreatedAt.Equal(subscription.CreatedAt) || read.LastSentAt != nil || read.LastError != nil {
		t.Fatalf("unexpected dates or error: %+v", read)
	}

	subscription.Label = "updated"
	subscription.Tags = []string{"cloud"}
	if err = subscriptions.UpdateSubscription(subscription); err != nil {
		t.Fatal(err)
	}
	read, _ = subscriptions.GetSubscriptionById(*subscription.Id)
	if read.Label != "updated" || len(read.Tags) != 1 || read.Tags[0] != "cloud" {
		t.Fatalf("update not applied: %+v", read)
	}

	if err = subscriptions.DeleteSubscription(*subscription.Id); err != nil {
		t.Fatal(err)
	}
	if _, err = subscriptions.GetSubscriptionById(*subscription.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows after delete, got %v", err)
	}
	if err = subscriptions.DeleteSubscription(*subscription.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on second delete, got %v", err)
	}
	if err = subscriptions.UpdateSubscription(subscription); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on update of a missing subscription, got %v", err)
	}
}

func TestSubscriptionFilters(t *testing.T) {
	openTestDB(t)

	for _, subscription := range []models.Subscription{
		newSubscription("mail", true),
		newSubscription("discord", true),
		newSubscription("discord", false),
	} {
		if err := subscriptions.InsertSubscription(subscription); err != nil {
			t.Fatal(err)
		}
	}

	discord, enabled := "discord", true
	cases := []struct {
		name     string
		filter   models.SubscriptionFilter
		expected int
	}{
		{"no filter", models.SubscriptionFilter{}, 3},
		{"channel", models.SubscriptionFilter{Channel: &discord}, 2},
		{"enabled", models.SubscriptionFilter{Enabled: &enabled}, 2},
		{"both", models.SubscriptionFilter{Channel: &discord, Enabled: &enabled}, 1},
	}
	for _, c := range cases {
		found, err := subscriptions.GetAllSubscriptions(c.filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != c.expected {
			t.Errorf("%s: expected %d subscriptions, got %d", c.name, c.expected, len(found))
		}
	}
}

func TestDeliveries(t *testing.T) {
	openTestDB(t)

	subscription := newSubscription("mail", true)
	if err := subscriptions.InsertSubscription(subscription); err != nil {
		t.Fatal(err)
	}
	if err := subscriptions.SetLastError(*subscription.Id, "smtp refused"); err != nil {
		t.Fatal(err)
	}

	articleId := uuid.New()
	delivered, err := deliveries.IsDelivered(*subscription.Id, articleId)
	if err != nil || delivered {
		t.Fatalf("nothing should be delivered yet (delivered=%v, err=%v)", delivered, err)
	}

	delivery := models.Delivery{SubscriptionId: *subscription.Id, ArticleId: articleId, SentAt: time.Now()}
	if err = deliveries.RecordDelivery(delivery); err != nil {
		t.Fatal(err)
	}
	// recording twice is not an error: the consumer may process the same message again
	if err = deliveries.RecordDelivery(delivery); err != nil {
		t.Fatalf("second record should be ignored, got %v", err)
	}

	delivered, _ = deliveries.IsDelivered(*subscription.Id, articleId)
	if !delivered {
		t.Fatal("article should be delivered")
	}
	read, _ := subscriptions.GetSubscriptionById(*subscription.Id)
	if read.LastSentAt == nil || read.LastError != nil {
		t.Fatalf("last_sent_at should be set and last_error cleared: %+v", read)
	}

	// deleting the subscription removes its deliveries (ON DELETE CASCADE)
	if err = subscriptions.DeleteSubscription(*subscription.Id); err != nil {
		t.Fatal(err)
	}
	var count int
	_ = helpers.DB.QueryRow("SELECT COUNT(*) FROM deliveries").Scan(&count)
	if count != 0 {
		t.Fatalf("deliveries should be removed with their subscription, %d left", count)
	}
}
