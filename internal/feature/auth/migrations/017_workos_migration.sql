-- Migration 999: WorkOS AuthKit integration
-- Adds workos_user_id for WorkOS user linking and makes password_hash nullable

-- Add WorkOS user ID column (unique index for fast lookups)
ALTER TABLE users ADD COLUMN IF NOT EXISTS workos_user_id TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_workos_user_id ON users(workos_user_id) WHERE workos_user_id IS NOT NULL;

-- Make password_hash nullable (WorkOS handles auth, no local passwords)
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;

-- Add index on email for WorkOS callback lookups
CREATE INDEX IF NOT EXISTS idx_users_email_lower ON users(LOWER(email));
