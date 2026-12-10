package subscriptions

import (
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/services/subscriptions"
	"net/http"
)

// PostSubscription
// @Tags         subscriptions
// @Summary      Create a subscription.
// @Description  The id, created_at, last_sent_at and last_error are set by the server.
// @Description  An empty tags or categories filter means "everything". enabled defaults to true.
// @Accept       json
// @Produce      json
// @Param        subscription  body      models.SubscriptionInput  true  "The subscription"
// @Success      201           {object}  models.Subscription
// @Header       201           {string}  Location        "/subscriptions/{id}"
// @Failure      400           {object}  models.Problem  "Body is not valid JSON"
// @Failure      422           {object}  models.Problem  "A field is invalid (unknown channel, target not fitting the channel...)"
// @Failure      500           {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions [post]
func PostSubscription(w http.ResponseWriter, r *http.Request) {
	var input models.SubscriptionInput
	if err := helpers.DecodeJSON(w, r, &input); err != nil {
		helpers.RespondError(w, err)
		return
	}

	created, err := subscriptions.CreateSubscription(input)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}

	w.Header().Set("Location", "/subscriptions/"+created.Id.String())
	helpers.RespondJSON(w, http.StatusCreated, created)
}
