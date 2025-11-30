-- Enable pgcrypto for gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
                                     id         UUID PRIMARY KEY,
                                     email      TEXT UNIQUE,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS rounds (
                                      id          UUID PRIMARY KEY,
                                      user_id     UUID NOT NULL REFERENCES users(id),
                                      course_name TEXT,
                                      tee_time    TIMESTAMPTZ NOT NULL,
                                      holes       INT NOT NULL DEFAULT 18,
                                      created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS holes (
                                     id           UUID PRIMARY KEY,
                                     round_id     UUID NOT NULL REFERENCES rounds(id),
                                     hole_number  INT NOT NULL,
                                     strokes      INT,
                                     putts        INT,
                                     updated_from TEXT,
                                     updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
                                     UNIQUE (round_id, hole_number)
);

DO $$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'club_category') THEN
            CREATE TYPE club_category AS ENUM (
                'driver', 'wood', 'hybrid', 'iron', 'wedge', 'putter', 'unknown'
                );
        END IF;
    END$$;

CREATE TABLE IF NOT EXISTS hole_shots (
                                          id         UUID PRIMARY KEY,
                                          hole_id    UUID NOT NULL REFERENCES holes(id),
                                          shot_order INT NOT NULL,
                                          club_label TEXT NOT NULL,
                                          club_cat   club_category NOT NULL,
                                          loft_deg   INT,
                                          distance_m NUMERIC,
                                          source     TEXT NOT NULL,
                                          created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS voice_events (
                                            id          UUID PRIMARY KEY,
                                            user_id     UUID NOT NULL REFERENCES users(id),
                                            round_id    UUID NOT NULL REFERENCES rounds(id),
                                            raw_text    TEXT NOT NULL,
                                            parsed_json JSONB,
                                            created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
