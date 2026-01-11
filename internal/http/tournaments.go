package httpapi

import (
	"errors"
	"net/http"
	"time"

	"tournament-backend/internal/models"
	"tournament-backend/internal/services/formats"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type createTournamentRequest struct {
	Name      string     `json:"name"`
	SportID   int64      `json:"sport_id"`
	Format    string     `json:"format"`
	StartTime *time.Time `json:"start_time"`
}

func (a *API) handleCreateTournament(w http.ResponseWriter, r *http.Request) {
	var req createTournamentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.SportID == 0 || req.Format == "" {
		writeError(w, http.StatusBadRequest, "name, sport_id, and format are required")
		return
	}

	allowed, err := a.isFormatAllowed(r, req.SportID, req.Format)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to validate format")
		return
	}
	if !allowed {
		writeError(w, http.StatusBadRequest, "format not allowed for sport")
		return
	}

	var tournament models.Tournament
	startTime := req.StartTime

	err = a.DB.QueryRow(r.Context(), `
		INSERT INTO tournaments (name, sport_id, format, status, start_time)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, sport_id, format, status, start_time, created_at
	`, req.Name, req.SportID, req.Format, models.TournamentStatusDraft, startTime).Scan(
		&tournament.ID,
		&tournament.Name,
		&tournament.SportID,
		&tournament.Format,
		&tournament.Status,
		&tournament.StartTime,
		&tournament.CreatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create tournament")
		return
	}

	writeJSON(w, http.StatusCreated, tournament)
}

func (a *API) handleListTournaments(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(r.Context(), `
		SELECT id, name, sport_id, format, status, start_time, created_at
		FROM tournaments
		ORDER BY created_at DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tournaments")
		return
	}
	defer rows.Close()

	var tournaments []models.Tournament
	for rows.Next() {
		var t models.Tournament
		if err := rows.Scan(&t.ID, &t.Name, &t.SportID, &t.Format, &t.Status, &t.StartTime, &t.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read tournaments")
			return
		}
		tournaments = append(tournaments, t)
	}

	writeJSON(w, http.StatusOK, tournaments)
}

func (a *API) handleGetTournament(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	var t models.Tournament
	if err := a.DB.QueryRow(r.Context(), `
		SELECT id, name, sport_id, format, status, start_time, created_at
		FROM tournaments
		WHERE id=$1
	`, id).Scan(&t.ID, &t.Name, &t.SportID, &t.Format, &t.Status, &t.StartTime, &t.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "tournament not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load tournament")
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func (a *API) handleOpenTournament(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	cmd, err := a.DB.Exec(r.Context(), `
		UPDATE tournaments
		SET status=$1
		WHERE id=$2 AND status=$3
	`, models.TournamentStatusOpen, id, models.TournamentStatusDraft)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to open tournament")
		return
	}
	if cmd.RowsAffected() == 0 {
		writeError(w, http.StatusBadRequest, "tournament not in draft state")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "open"})
}

func (a *API) handleStartTournament(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	var format string
	var status string
	if err := a.DB.QueryRow(r.Context(), `
		SELECT format, status
		FROM tournaments
		WHERE id=$1
	`, id).Scan(&format, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "tournament not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load tournament")
		return
	}

	if status != models.TournamentStatusOpen {
		writeError(w, http.StatusBadRequest, "tournament must be open to start")
		return
	}

	engine, err := formats.Get(format)
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported tournament format")
		return
	}

	if err := engine.BuildBracket(r.Context(), a.DB, id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, err = a.DB.Exec(r.Context(), `
		UPDATE tournaments
		SET status=$1
		WHERE id=$2
	`, models.TournamentStatusInProgress, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update tournament status")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}

func (a *API) isFormatAllowed(r *http.Request, sportID int64, format string) (bool, error) {
	var enabled bool
	if err := a.DB.QueryRow(r.Context(), `
		SELECT enabled
		FROM sport_formats
		WHERE sport_id=$1 AND format=$2
	`, sportID, format).Scan(&enabled); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return enabled, nil
}
