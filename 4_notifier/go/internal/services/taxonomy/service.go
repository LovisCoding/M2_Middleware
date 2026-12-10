package taxonomy

import (
	"context"
	"encoding/json"
	"fmt"
	"middleware/notifier/internal/models"
	repository "middleware/notifier/internal/repositories/taxonomy"
	"strings"
	"sync"

	"github.com/sirupsen/logrus"
)

// The known lists: written by the watcher goroutine, read by the HTTP handlers -> protected by a RWMutex
// (many readers at the same time, one writer).
var (
	mutex      sync.RWMutex
	tags       map[string]bool
	categories map[string]bool
)

// Run keeps the lists up to date with the KV store, until ctx is cancelled. Started in a goroutine.
func Run(ctx context.Context) {
	repository.Watch(ctx, func(value []byte) {
		if err := Replace(value); err != nil {
			logrus.Errorf("invalid taxonomy ignored, keeping the previous one : %s", err.Error())
		}
	})
}

// Replace
// A new list replaces the old one: a tag removed by the Analyzer is not accepted anymore.
func Replace(value []byte) error {
	var taxonomy models.Taxonomy
	if err := json.Unmarshal(value, &taxonomy); err != nil {
		return err
	}
	if len(taxonomy.Tags) == 0 || len(taxonomy.Categories) == 0 {
		return fmt.Errorf("tags and categories must not be empty")
	}

	newTags, newCategories := toSet(taxonomy.Tags), toSet(taxonomy.Categories)

	mutex.Lock()
	tags, categories = newTags, newCategories
	mutex.Unlock()

	logrus.Infof("taxonomy updated : %d tags, %d categories", len(newTags), len(newCategories))
	return nil
}

// IsKnown tells whether a taxonomy was received (used by the health check)
func IsKnown() bool {
	mutex.RLock()
	defer mutex.RUnlock()
	return tags != nil
}

// Validate
// Refuses a tag or a category that is not in the taxonomy (422).
// While no taxonomy is known, a non-empty filter cannot be checked: it is refused with a 503 (retry later),
// rather than accepting a subscription that might never match. An empty filter ("everything") is always fine.
func Validate(wantedTags []string, wantedCategories []string) error {
	if len(wantedTags) == 0 && len(wantedCategories) == 0 {
		return nil
	}

	mutex.RLock()
	defer mutex.RUnlock()

	if tags == nil {
		return fmt.Errorf("the list of tags and categories is not known yet (published by the Analyzer), retry later: %w", models.ErrServiceUnavailable)
	}
	if err := checkAll("tag", wantedTags, tags); err != nil {
		return err
	}
	return checkAll("category", wantedCategories, categories)
}

func checkAll(kind string, wanted []string, known map[string]bool) error {
	for _, value := range wanted {
		if !known[value] {
			return fmt.Errorf("%s %q does not exist, expected one of %s: %w",
				kind, value, strings.Join(sortedKeys(known), ", "), models.ErrUnprocessableEntity)
		}
	}
	return nil
}
