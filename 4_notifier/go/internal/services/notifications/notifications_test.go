package notifications

import (
	"context"
	"errors"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/repositories/subscriptions"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

func article(category string, degraded bool, tags ...string) models.EnrichedArticle {
	return models.EnrichedArticle{
		Article:  models.Article{Id: uuid.New(), Title: "An article", Url: "https://example.org/a"},
		Summary:  "summary",
		Tags:     tags,
		Category: category,
		Analyzer: models.Analyzer{Degraded: degraded},
	}
}

func TestMatches(t *testing.T) {
	cases := []struct {
		name         string
		subscription models.Subscription
		article      models.EnrichedArticle
		expected     bool
	}{
		{"empty filters want everything", models.Subscription{Enabled: true}, article("news", false, "ai"), true},
		{"disabled", models.Subscription{Enabled: false}, article("news", false, "ai"), false},
		{"degraded refused", models.Subscription{Enabled: true}, article("news", true, "ai"), false},
		{"degraded accepted", models.Subscription{Enabled: true, IncludeDegraded: true}, article("news", true, "ai"), true},
		{"category in list", models.Subscription{Enabled: true, Categories: []string{"release", "news"}}, article("news", false), true},
		{"category not in list", models.Subscription{Enabled: true, Categories: []string{"release"}}, article("news", false), false},
		{"one tag in common", models.Subscription{Enabled: true, Tags: []string{"security", "ai"}}, article("news", false, "cloud", "AI"), true},
		{"no tag in common", models.Subscription{Enabled: true, Tags: []string{"security"}}, article("news", false, "cloud"), false},
		{"article without tags", models.Subscription{Enabled: true, Tags: []string{"security"}}, article("news", false), false},
		{"every filter must match", models.Subscription{Enabled: true, Tags: []string{"ai"}, Categories: []string{"release"}}, article("news", false, "ai"), false},
	}
	for _, c := range cases {
		if got := Matches(c.subscription, c.article); got != c.expected {
			t.Errorf("%s: expected %v, got %v", c.name, c.expected, got)
		}
	}
}

// fakeChannel answers according to the target: "ok", "gone" (permanent), "busy" (retryable)
type fakeChannel struct {
	sent map[string]int
	busy bool // "busy" targets become available when false
}

func (f *fakeChannel) Name() string                { return "fake" }
func (f *fakeChannel) ValidateTarget(string) error { return nil }
func (f *fakeChannel) Send(_ context.Context, target string, _ channels.Notification) error {
	switch {
	case target == "gone":
		return channels.Permanent(errors.New("fake answered 404: gone"))
	case target == "busy" && f.busy:
		return channels.Retryable(42*time.Second, errors.New("fake answered 429"))
	}
	f.sent[target]++
	return nil
}

func insert(t *testing.T, target string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	err := subscriptions.InsertSubscription(models.Subscription{
		Id: &id, Label: target, Channel: "fake", Target: target, Enabled: true, CreatedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestProcessArticle(t *testing.T) {
	if err := helpers.OpenDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	if err := helpers.CreateTables(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(helpers.CloseDB)

	fake := &fakeChannel{sent: map[string]int{}, busy: true}
	channels.Register(fake)
	insert(t, "ok")
	goneId := insert(t, "gone")
	busyId := insert(t, "busy")

	enriched := article("news", false, "ai")
	keepAlives := 0
	keepAlive := func() { keepAlives++ }

	// 1st attempt: "ok" served, "gone" refused for good, "busy" unavailable -> retry with its delay
	err := ProcessArticle(context.Background(), enriched, keepAlive)
	if err == nil || channels.IsPermanent(err) || channels.RetryDelay(err) != 42*time.Second {
		t.Fatalf("expected a retryable error of 42s, got %v", err)
	}
	if fake.sent["ok"] != 1 || keepAlives != 3 {
		t.Fatalf("sent=%v keepAlives=%d", fake.sent, keepAlives)
	}
	gone, _ := subscriptions.GetSubscriptionById(goneId)
	if gone.LastError == nil || *gone.LastError != "fake answered 404: gone" {
		t.Fatalf("last_error of the refused subscription not written: %+v", gone.LastError)
	}

	// 2nd attempt (NATS sent it again): "ok" is not sent twice, "busy" now works
	fake.busy = false
	if err = ProcessArticle(context.Background(), enriched, keepAlive); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if fake.sent["ok"] != 1 || fake.sent["busy"] != 1 {
		t.Fatalf("each subscription must receive the article exactly once, sent=%v", fake.sent)
	}
	busy, _ := subscriptions.GetSubscriptionById(busyId)
	if busy.LastSentAt == nil || busy.LastError != nil {
		t.Fatalf("a successful sending must set last_sent_at and clear last_error: %+v", busy)
	}

	// invalid message
	invalid := article("news", false)
	invalid.Article.Id = uuid.Nil
	if err = ProcessArticle(context.Background(), invalid, keepAlive); !errors.Is(err, ErrInvalidArticle) {
		t.Fatalf("expected ErrInvalidArticle, got %v", err)
	}
}
