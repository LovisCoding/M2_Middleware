package helpers

import (
	"os"
	"strings"
)

// GetEnv
// Returns the environment variable, or defaultValue when it is not set.
func GetEnv(name string, defaultValue string) string {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}
	return value
}

// GetSecret
// Returns the secret NAME: read from the file NAME_FILE when it is set (Docker secrets), else the variable NAME.
// Secrets are never stored in the database nor in the Git repository.
func GetSecret(name string) (string, error) {
	path := os.Getenv(name + "_FILE")
	if path == "" {
		return os.Getenv(name), nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}
