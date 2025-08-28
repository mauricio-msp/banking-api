-- Write your migrate up statements here
CREATE TABLE IF NOT EXISTS accounts(
  id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
  category VARCHAR(50) NOT NULL CHECK (category IN ('personal', 'business')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
)
---- create above / drop below ----
DROP TABLE IF EXISTS accounts;

-- Write your migrate down statements here. If this migration is irreversible
-- Then delete the separator line above.
