-- name: CreateAccountNumber :one
INSERT INTO account_numbers (
    id, acc_number, is_primary, is_default, is_active, user_id, 
    currency, acc_type, idempotency_key, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetAccountNumberByID :one
SELECT * FROM account_numbers 
WHERE id = $1 AND is_deleted = FALSE;

-- name: GetAccountNumberByNumber :one
SELECT * FROM account_numbers 
WHERE acc_number = $1 AND is_deleted = FALSE;

-- name: GetAccountNumbersByUserID :many
SELECT * FROM account_numbers 
WHERE user_id = $1 AND is_deleted = FALSE 
ORDER BY is_primary DESC, created_at DESC;

-- name: GetPrimaryAccountNumberByUserID :one
SELECT * FROM account_numbers 
WHERE user_id = $1 AND is_primary = TRUE AND is_deleted = FALSE;

-- name: GetDefaultAccountNumberByUserID :one
SELECT * FROM account_numbers 
WHERE user_id = $1 AND is_default = TRUE AND is_deleted = FALSE;

-- name: ListAccountNumbers :many
SELECT * FROM account_numbers 
WHERE is_deleted = FALSE 
ORDER BY created_at DESC 
LIMIT $1 OFFSET $2;

-- name: UpdateAccountNumber :one
UPDATE account_numbers 
SET 
    acc_number = $2,
    is_primary = $3,
    is_default = $4,
    is_active = $5,
    currency = $6,
    acc_type = $7,
    metadata = $8,
    updated_at = NOW()
WHERE id = $1 AND is_deleted = FALSE
RETURNING *;

-- name: SetPrimaryAccountNumber :exec
UPDATE account_numbers 
SET is_primary = FALSE, updated_at = NOW()
WHERE user_id = $1 AND is_deleted = FALSE;

-- name: SetDefaultAccountNumber :exec
UPDATE account_numbers 
SET is_default = FALSE, updated_at = NOW()
WHERE user_id = $1 AND is_deleted = FALSE;

-- name: SoftDeleteAccountNumber :exec
UPDATE account_numbers 
SET is_deleted = TRUE, deleted_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: CountAccountNumbers :one
SELECT COUNT(*) FROM account_numbers WHERE is_deleted = FALSE;








