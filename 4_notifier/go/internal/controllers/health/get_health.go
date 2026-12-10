package health

import (
	"fmt"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"middleware/notifier/internal/services/taxonomy"
	"net/http"
)

// GetHealth
// @Tags         health
// @Summary      Is the notifier working?
// @Description  200 when the notifier can work: database reachable and connected to NATS.
// @Description  An unknown taxonomy is not a failure: only subscriptions with filters are refused meanwhile.
// @Produce      json
// @Success      200  {object}  models.Health
// @Failure      503  {object}  models.Problem  "A dependency is unreachable"
// @Router       /health [get]
func GetHealth(w http.ResponseWriter, r *http.Request) {
	err := helpers.DB.PingContext(r.Context())
	if err != nil {
		helpers.RespondError(w, fmt.Errorf("database unreachable: %w", models.ErrServiceUnavailable))
		return
	}

	if !helpers.IsNatsConnected() {
		helpers.RespondError(w, fmt.Errorf("not connected to NATS: %w", models.ErrServiceUnavailable))
		return
	}

	health := models.Health{Status: "ok", Nats: "connected", Taxonomy: "unknown"}
	if taxonomy.IsKnown() {
		health.Taxonomy = "known"
	}
	helpers.RespondJSON(w, http.StatusOK, health)
}
