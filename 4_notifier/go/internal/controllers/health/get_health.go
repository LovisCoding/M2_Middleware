package health

import (
	"fmt"
	"middleware/notifier/internal/helpers"
	"middleware/notifier/internal/models"
	"net/http"
)

// GetHealth
// @Tags         health
// @Summary      Is the notifier working?
// @Description  200 when the notifier can work, 503 when one of its dependencies is unreachable.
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

	helpers.RespondJSON(w, http.StatusOK, models.Health{Status: "ok"})
}
