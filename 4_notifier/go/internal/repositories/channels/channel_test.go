package channels

import (
	"net/http"
	"testing"
)

func TestValidateTarget(t *testing.T) {
	discord := NewDiscord(http.DefaultClient)
	mail := NewMail("localhost", "1025", "veille@example.org")
	telegram := NewTelegram(http.DefaultClient, "token")

	cases := []struct {
		channel Channel
		target  string
		valid   bool
	}{
		{discord, "https://discord.com/api/webhooks/123/abc", true},
		{discord, "https://canary.discord.com/api/webhooks/123/abc", true},
		{discord, "http://discord.com/api/webhooks/123/abc", false},
		{discord, "https://evil.com/api/webhooks/123/abc", false},
		{discord, "https://discord.com/channels/123", false},
		{discord, "someone@example.org", false},
		{mail, "someone@example.org", true},
		{mail, "Someone <someone@example.org>", false},
		{mail, "https://discord.com/api/webhooks/123/abc", false},
		{mail, "", false},
		{telegram, "123456789", true},
		{telegram, "-1001234567890", true},
		{telegram, "@my_channel", true},
		{telegram, "someone@example.org", false},
		{telegram, "12ab", false},
	}
	for _, c := range cases {
		err := c.channel.ValidateTarget(c.target)
		if (err == nil) != c.valid {
			t.Errorf("%s %q: expected valid=%v, got error %v", c.channel.Name(), c.target, c.valid, err)
		}
	}
}
