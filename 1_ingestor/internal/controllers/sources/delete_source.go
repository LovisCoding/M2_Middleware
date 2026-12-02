package sources

import (
	"middleware/ingestor/internal/helpers"
	"middleware/ingestor/internal/services/sources"
	"net/http"

	"github.com/google/uuid"
)

// DeleteSource
// @Tags         sources
// @Summary      Delete a source.
// @Description  Remove a feed from the ones the ingestor polls.
// @Produce      json
// @Param        id             path      string  true  "Source id (uuid)"
// @Success      204            "Source deleted"
// @Failure      404            {object}  models.Problem  "Source not found"
// @Failure      422            {object}  models.Problem  "A field is invalid"
// @Failure      500            {object}  models.Problem  "Something went wrong"
// @Router       /sources/{id} [delete]
func DeleteSource(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sourceId, _ := ctx.Value("sourceId").(uuid.UUID) // getting key set in context.go

	err := sources.DeleteSource(&sourceId)
	if err != nil {
		helpers.RespondError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
