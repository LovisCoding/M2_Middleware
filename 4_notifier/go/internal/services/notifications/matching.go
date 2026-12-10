package notifications

import (
	"fmt"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Matches
// Every filter that is set must match:
//
//	enabled
//	  AND (include_degraded OR article not degraded)
//	  AND (categories empty OR the category of the article is in categories)
//	  AND (tags empty OR at least one tag in common)
//
// Done in Go rather than in SQL: easier to read and to test, and there are few subscriptions.
func Matches(subscription models.Subscription, article models.EnrichedArticle) bool {
	if !subscription.Enabled {
		return false
	}
	if article.Analyzer.Degraded && !subscription.IncludeDegraded {
		return false
	}
	if len(subscription.Categories) > 0 && !contains(subscription.Categories, normalize(article.Category)) {
		return false
	}
	if len(subscription.Tags) > 0 && !shareOne(subscription.Tags, article.Tags) {
		return false
	}
	return true
}

func shareOne(wanted []string, articleTags []string) bool {
	for _, tag := range articleTags {
		if contains(wanted, normalize(tag)) {
			return true
		}
	}
	return false
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

// subscription filters are stored lowercased (see the validation), so are compared the article values
func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// validateArticle
// A message we can never process: retrying it will not change anything (Term).
func validateArticle(article models.EnrichedArticle) error {
	if article.Article.Id == uuid.Nil {
		return fmt.Errorf("article without id")
	}
	if strings.TrimSpace(article.Article.Title) == "" && strings.TrimSpace(article.Article.Url) == "" {
		return fmt.Errorf("article %s has neither title nor url", article.Article.Id)
	}
	return nil
}

// toNotification turns an enriched article into what a channel sends
func toNotification(article models.EnrichedArticle) channels.Notification {
	notification := channels.Notification{
		ArticleId:  article.Article.Id.String(),
		Title:      article.Article.Title,
		Url:        article.Article.Url,
		Summary:    article.Summary,
		SourceName: article.Article.SourceName,
		Category:   article.Category,
		Tags:       article.Tags,
		Degraded:   article.Analyzer.Degraded,
	}
	if notification.Url == "" {
		notification.Url = article.Article.CanonicalUrl
	}
	if notification.Summary == "" {
		// a degraded analysis may have no summary: the start of the article is better than nothing
		notification.Summary = article.Article.ContentExcerpt
	}
	if article.Article.Author != nil {
		notification.Author = *article.Article.Author
	}
	if article.Article.PublishedAt != nil {
		notification.PublishedAt = article.Article.PublishedAt.UTC()
	} else {
		notification.PublishedAt = time.Time{}
	}
	return notification
}
