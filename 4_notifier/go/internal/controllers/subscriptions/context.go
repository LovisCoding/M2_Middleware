package subscriptions

import (
	"context"
	"fmt"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// contextKey is a private type: no other package can write or overwrite our value in the context
type contextKey string

const subscriptionIdKey contextKey = "subscriptionId"

// Context
// Middleware of /subscriptions/{id}: parses the id, and puts it in the request context.
func Context(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subscriptionId, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			helpers.RespondError(w, fmt.Errorf("cannot parse id (%s) as UUID: %w", chi.URLParam(r, "id"), models.ErrUnprocessableEntity))
			return
		}
		ctx := context.WithValue(r.Context(), subscriptionIdKey, subscriptionId)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// idFromContext returns the id parsed by Context
func idFromContext(r *http.Request) uuid.UUID {
	return r.Context().Value(subscriptionIdKey).(uuid.UUID)
}
