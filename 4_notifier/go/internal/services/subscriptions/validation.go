package subscriptions

import (
	"fmt"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/repositories/channels"
	"middleware/notifier/internal/services/taxonomy"
	"strings"
)

// validateInput
// Checks every field a client sends, and normalizes them (trimmed, tags lowercased and without duplicates).
// An invalid subscription is refused with a 422: unknown channel, target that does not fit the channel, etc.
func validateInput(input models.SubscriptionInput) (models.SubscriptionInput, error) {
	input.Label = strings.TrimSpace(input.Label)
	if input.Label == "" {
		return input, fmt.Errorf("label must not be empty: %w", models.ErrUnprocessableEntity)
	}

	input.Channel = strings.ToLower(strings.TrimSpace(input.Channel))
	channel, found := channels.Get(input.Channel)
	if !found {
		return input, fmt.Errorf("channel %q does not exist, expected one of %s: %w",
			input.Channel, strings.Join(channels.Names(), ", "), models.ErrUnprocessableEntity)
	}

	input.Target = strings.TrimSpace(input.Target)
	if err := channel.ValidateTarget(input.Target); err != nil {
		return input, err
	}

	var err error
	if input.Tags, err = normalizeFilter("tags", input.Tags); err != nil {
		return input, err
	}
	if input.Categories, err = normalizeFilter("categories", input.Categories); err != nil {
		return input, err
	}
	// only the tags and categories published by the Analyzer can be asked for
	if err = taxonomy.Validate(input.Tags, input.Categories); err != nil {
		return input, err
	}
	return input, nil
}

// normalizeFilter
// An empty filter means "everything". Values are trimmed, lowercased and deduplicated.
func normalizeFilter(field string, values []string) ([]string, error) {
	normalized := []string{}
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			return nil, fmt.Errorf("%s must not contain an empty value: %w", field, models.ErrUnprocessableEntity)
		}
		if !seen[value] {
			seen[value] = true
			normalized = append(normalized, value)
		}
	}
	return normalized, nil
}
