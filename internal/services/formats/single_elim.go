package formats

import (
	"context"
	"errors"
	"fmt"

	"tournament-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SingleElim struct{}

func (s *SingleElim) BuildBracket(ctx context.Context, db *pgxpool.Pool, tournamentID int64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var existing int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM matches WHERE tournament_id=$1`, tournamentID).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		return errors.New("matches already exist for tournament")
	}

	playerIDs, err := loadPlayers(ctx, tx, tournamentID)
	if err != nil {
		return err
	}
	if len(playerIDs) < 2 {
		return errors.New("need at least 2 players to start")
	}

	bracketSize := nextPowerOfTwo(len(playerIDs))
	rounds := roundsForBracket(bracketSize)

	for round := 1; round <= rounds; round++ {
		matchCount := bracketSize >> round
		for pos := 1; pos <= matchCount; pos++ {
			_, err := tx.Exec(ctx, `
				INSERT INTO matches (tournament_id, round, position, status)
				VALUES ($1, $2, $3, $4)
			`, tournamentID, round, pos, models.MatchStatusPending)
			if err != nil {
				return err
			}
		}
	}

	for idx := 0; idx < bracketSize; idx += 2 {
		pos := idx/2 + 1
		var p1, p2 *int64
		if idx < len(playerIDs) {
			p1 = &playerIDs[idx]
		}
		if idx+1 < len(playerIDs) {
			p2 = &playerIDs[idx+1]
		}

		status := models.MatchStatusPending
		var winner *int64
		if p1 != nil && p2 != nil {
			status = models.MatchStatusReady
		} else if p1 != nil || p2 != nil {
			status = models.MatchStatusComplete
			if p1 != nil {
				winner = p1
			} else {
				winner = p2
			}
		}

		_, err := tx.Exec(ctx, `
			UPDATE matches
			SET player1_id=$1, player2_id=$2, winner_id=$3, status=$4
			WHERE tournament_id=$5 AND round=1 AND position=$6
		`, p1, p2, winner, status, tournamentID, pos)
		if err != nil {
			return err
		}

		if winner != nil {
			if err := advanceWinner(ctx, tx, tournamentID, 1, pos, *winner); err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (s *SingleElim) ReportResult(ctx context.Context, db *pgxpool.Pool, matchID int64, winnerID int64) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var tournamentID int64
	var round, position int
	var player1ID, player2ID *int64
	var status string
	if err := tx.QueryRow(ctx, `
		SELECT tournament_id, round, position, player1_id, player2_id, status
		FROM matches
		WHERE id=$1
		FOR UPDATE
	`, matchID).Scan(&tournamentID, &round, &position, &player1ID, &player2ID, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("match not found")
		}
		return err
	}

	if status == models.MatchStatusComplete {
		return errors.New("match already complete")
	}

	if !winnerMatches(winnerID, player1ID, player2ID) {
		return errors.New("winner must be one of the match players")
	}

	_, err = tx.Exec(ctx, `
		UPDATE matches
		SET winner_id=$1, status=$2
		WHERE id=$3
	`, winnerID, models.MatchStatusComplete, matchID)
	if err != nil {
		return err
	}

	if err := advanceWinner(ctx, tx, tournamentID, round, position, winnerID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func loadPlayers(ctx context.Context, tx pgx.Tx, tournamentID int64) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		SELECT id
		FROM players
		WHERE tournament_id=$1
		ORDER BY id ASC
	`, tournamentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func advanceWinner(ctx context.Context, tx pgx.Tx, tournamentID int64, round int, position int, winnerID int64) error {
	nextRound := round + 1
	nextPosition := (position + 1) / 2

	var matchID int64
	var player1ID, player2ID *int64
	err := tx.QueryRow(ctx, `
		SELECT id, player1_id, player2_id
		FROM matches
		WHERE tournament_id=$1 AND round=$2 AND position=$3
		FOR UPDATE
	`, tournamentID, nextRound, nextPosition).Scan(&matchID, &player1ID, &player2ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	if position%2 == 1 {
		player1ID = &winnerID
	} else {
		player2ID = &winnerID
	}

	status := models.MatchStatusPending
	if player1ID != nil && player2ID != nil {
		status = models.MatchStatusReady
	}

	_, err = tx.Exec(ctx, `
		UPDATE matches
		SET player1_id=$1, player2_id=$2, status=$3
		WHERE id=$4
	`, player1ID, player2ID, status, matchID)
	return err
}

func nextPowerOfTwo(n int) int {
	power := 1
	for power < n {
		power <<= 1
	}
	return power
}

func roundsForBracket(size int) int {
	rounds := 0
	for size > 1 {
		size >>= 1
		rounds++
	}
	return rounds
}

func winnerMatches(winnerID int64, player1ID, player2ID *int64) bool {
	if player1ID != nil && *player1ID == winnerID {
		return true
	}
	if player2ID != nil && *player2ID == winnerID {
		return true
	}
	return false
}
