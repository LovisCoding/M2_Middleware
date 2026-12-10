package deliveries

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"

	"github.com/google/uuid"
)

// IsDelivered
// Answers "did I already send this article to this subscription?"
func IsDelivered(subscriptionId uuid.UUID, articleId uuid.UUID) (bool, error) {
	var count int
	err := helpers.DB.QueryRow("SELECT COUNT(*) FROM deliveries WHERE subscription_id = ? AND article_id = ?",
		subscriptionId.String(), articleId.String()).Scan(&count)
	return count > 0, err
}

// RecordDelivery
// Stores the delivery and updates the state of the subscription (last_sent_at, last_error cleared),
// in one transaction: either both are written, or none.
// INSERT OR IGNORE: recording the same delivery twice is not an error (idempotent).
func RecordDelivery(delivery models.Delivery) error {
	transaction, err := helpers.DB.Begin()
	if err != nil {
		return err
	}
	// Rollback does nothing once Commit succeeded
	defer transaction.Rollback()

	sentAt := delivery.SentAt.UTC()
	_, err = transaction.Exec(`INSERT OR IGNORE INTO deliveries (subscription_id, article_id, sent_at)
		VALUES (?, ?, ?)`,
		delivery.SubscriptionId.String(), delivery.ArticleId.String(), sentAt)
	if err != nil {
		return err
	}

	_, err = transaction.Exec("UPDATE subscriptions SET last_sent_at = ?, last_error = NULL WHERE id = ?",
		sentAt, delivery.SubscriptionId.String())
	if err != nil {
		return err
	}

	return transaction.Commit()
}
