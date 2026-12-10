package helpers

import (
	"encoding/json"
	"fmt"
	"middleware/notifier/internal/models"
	"net/http"
)

// A subscription is a few hundred bytes: 1 MiB is plenty, and protects the service from huge bodies.
const maxBodyBytes = 1 << 20

// DecodeJSON
// Reads the JSON body of the request into value. A body that is not valid JSON is a bad request (400).
func DecodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	err := json.NewDecoder(r.Body).Decode(value)
	if err != nil {
		return fmt.Errorf("body is not a valid JSON object (%s): %w", err.Error(), models.ErrBadRequest)
	}
	return nil
}
