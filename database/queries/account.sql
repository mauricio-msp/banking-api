-- name: CreateAccount :one
INSERT INTO accounts (category) VALUES ($1) RETURNING id;

-- name: GetAccountByID :one
SELECT 
  a.id,
  a.category,
  COALESCE(pa.age, ba.age) AS age,
  COALESCE(pa.balance, ba.balance) AS balance,
  COALESCE(pa.email, ba.corporate_email) AS email,
  COALESCE(pa.full_name, ba.fantasy_name) AS name,
  COALESCE(pa.phone_number, ba.phone_number) AS phone_number,
  COALESCE(pa.created_at, ba.created_at) AS created_at,
  COALESCE(pa.updated_at, ba.updated_at) AS updated_at
FROM 
  accounts a 
LEFT JOIN 
  personal_accounts pa ON a.category = 'personal' AND a.id = pa.id 
LEFT JOIN 
  business_accounts ba ON a.category = 'business' AND a.id = ba.id
WHERE a.id = $1; 

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = $1;


  