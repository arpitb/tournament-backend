package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"tournament-backend/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type createPlayerRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Rating int    `json:"rating"`
}

type updatePlayerRequest struct {
	Name   *string `json:"name"`
	Email  *string `json:"email"`
	Rating *int    `json:"rating"`
}

func (a *API) handleCreatePlayer(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	var req createPlayerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}

	var player models.Player
	err = a.DB.QueryRow(r.Context(), `
		INSERT INTO players (tournament_id, name, email, rating)
		VALUES ($1, $2, $3, $4)
		RETURNING id, tournament_id, name, email, rating, created_at
	`, tournamentID, req.Name, req.Email, req.Rating).Scan(
		&player.ID,
		&player.TournamentID,
		&player.Name,
		&player.Email,
		&player.Rating,
		&player.CreatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create player")
		return
	}

	writeJSON(w, http.StatusCreated, player)
}

func (a *API) handleListPlayers(w http.ResponseWriter, r *http.Request) {
	tournamentID, err := parseID(chi.URLParam(r, "tournamentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tournament id")
		return
	}

	rows, err := a.DB.Query(r.Context(), `
		SELECT id, tournament_id, name, email, rating, created_at
		FROM players
		WHERE tournament_id=$1
		ORDER BY created_at ASC
	`, tournamentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list players")
		return
	}
	defer rows.Close()

	var players []models.Player
	for rows.Next() {
		var p models.Player
		if err := rows.Scan(&p.ID, &p.TournamentID, &p.Name, &p.Email, &p.Rating, &p.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to read players")
			return
		}
		players = append(players, p)
	}

	writeJSON(w, http.StatusOK, players)
}

func (a *API) handleRequestPlayerUpdate(w http.ResponseWriter, r *http.Request) {
	playerID, err := parseID(chi.URLParam(r, "playerID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid player id")
		return
	}

	var req updatePlayerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == nil && req.Email == nil && req.Rating == nil {
		writeError(w, http.StatusBadRequest, "at least one field must be provided")
		return
	}

	var tournamentID int64
	if err := a.DB.QueryRow(r.Context(), `
		SELECT tournament_id
		FROM players
		WHERE id=$1
	`, playerID).Scan(&tournamentID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "player not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load player")
		return
	}

	patch := map[string]any{}
	if req.Name != nil {
		patch["name"] = *req.Name
	}
	if req.Email != nil {
		patch["email"] = *req.Email
	}
	if req.Rating != nil {
		patch["rating"] = *req.Rating
	}

	payload, err := json.Marshal(patch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encode update")
		return
	}

	var update models.PlayerUpdateRequest
	err = a.DB.QueryRow(r.Context(), `
		INSERT INTO player_update_requests (player_id, tournament_id, patch_json, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, player_id, tournament_id, patch_json, status, reviewed_by_organizer_id, created_at
	`, playerID, tournamentID, payload, models.UpdateStatusPending).Scan(
		&update.ID,
		&update.PlayerID,
		&update.TournamentID,
		&update.PatchJSON,
		&update.Status,
		&update.ReviewedBy,
		&update.CreatedAt,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create update request")
		return
	}

	writeJSON(w, http.StatusCreated, update)
}
