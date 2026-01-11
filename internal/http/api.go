package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	DB *pgxpool.Pool
}

func New(db *pgxpool.Pool) *API {
	return &API{DB: db}
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	r.Get("/healthz", a.handleHealth)

	r.Route("/sports", func(r chi.Router) {
		r.Get("/", a.handleListSports)
	})

	r.Route("/tournaments", func(r chi.Router) {
		r.Post("/", a.handleCreateTournament)
		r.Get("/", a.handleListTournaments)
		r.Route("/{tournamentID}", func(r chi.Router) {
			r.Get("/", a.handleGetTournament)
			r.Post("/open", a.handleOpenTournament)
			r.Post("/start", a.handleStartTournament)
			r.Post("/players", a.handleCreatePlayer)
			r.Get("/players", a.handleListPlayers)
			r.Post("/organizers", a.handleCreateOrganizer)
			r.Get("/organizers", a.handleListOrganizers)
			r.Get("/matches", a.handleListMatches)
			r.Get("/player-update-requests", a.handleListPlayerUpdateRequests)
		})
	})

	r.Route("/players", func(r chi.Router) {
		r.Patch("/{playerID}", a.handleRequestPlayerUpdate)
	})

	r.Route("/player-update-requests", func(r chi.Router) {
		r.Post("/{requestID}/approve", a.handleApprovePlayerUpdate)
		r.Post("/{requestID}/reject", a.handleRejectPlayerUpdate)
	})

	r.Route("/matches", func(r chi.Router) {
		r.Post("/{matchID}/report-result", a.handleReportMatchResult)
	})

	return r
}
