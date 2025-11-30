-- Add Google sub (Google user ID) to users table
ALTER TABLE users
    ALTER COLUMN id SET DEFAULT gen_random_uuid();