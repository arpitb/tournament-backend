package formats

import (
	"context"
	"errors"

	"tournament-backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUnknownFormat = errors.New("unknown tournament format")

type Engine interface {
	BuildBracket(ctx context.Context, db *pgxpool.Pool, tournamentID int64) error
	ReportResult(ctx context.Context, db *pgxpool.Pool, matchID int64, winnerID int64) error
}

func Get(format string) (Engine, error) {
	switch format {
	case models.FormatSingleElim:
		return &SingleElim{}, nil
	default:
		return nil, ErrUnknownFormat
	}
}
