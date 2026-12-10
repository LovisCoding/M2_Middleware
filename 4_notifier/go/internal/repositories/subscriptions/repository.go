package subscriptions

import (
	"database/sql"
	"encoding/json"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"strings"

	"github.com/google/uuid"
)

const selectColumns = `SELECT id, label, channel, target, tags, categories, include_degraded, enabled,
	created_at, last_sent_at, last_error FROM subscriptions`

// GetAllSubscriptions
// Returns the subscriptions matching the filter, oldest first. A nil filter field is ignored.
func GetAllSubscriptions(filter models.SubscriptionFilter) ([]models.Subscription, error) {
	var conditions []string
	var args []any
	if filter.Channel != nil {
		conditions = append(conditions, "channel = ?")
		args = append(args, *filter.Channel)
	}
	if filter.Enabled != nil {
		conditions = append(conditions, "enabled = ?")
		args = append(args, *filter.Enabled)
	}

	query := selectColumns
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at"

	rows, err := helpers.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subscriptions := []models.Subscription{}
	for rows.Next() {
		subscription, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, *subscription)
	}
	return subscriptions, rows.Err()
}

// GetSubscriptionById
// Returns sql.ErrNoRows when there is no corresponding subscription.
func GetSubscriptionById(id uuid.UUID) (*models.Subscription, error) {
	rows, err := helpers.DB.Query(selectColumns+" WHERE id = ?", id.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	return scanSubscription(rows)
}

func InsertSubscription(subscription models.Subscription) error {
	tags, categories, err := encodeFilters(subscription)
	if err != nil {
		return err
	}
	_, err = helpers.DB.Exec(`INSERT INTO subscriptions
		(id, label, channel, target, tags, categories, include_degraded, enabled, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		subscription.Id.String(), subscription.Label, subscription.Channel, subscription.Target,
		tags, categories, subscription.IncludeDegraded, subscription.Enabled, subscription.CreatedAt.UTC())
	return err
}

// UpdateSubscription
// Replaces the writable fields. id, created_at, last_sent_at and last_error are kept.
// Returns sql.ErrNoRows when there is no corresponding subscription.
func UpdateSubscription(subscription models.Subscription) error {
	tags, categories, err := encodeFilters(subscription)
	if err != nil {
		return err
	}
	result, err := helpers.DB.Exec(`UPDATE subscriptions
		SET label = ?, channel = ?, target = ?, tags = ?, categories = ?, include_degraded = ?, enabled = ?
		WHERE id = ?`,
		subscription.Label, subscription.Channel, subscription.Target, tags, categories,
		subscription.IncludeDegraded, subscription.Enabled, subscription.Id.String())
	if err != nil {
		return err
	}
	return errNoRowsIfNoneAffected(result)
}

// DeleteSubscription
// Its deliveries are removed too (ON DELETE CASCADE).
// Returns sql.ErrNoRows when there is no corresponding subscription.
func DeleteSubscription(id uuid.UUID) error {
	result, err := helpers.DB.Exec("DELETE FROM subscriptions WHERE id = ?", id.String())
	if err != nil {
		return err
	}
	return errNoRowsIfNoneAffected(result)
}

// SetLastError
// Records why the last sending failed for good (deleted webhook, invalid address...).
func SetLastError(id uuid.UUID, message string) error {
	_, err := helpers.DB.Exec("UPDATE subscriptions SET last_error = ? WHERE id = ?", message, id.String())
	return err
}

// scanSubscription
// Reads the current row. JSON columns are decoded, NULL columns become nil pointers.
func scanSubscription(rows *sql.Rows) (*models.Subscription, error) {
	var subscription models.Subscription
	var id uuid.UUID
	var tags, categories string
	var lastSentAt sql.NullTime
	var lastError sql.NullString

	err := rows.Scan(&id, &subscription.Label, &subscription.Channel, &subscription.Target, &tags, &categories,
		&subscription.IncludeDegraded, &subscription.Enabled, &subscription.CreatedAt, &lastSentAt, &lastError)
	if err != nil {
		return nil, err
	}

	subscription.Id = &id
	if err = json.Unmarshal([]byte(tags), &subscription.Tags); err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(categories), &subscription.Categories); err != nil {
		return nil, err
	}
	if lastSentAt.Valid {
		sentAt := lastSentAt.Time.UTC()
		subscription.LastSentAt = &sentAt
	}
	if lastError.Valid {
		subscription.LastError = &lastError.String
	}
	subscription.CreatedAt = subscription.CreatedAt.UTC()
	return &subscription, nil
}

// encodeFilters
// tags and categories are stored as JSON arrays. A nil slice is stored as [] so it is never read back as null.
func encodeFilters(subscription models.Subscription) (string, string, error) {
	tags, err := json.Marshal(nonNil(subscription.Tags))
	if err != nil {
		return "", "", err
	}
	categories, err := json.Marshal(nonNil(subscription.Categories))
	if err != nil {
		return "", "", err
	}
	return string(tags), string(categories), nil
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func errNoRowsIfNoneAffected(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
