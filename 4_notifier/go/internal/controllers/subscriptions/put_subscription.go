package subscriptions

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/services/subscriptions"
	"net/http"
)

// PutSubscription
// @Tags         subscriptions
// @Summary      Replace a subscription.
// @Description  Every writable field is replaced. id, created_at, last_sent_at and last_error are kept.
// @Accept       json
// @Produce      json
// @Param        id            path      string                    true  "Subscription UUID"  format(uuid)
// @Param        subscription  body      models.SubscriptionInput  true  "The subscription"
// @Success      200           {object}  models.Subscription
// @Failure      400           {object}  models.Problem  "Body is not valid JSON"
// @Failure      404           {object}  models.Problem  "No subscription with this id"
// @Failure      422           {object}  models.Problem  "The id is not a UUID, or a field is invalid"
// @Failure      500           {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions/{id} [put]
func PutSubscription(w http.ResponseWriter, r *http.Request) {
	var input models.SubscriptionInput
	if err := helpers.DecodeJSON(w, r, &input); err != nil {
		helpers.RespondError(w, err)
		return
	}

	updated, err := subscriptions.UpdateSubscription(idFromContext(r), input)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}
	helpers.RespondJSON(w, http.StatusOK, updated)
}
