package models

import "time"

const (
	FormatSingleElim = "single_elim"
)

const (
	TournamentStatusDraft      = "draft"
	TournamentStatusOpen       = "open"
	TournamentStatusInProgress = "in_progress"
	TournamentStatusComplete   = "complete"
)

const (
	MatchStatusPending  = "pending"
	MatchStatusReady    = "ready"
	MatchStatusComplete = "complete"
)

const (
	UpdateStatusPending  = "pending"
	UpdateStatusApproved = "approved"
	UpdateStatusRejected = "rejected"
)

type Sport struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type SportFormat struct {
	SportID int64  `json:"sport_id"`
	Format  string `json:"format"`
	Enabled bool   `json:"enabled"`
}

type Tournament struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	SportID   int64     `json:"sport_id"`
	Format    string    `json:"format"`
	Status    string    `json:"status"`
	StartTime *time.Time `json:"start_time"`
	CreatedAt time.Time `json:"created_at"`
}

type Organizer struct {
	ID           int64     `json:"id"`
	TournamentID int64     `json:"tournament_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	CreatedAt    time.Time `json:"created_at"`
}

type Player struct {
	ID           int64     `json:"id"`
	TournamentID int64     `json:"tournament_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Rating       int       `json:"rating"`
	CreatedAt    time.Time `json:"created_at"`
}

type Match struct {
	ID           int64     `json:"id"`
	TournamentID int64     `json:"tournament_id"`
	Round        int       `json:"round"`
	Position     int       `json:"position"`
	Player1ID    *int64    `json:"player1_id"`
	Player2ID    *int64    `json:"player2_id"`
	WinnerID     *int64    `json:"winner_id"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type PlayerUpdateRequest struct {
	ID           int64     `json:"id"`
	PlayerID     int64     `json:"player_id"`
	TournamentID int64     `json:"tournament_id"`
	PatchJSON    []byte    `json:"patch_json"`
	Status       string    `json:"status"`
	ReviewedBy   *int64    `json:"reviewed_by_organizer_id"`
	CreatedAt    time.Time `json:"created_at"`
}
