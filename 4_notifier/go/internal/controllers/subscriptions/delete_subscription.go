package subscriptions

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/services/subscriptions"
	"net/http"
)

// DeleteSubscription
// @Tags         subscriptions
// @Summary      Delete a subscription.
// @Description  Its delivery history is deleted with it.
// @Param        id   path  string  true  "Subscription UUID"  format(uuid)
// @Success      204  "Deleted"
// @Failure      404  {object}  models.Problem  "No subscription with this id"
// @Failure      422  {object}  models.Problem  "The id is not a UUID"
// @Failure      500  {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions/{id} [delete]
func DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	err := subscriptions.DeleteSubscription(idFromContext(r))
	if err != nil {
		helpers.RespondError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
