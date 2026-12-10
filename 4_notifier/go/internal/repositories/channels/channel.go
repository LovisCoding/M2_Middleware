package channels

import (
	"context"
	"sort"
	"time"
)

// Notification
// What a channel sends: built from an enriched article, independent from any channel.
type Notification struct {
	ArticleId   string
	Title       string
	Url         string
	Summary     string
	SourceName  string
	Author      string
	Category    string
	Tags        []string
	PublishedAt time.Time
	Degraded    bool
}

// Channel
// A way to send a notification: Discord, mail, Telegram... Adding a new one (Slack, Mastodon...)
// means writing a type that implements this interface, and registering it in the registry below.
// Channels talk to the outside world, so they live with the repositories.
type Channel interface {
	// Name is the value of the "channel" field of a subscription
	Name() string
	// ValidateTarget checks that the target fits the channel (a webhook URL for Discord, an address for mail...)
	ValidateTarget(target string) error
	// Send sends the notification to the target
	Send(ctx context.Context, target string, notification Notification) error
}

var registry = map[string]Channel{}

// Register makes a channel available. Called at startup, before the server and the consumer start.
func Register(channel Channel) {
	registry[channel.Name()] = channel
}

// Get returns the channel with this name, and false if there is none.
func Get(name string) (Channel, bool) {
	channel, found := registry[name]
	return channel, found
}

// Names returns the names of the registered channels, sorted (used in error messages).
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
