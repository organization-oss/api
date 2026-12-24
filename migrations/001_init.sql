-- Minimal games-api schema; extend in migrations.
CREATE TABLE IF NOT EXISTS games (
  slug TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  kind TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS players (
  id UUID PRIMARY KEY,
  display_name TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS game_saves (
  player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  game_slug TEXT NOT NULL REFERENCES games(slug) ON DELETE CASCADE,
  state JSONB NOT NULL DEFAULT '{}'::jsonb,
  version INTEGER NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (player_id, game_slug)
);

CREATE TABLE IF NOT EXISTS scores (
  id BIGSERIAL PRIMARY KEY,
  player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  game_slug TEXT NOT NULL REFERENCES games(slug) ON DELETE CASCADE,
  score BIGINT NOT NULL,
  idempotency_key TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (player_id, game_slug, idempotency_key)
);

CREATE TABLE IF NOT EXISTS ratings (
  player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  game_slug TEXT NOT NULL REFERENCES games(slug) ON DELETE CASCADE,
  rating INTEGER NOT NULL DEFAULT 1200,
  games_played INTEGER NOT NULL DEFAULT 0,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (player_id, game_slug)
);

CREATE TABLE IF NOT EXISTS leaderboard_snapshots (
  game_slug TEXT NOT NULL REFERENCES games(slug) ON DELETE CASCADE,
  period TEXT NOT NULL,
  rows JSONB NOT NULL DEFAULT '[]'::jsonb,
  generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (game_slug, period)
);
