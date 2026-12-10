package subscriptions

import (
	"fmt"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/services/subscriptions"
	"net/http"
	"strconv"
	"strings"
)

// GetSubscriptions
// @Tags         subscriptions
// @Summary      List the subscriptions.
// @Description  Filters are optional and combinable.
// @Produce      json
// @Param        channel  query     string  false  "Only this channel"  example(discord)
// @Param        enabled  query     bool    false  "Only the enabled (true) or disabled (false) subscriptions"
// @Success      200      {array}   models.Subscription
// @Failure      422      {object}  models.Problem  "A filter is invalid"
// @Failure      500      {object}  models.Problem  "Something went wrong"
// @Router       /subscriptions [get]
func GetSubscriptions(w http.ResponseWriter, r *http.Request) {
	var filter models.SubscriptionFilter
	query := r.URL.Query()

	if query.Has("channel") {
		channel := strings.ToLower(strings.TrimSpace(query.Get("channel"))) // stored lowercased
		filter.Channel = &channel
	}
	if query.Has("enabled") {
		enabled, err := strconv.ParseBool(query.Get("enabled"))
		if err != nil {
			helpers.RespondError(w, fmt.Errorf("enabled must be true or false: %w", models.ErrUnprocessableEntity))
			return
		}
		filter.Enabled = &enabled
	}

	found, err := subscriptions.GetAllSubscriptions(filter)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}
	helpers.RespondJSON(w, http.StatusOK, found)
}
