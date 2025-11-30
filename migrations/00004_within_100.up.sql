-- Add Google sub (Google user ID) to users table
ALTER TABLE holes
   ADD COLUMN within_100 BOOL,
    ADD COLUMN balls_lost numeric(2);