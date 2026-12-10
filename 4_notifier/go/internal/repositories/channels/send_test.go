package channels

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func sampleNotification() Notification {
	return Notification{
		Title:       "Go 1.27 released 🎉",
		Url:         "https://go.dev/blog/go1.27",
		Summary:     "A new version of Go.",
		SourceName:  "Go blog",
		Category:    "release",
		Tags:        []string{"language"},
		PublishedAt: time.Date(2026, 9, 6, 17, 51, 23, 0, time.UTC),
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("short text must not change, got %q", got)
	}
	got := truncate(strings.Repeat("🎉", 300), 256)
	if utf8.RuneCountInString(got) != 256 || !strings.HasSuffix(got, "…") {
		t.Errorf("expected 256 characters ending with …, got %d characters", utf8.RuneCountInString(got))
	}
	if !utf8.ValidString(got) {
		t.Error("a cut text must stay valid UTF-8 (cut on characters, not bytes)")
	}
}

func TestDiscordSend(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		header    map[string]string
		body      string
		permanent bool
		delay     time.Duration
	}{
		{"sent", 204, nil, "", false, 0},
		{"rate limited", 429, map[string]string{"Retry-After": "2"}, `{"message":"You are being rate limited.","retry_after":0.529}`, false, time.Second},
		{"rate limited, header only", 429, map[string]string{"Retry-After": "7"}, `{}`, false, 7 * time.Second},
		{"server error", 502, nil, "", false, DefaultRetryDelay},
		{"deleted webhook", 404, nil, `{"message":"Unknown Webhook","code":10015}`, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var received map[string][]discordEmbed
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewDecoder(r.Body).Decode(&received)
				for key, value := range c.header {
					w.Header().Set(key, value)
				}
				w.WriteHeader(c.status)
				_, _ = io.WriteString(w, c.body)
			}))
			defer server.Close()

			err := NewDiscord(server.Client()).Send(context.Background(), server.URL, sampleNotification())
			if received["embeds"][0].Title != "Go 1.27 released 🎉" {
				t.Errorf("unexpected embed: %+v", received)
			}
			checkSendError(t, err, c.status < 300, c.permanent, c.delay)
			if c.name == "deleted webhook" && err.Error() != "discord answered 404: Unknown Webhook" {
				t.Errorf("unexpected message %q", err.Error())
			}
		})
	}
}

func TestDiscordEmbedLimits(t *testing.T) {
	notification := sampleNotification()
	notification.Title = strings.Repeat("é", 1000)
	notification.Summary = strings.Repeat("x", 10000)
	notification.Url = "not a url"
	embed := buildDiscordEmbed(notification)
	if length(embed.Title) != discordTitleMax || length(embed.Description) != discordDescriptionMax {
		t.Errorf("title %d, description %d characters", length(embed.Title), length(embed.Description))
	}
	if embed.Url != "" {
		t.Error("an invalid URL must not be sent to Discord")
	}
}

func TestTelegramSend(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		body      string
		permanent bool
		delay     time.Duration
	}{
		{"sent", 200, `{"ok":true,"result":{}}`, false, 0},
		{"rate limited", 429, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 5","parameters":{"retry_after":5}}`, false, 5 * time.Second},
		{"blocked", 403, `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`, true, 0},
		{"chat not found", 400, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var path string
			var received map[string]string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path = r.URL.Path
				_ = json.NewDecoder(r.Body).Decode(&received)
				w.WriteHeader(c.status)
				_, _ = io.WriteString(w, c.body)
			}))
			defer server.Close()

			telegram := NewTelegram(server.Client(), "123:SECRET")
			telegram.apiBaseUrl = server.URL
			err := telegram.Send(context.Background(), "-100123", sampleNotification())

			if path != "/bot123:SECRET/sendMessage" || received["chat_id"] != "-100123" {
				t.Errorf("unexpected request %s %+v", path, received)
			}
			checkSendError(t, err, c.status < 300, c.permanent, c.delay)
		})
	}
}

func TestTelegramUnreachableHidesToken(t *testing.T) {
	telegram := NewTelegram(&http.Client{Timeout: time.Second}, "123:SECRET")
	telegram.apiBaseUrl = "http://127.0.0.1:1" // nothing listens there
	err := telegram.Send(context.Background(), "42", sampleNotification())
	if err == nil || IsPermanent(err) {
		t.Fatalf("an unreachable server must be retryable, got %v", err)
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("the bot token leaked in the error: %q", err.Error())
	}
}

func TestTelegramTextLimit(t *testing.T) {
	notification := sampleNotification()
	notification.Summary = strings.Repeat("🎉", 5000)
	text := telegramText(notification)
	if length(text) > telegramMessageMax {
		t.Fatalf("message has %d characters", length(text))
	}
	if !strings.Contains(text, notification.Url) {
		t.Fatal("the link must never be cut")
	}
}

func checkSendError(t *testing.T, err error, success bool, permanent bool, delay time.Duration) {
	t.Helper()
	if success {
		if err != nil {
			t.Fatalf("expected success, got %v", err)
		}
		return
	}
	if err == nil {
		t.Fatal("expected an error")
	}
	if IsPermanent(err) != permanent {
		t.Fatalf("permanent=%v expected, got %v (%v)", permanent, IsPermanent(err), err)
	}
	if !permanent && RetryDelay(err) != delay {
		t.Fatalf("expected a delay of %s, got %s", delay, RetryDelay(err))
	}
}
