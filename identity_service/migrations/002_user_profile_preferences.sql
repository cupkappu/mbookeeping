ALTER TABLE users
ADD COLUMN IF NOT EXISTS name VARCHAR(255) NOT NULL DEFAULT '';

ALTER TABLE users
ADD COLUMN IF NOT EXISTS preferred_currency VARCHAR(3) NOT NULL DEFAULT 'HKD';

UPDATE users
SET preferred_currency = 'HKD'
WHERE preferred_currency IS NULL OR preferred_currency = '';
