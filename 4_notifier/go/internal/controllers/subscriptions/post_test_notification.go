package subscriptions

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/services/notifications"
	"net/http"
)

// PostSubscriptionTest
// @Tags         subscriptions
// @Summary      Send a fake article to a subscription, now.
// @Description  Checks the configuration of a subscription (webhook, address, chat id) without waiting for a real article.
// @Description  Nothing is recorded: last_sent_at and last_error are not changed.
// @Param        id   path  string  true  "Subscription UUID"  format(uuid)
// @Success      204  "Sent"
// @Failure      404  {object}  models.Problem  "No subscription with this id"
// @Failure      422  {object}  models.Problem  "The id is not a UUID"
// @Failure      502  {object}  models.Problem  "The channel refused the message (e.g. deleted webhook)"
// @Failure      503  {object}  models.Problem  "The channel is unavailable or overloaded, or not configured"
// @Failure      500  {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions/{id}/test [post]
func PostSubscriptionTest(w http.ResponseWriter, r *http.Request) {
	err := notifications.SendTest(r.Context(), idFromContext(r))
	if err != nil {
		helpers.RespondError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
