-- Write your migrate up statements here
CREATE TABLE IF NOT EXISTS business_accounts(
    id UUID PRIMARY KEY NOT NULL,
    fantasy_name VARCHAR(255) NOT NULL,
    corporate_email VARCHAR(255) UNIQUE NOT NULL,
    phone_number VARCHAR(20),
    age INT NOT NULL CHECK (age >= 0),
    invoicing NUMERIC(12, 2) NOT NULL CHECK (invoicing >= 0),
    balance NUMERIC(14, 2) NOT NULL DEFAULT 0.00 CHECK (balance >= 0),
    category VARCHAR(50) NOT NULL CHECK (category IN ('personal', 'business')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_account FOREIGN KEY (id) REFERENCES accounts(id) ON DELETE CASCADE
)
---- create above / drop below ----
DROP TABLE IF EXISTS business_accounts;

-- Write your migrate down statements here. If this migration is irreversible
-- Then delete the separator line above.