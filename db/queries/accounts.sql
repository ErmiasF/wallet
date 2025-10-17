-- name: CreateAccount :one
INSERT INTO accounts (
    user_id, kyc_status, wallet_id, acc_type, status, status_reason
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetAccountByID :one
SELECT * FROM accounts 
WHERE id = $1 AND is_deleted = FALSE;

-- name: GetAccountByWalletID :one
SELECT * FROM accounts 
WHERE wallet_id = $1 AND is_deleted = FALSE;

-- name: GetAccountByUserID :one
SELECT * FROM accounts 
WHERE user_id = $1 AND is_deleted = FALSE;

-- name: ListAccountsByUserID :many
SELECT * FROM accounts 
WHERE user_id = $1 AND is_deleted = FALSE 
ORDER BY created_at DESC;

-- name: ListAccounts :many
SELECT * FROM accounts 
WHERE is_deleted = FALSE 
ORDER BY created_at DESC 
LIMIT $1 OFFSET $2;

-- name: UpdateAccount :one
UPDATE accounts 
SET 
    kyc_status = $2,
    wallet_id = $3,
    acc_type = $4,
    status = $5,
    status_reason = $6,
    updated_at = NOW()
WHERE id = $1 AND is_deleted = FALSE
RETURNING *;

-- name: UpdateAccountStatus :one
UPDATE accounts 
SET status = $2, status_reason = $3, updated_at = NOW()
WHERE id = $1 AND is_deleted = FALSE
RETURNING *;

-- name: SoftDeleteAccount :exec
UPDATE accounts 
SET is_deleted = TRUE, deleted_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: CountAccounts :one
SELECT COUNT(*) FROM accounts WHERE is_deleted = FALSE;








