package subscriptions

import (
	"database/sql"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	repository "middleware/notifier/internal/repositories/subscriptions"
	"time"

	"github.com/google/uuid"
)

func GetAllSubscriptions(filter models.SubscriptionFilter) ([]models.Subscription, error) {
	subscriptions, err := repository.GetAllSubscriptions(filter)
	if err != nil {
		return nil, fmt.Errorf("retrieving subscriptions: %w", err)
	}
	return subscriptions, nil
}

func GetSubscriptionById(id uuid.UUID) (*models.Subscription, error) {
	subscription, err := repository.GetSubscriptionById(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("subscription %s: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("retrieving subscription %s: %w", id, err)
	}
	return subscription, nil
}

// CreateSubscription
// The id is a random UUID v4 chosen by the server. A subscription is enabled unless the client says otherwise.
func CreateSubscription(input models.SubscriptionInput) (*models.Subscription, error) {
	input, err := validateInput(input)
	if err != nil {
		return nil, err
	}

	id := uuid.New()
	subscription := fromInput(input)
	subscription.Id = &id
	subscription.CreatedAt = time.Now().UTC()

	err = repository.InsertSubscription(subscription)
	if err != nil {
		return nil, fmt.Errorf("creating subscription: %w", err)
	}
	return GetSubscriptionById(id)
}

// UpdateSubscription
// PUT replaces every writable field. The id is chosen by the server, so PUT cannot create (404 if missing).
func UpdateSubscription(id uuid.UUID, input models.SubscriptionInput) (*models.Subscription, error) {
	input, err := validateInput(input)
	if err != nil {
		return nil, err
	}

	subscription := fromInput(input)
	subscription.Id = &id

	err = repository.UpdateSubscription(subscription)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("subscription %s: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("updating subscription %s: %w", id, err)
	}
	return GetSubscriptionById(id)
}

func DeleteSubscription(id uuid.UUID) error {
	err := repository.DeleteSubscription(id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("subscription %s: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("deleting subscription %s: %w", id, err)
	}
	return nil
}

func fromInput(input models.SubscriptionInput) models.Subscription {
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	return models.Subscription{
		Label:           input.Label,
		Channel:         input.Channel,
		Target:          input.Target,
		Tags:            input.Tags,
		Categories:      input.Categories,
		IncludeDegraded: input.IncludeDegraded,
		Enabled:         enabled,
	}
}
