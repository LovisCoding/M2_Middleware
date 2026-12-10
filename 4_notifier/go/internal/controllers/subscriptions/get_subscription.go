package subscriptions

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/services/subscriptions"
	"net/http"
)

// GetSubscription
// @Tags         subscriptions
// @Summary      Get a subscription.
// @Produce      json
// @Param        id   path      string  true  "Subscription UUID"  format(uuid)
// @Success      200  {object}  models.Subscription
// @Failure      404  {object}  models.Problem  "No subscription with this id"
// @Failure      422  {object}  models.Problem  "The id is not a UUID"
// @Failure      500  {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions/{id} [get]
func GetSubscription(w http.ResponseWriter, r *http.Request) {
	subscription, err := subscriptions.GetSubscriptionById(idFromContext(r))
	if err != nil {
		helpers.RespondError(w, err)
		return
	}
	helpers.RespondJSON(w, http.StatusOK, subscription)
}
