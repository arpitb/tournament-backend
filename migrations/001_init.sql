CREATE TABLE sports (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE
);

CREATE TABLE sport_formats (
    sport_id BIGINT NOT NULL REFERENCES sports(id) ON DELETE CASCADE,
    format TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (sport_id, format)
);

CREATE TABLE tournaments (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    sport_id BIGINT NOT NULL REFERENCES sports(id),
    format TEXT NOT NULL,
    status TEXT NOT NULL,
    start_time TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE organizers (
    id BIGSERIAL PRIMARY KEY,
    tournament_id BIGINT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE players (
    id BIGSERIAL PRIMARY KEY,
    tournament_id BIGINT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    rating INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE matches (
    id BIGSERIAL PRIMARY KEY,
    tournament_id BIGINT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    round INTEGER NOT NULL,
    position INTEGER NOT NULL,
    player1_id BIGINT NULL REFERENCES players(id),
    player2_id BIGINT NULL REFERENCES players(id),
    winner_id BIGINT NULL REFERENCES players(id),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tournament_id, round, position)
);

CREATE TABLE player_update_requests (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    tournament_id BIGINT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    patch_json JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    reviewed_by_organizer_id BIGINT NULL REFERENCES organizers(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_players_tournament ON players(tournament_id);
CREATE INDEX idx_matches_tournament ON matches(tournament_id);
CREATE INDEX idx_requests_tournament ON player_update_requests(tournament_id);

INSERT INTO sports (name, slug) VALUES ('Badminton', 'badminton');
INSERT INTO sport_formats (sport_id, format, enabled)
SELECT id, 'single_elim', TRUE FROM sports WHERE slug='badminton';
