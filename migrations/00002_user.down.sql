-- Add Google sub (Google user ID) to users table
ALTER TABLE IF EXISTS users
    DROP COLUMN IF EXISTS google_sub ;