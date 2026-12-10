package taxonomy

import (
	"sort"
	"strings"
)

// toSet lowercases the values, like the filters of a subscription
func toSet(values []string) map[string]bool {
	set := map[string]bool{}
	for _, value := range values {
		if value = strings.ToLower(strings.TrimSpace(value)); value != "" {
			set[value] = true
		}
	}
	return set
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
