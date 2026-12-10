package channels

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

// truncate
// Limits text to max characters (runes, not bytes: "🎉" is 1 character but 4 bytes),
// ending a cut text with "…" so the reader knows it was cut.
func truncate(text string, max int) string {
	text = strings.TrimSpace(text)
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(text) <= max {
		return text
	}
	runes := []rune(text)
	return strings.TrimSpace(string(runes[:max-1])) + "…"
}

// length counts characters, not bytes
func length(text string) int {
	return utf8.RuneCountInString(text)
}

// oneLine removes line breaks: a title must stay on one line (and must never inject a mail header)
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// authorLine: "Source — Author", or only the one that is known
func authorLine(notification Notification) string {
	parts := []string{}
	for _, part := range []string{notification.SourceName, notification.Author} {
		if part = oneLine(part); part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " — ")
}

// tagsLine: "release · ai, security (analyzed without AI)"
func tagsLine(notification Notification) string {
	parts := []string{}
	if notification.Category != "" {
		parts = append(parts, notification.Category)
	}
	if len(notification.Tags) > 0 {
		parts = append(parts, strings.Join(notification.Tags, ", "))
	}
	line := strings.Join(parts, " · ")
	if notification.Degraded {
		line = strings.TrimSpace(line + " (analyzed without AI)")
	}
	return line
}

func isHttpUrl(text string) bool {
	parsed, err := url.Parse(text)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
