-- name: CreateBusinessAccount :one
INSERT INTO 
  business_accounts (id, fantasy_name, corporate_email, phone_number, category, age, invoicing)
VALUES 
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: GetBalanceBusinessAccount :one
SELECT balance FROM business_accounts WHERE id = $1 FOR UPDATE;

-- name: UpdateBalanceBusinessAccount :exec
UPDATE business_accounts SET balance = $1, updated_at = $2 WHERE id = $3;