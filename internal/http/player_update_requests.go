package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"tournament-backend/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type reviewUpdateRequest struct {
	OrganizerID int64 `json:"organizer_id"`
}

type playerPatch struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Rating *int    `json:"rating"`
}

func (a *API) handleListPlayerUpdateRequests(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	status := r.URL.Query().Get("status")

	query := `
		SELECT id, player_id, tournament_id, patch_json, status, reviewed_by_organizer_id, created_at
		FROM player_update_requests
		WHERE tournament_id=$1
	`
	args := []any{tournamentID}
	if status != "" {
		query += " AND status=$2"
		args = append(args, status)
	}
	query += " ORDER BY created_at ASC"

	rows, err := a.DB.Query(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list update requests")
		return
	}
	defer rows.Close()

	var updates []models.PlayerUpdateRequest
	for rows.Next() {
		var u models.PlayerUpdateRequest
		if err := rows.Scan(&u.ID, &u.PlayerID, &u.TournamentID, &u.PatchJSON, &u.Status, &u.ReviewedBy, &u.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read update requests")
			return
		}
		updates = append(updates, u)
	}

	writeJSON(w, http.StatusOK, updates)
}

func (a *API) handleApprovePlayerUpdate(w http.ResponseWriter, r *http.Request) {
	reqID, err := parseID(chi.URLParam(r, "requestID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req reviewUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.OrganizerID == 0 {
		writeError(w, http.StatusBadRequest, "organizer_id is required")
		return
	}

	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback(r.Context())

	var update models.PlayerUpdateRequest
	if err := tx.QueryRow(r.Context(), `
		SELECT id, player_id, tournament_id, patch_json, status
		FROM player_update_requests
		WHERE id=$1
		FOR UPDATE
	`, reqID).Scan(&update.ID, &update.PlayerID, &update.TournamentID, &update.PatchJSON, &update.Status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "update request not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load update request")
		return
	}

	if update.Status != models.UpdateStatusPending {
		writeError(w, http.StatusBadRequest, "update request already reviewed")
		return
	}

	if err := ensureOrganizer(r, tx, req.OrganizerID, update.TournamentID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var patch playerPatch
	if err := json.Unmarshal(update.PatchJSON, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid update payload")
		return
	}

	_, err = tx.Exec(r.Context(), `
		UPDATE players
		SET name=COALESCE($1, name), email=COALESCE($2, email), rating=COALESCE($3, rating)
		WHERE id=$4
	`, patch.Name, patch.Email, patch.Rating, update.PlayerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update player")
		return
	}

	_, err = tx.Exec(r.Context(), `
		UPDATE player_update_requests
		SET status=$1, reviewed_by_organizer_id=$2
		WHERE id=$3
	`, models.UpdateStatusApproved, req.OrganizerID, reqID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update request")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit update")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (a *API) handleRejectPlayerUpdate(w http.ResponseWriter, r *http.Request) {
	reqID, err := parseID(chi.URLParam(r, "requestID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req reviewUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.OrganizerID == 0 {
		writeError(w, http.StatusBadRequest, "organizer_id is required")
		return
	}

	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback(r.Context())

	var tournamentID int64
	var status string
	if err := tx.QueryRow(r.Context(), `
		SELECT tournament_id, status
		FROM player_update_requests
		WHERE id=$1
		FOR UPDATE
	`, reqID).Scan(&tournamentID, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "update request not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load update request")
		return
	}

	if status != models.UpdateStatusPending {
		writeError(w, http.StatusBadRequest, "update request already reviewed")
		return
	}

	if err := ensureOrganizer(r, tx, req.OrganizerID, tournamentID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, err = tx.Exec(r.Context(), `
		UPDATE player_update_requests
		SET status=$1, reviewed_by_organizer_id=$2
		WHERE id=$3
	`, models.UpdateStatusRejected, req.OrganizerID, reqID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update request")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit update")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

func ensureOrganizer(r *http.Request, tx pgx.Tx, organizerID int64, tournamentID int64) error {
	var id int64
	if err := tx.QueryRow(r.Context(), `
		SELECT id
		FROM organizers
		WHERE id=$1 AND tournament_id=$2
	`, organizerID, tournamentID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("organizer not found for tournament")
		}
		return errors.New("failed to validate organizer")
	}
	return nil
}
