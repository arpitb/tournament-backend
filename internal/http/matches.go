package httpapi

import (
	"errors"
	"net/http"

	"tournament-backend/internal/models"
	"tournament-backend/internal/services/formats"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type reportResultRequest struct {
	WinnerID int64 `json:"winner_id"`
}

func (a *API) handleListMatches(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	rows, err := a.DB.Query(r.Context(), `
		SELECT id, tournament_id, round, position, player1_id, player2_id, winner_id, status, created_at
		FROM matches
		WHERE tournament_id=$1
		ORDER BY round ASC, position ASC
	`, tournamentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list matches")
		return
	}
	defer rows.Close()

	var matches []models.Match
	for rows.Next() {
		var m models.Match
		if err := rows.Scan(&m.ID, &m.TournamentID, &m.Round, &m.Position, &m.Player1ID, &m.Player2ID, &m.WinnerID, &m.Status, &m.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read matches")
			return
		}
		matches = append(matches, m)
	}

	writeJSON(w, http.StatusOK, matches)
}

func (a *API) handleReportMatchResult(w http.ResponseWriter, r *http.Request) {
	matchID, err := parseID(chi.URLParam(r, "matchID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}

	var req reportResultRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.WinnerID == 0 {
		writeError(w, http.StatusBadRequest, "winner_id is required")
		return
	}

	var format string
	var status string
	if err := a.DB.QueryRow(r.Context(), `
		SELECT t.format, t.status
		FROM tournaments t
		JOIN matches m ON m.tournament_id = t.id
		WHERE m.id=$1
	`, matchID).Scan(&format, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "match not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load match")
		return
	}

	if status != models.TournamentStatusInProgress {
		writeError(w, http.StatusBadRequest, "tournament must be in progress")
		return
	}

	engine, err := formats.Get(format)
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported tournament format")
		return
	}

	if err := engine.ReportResult(r.Context(), a.DB, matchID, req.WinnerID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "recorded"})
}
