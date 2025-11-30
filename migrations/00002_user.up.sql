-- Add Google sub (Google user ID) to users table
ALTER TABLE IF EXISTS users
    ADD COLUMN IF NOT EXISTS google_sub VARCHAR UNIQUE;