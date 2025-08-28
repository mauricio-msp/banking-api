-- name: CreatePersonalAccount :one
INSERT INTO 
  personal_accounts (id, full_name, email, phone_number, category, age, monthly_income)
VALUES 
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: GetBalancePersonalAccount :one
SELECT balance FROM personal_accounts WHERE id = $1 FOR UPDATE;

-- name: UpdateBalancePersonalAccount :exec
UPDATE personal_accounts SET balance = $1, updated_at = $2 WHERE id = $3;