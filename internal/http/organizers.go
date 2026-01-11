package httpapi

import (
	"net/http"

	"tournament-backend/internal/models"

	"github.com/go-chi/chi/v5"
)

type createOrganizerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (a *API) handleCreateOrganizer(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	var req createOrganizerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}

	var organizer models.Organizer
	err = a.DB.QueryRow(r.Context(), `
		INSERT INTO organizers (tournament_id, name, email)
		VALUES ($1, $2, $3)
		RETURNING id, tournament_id, name, email, created_at
	`, tournamentID, req.Name, req.Email).Scan(
		&organizer.ID,
		&organizer.TournamentID,
		&organizer.Name,
		&organizer.Email,
		&organizer.CreatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create organizer")
		return
	}

	writeJSON(w, http.StatusCreated, organizer)
}

func (a *API) handleListOrganizers(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	rows, err := a.DB.Query(r.Context(), `
		SELECT id, tournament_id, name, email, created_at
		FROM organizers
		WHERE tournament_id=$1
		ORDER BY created_at ASC
	`, tournamentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list organizers")
		return
	}
	defer rows.Close()

	var organizers []models.Organizer
	for rows.Next() {
		var o models.Organizer
		if err := rows.Scan(&o.ID, &o.TournamentID, &o.Name, &o.Email, &o.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read organizers")
			return
		}
		organizers = append(organizers, o)
	}

	writeJSON(w, http.StatusOK, organizers)
}
