package httpapi

import (
	"net/http"

	"tournament-backend/internal/models"
)

func (a *API) handleListSports(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(r.Context(), `
		SELECT id, name, slug
		FROM sports
		ORDER BY name ASC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load sports")
		return
	}
	defer rows.Close()

	var sports []models.Sport
	for rows.Next() {
		var sport models.Sport
		if err := rows.Scan(&sport.ID, &sport.Name, &sport.Slug); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read sports")
			return
		}
		sports = append(sports, sport)
	}

	writeJSON(w, http.StatusOK, sports)
}
