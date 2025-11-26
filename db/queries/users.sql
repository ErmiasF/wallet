-- name: CreateUser :one
INSERT INTO users (
    first_name, middle_name, last_name, birth_date, username, email, 
    phone_number, address, city, state, zip, country, profile_picture, 
    language_preference, kyc_status, level, type
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users 
WHERE id = $1 AND is_deleted = FALSE;

-- name: GetUserByEmail :one
SELECT * FROM users 
WHERE email = $1 AND is_deleted = FALSE;

-- name: GetUserByPhoneNumber :one
SELECT * FROM users 
WHERE phone_number = $1 AND is_deleted = FALSE;

-- name: GetUserByUsername :one
SELECT * FROM users 
WHERE username = $1 AND is_deleted = FALSE;

-- name: ListUsers :many
SELECT * FROM users 
WHERE is_deleted = FALSE 
ORDER BY created_at DESC 
LIMIT $1 OFFSET $2;

-- name: ListUsersWithFilters :many
SELECT * FROM users 
WHERE is_deleted = FALSE 
  AND ($1::text = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%' OR username ILIKE '%' || $1 || '%')
  AND ($2::text = '' OR kyc_status = $2)
  AND ($3::text = '' OR type = $3)
  AND ($4::text = '' OR level = $4)
  AND ($5::text = '' OR country = $5)
ORDER BY 
  CASE WHEN $6::text = 'first_name' AND $7::text = 'asc' THEN first_name END ASC,
  CASE WHEN $6::text = 'first_name' AND $7::text = 'desc' THEN first_name END DESC,
  CASE WHEN $6::text = 'last_name' AND $7::text = 'asc' THEN last_name END ASC,
  CASE WHEN $6::text = 'last_name' AND $7::text = 'desc' THEN last_name END DESC,
  CASE WHEN $6::text = 'email' AND $7::text = 'asc' THEN email END ASC,
  CASE WHEN $6::text = 'email' AND $7::text = 'desc' THEN email END DESC,
  CASE WHEN $6::text = 'username' AND $7::text = 'asc' THEN username END ASC,
  CASE WHEN $6::text = 'username' AND $7::text = 'desc' THEN username END DESC,
  CASE WHEN $6::text = 'kyc_status' AND $7::text = 'asc' THEN kyc_status END ASC,
  CASE WHEN $6::text = 'kyc_status' AND $7::text = 'desc' THEN kyc_status END DESC,
  CASE WHEN $6::text = 'created_at' AND $7::text = 'asc' THEN created_at END ASC,
  CASE WHEN $6::text = 'created_at' AND $7::text = 'desc' THEN created_at END DESC,
  CASE WHEN $6::text = '' OR $6::text IS NULL THEN created_at END DESC
LIMIT $8 OFFSET $9;

-- name: CountUsersWithFilters :one
SELECT COUNT(*) FROM users 
WHERE is_deleted = FALSE 
  AND ($1::text = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%' OR username ILIKE '%' || $1 || '%')
  AND ($2::text = '' OR kyc_status = $2)
  AND ($3::text = '' OR type = $3)
  AND ($4::text = '' OR level = $4)
  AND ($5::text = '' OR country = $5);

-- name: UpdateUser :one
UPDATE users 
SET 
    first_name = $2,
    middle_name = $3,
    last_name = $4,
    birth_date = $5,
    username = $6,
    email = $7,
    phone_number = $8,
    address = $9,
    city = $10,
    state = $11,
    zip = $12,
    country = $13,
    profile_picture = $14,
    language_preference = $15,
    kyc_status = $16,
    level = $17,
    type = $18,
    updated_at = NOW()
WHERE id = $1 AND is_deleted = FALSE
RETURNING *;

-- name: UpdateUserKYCStatus :one
UPDATE users 
SET kyc_status = $2, updated_at = NOW()
WHERE id = $1 AND is_deleted = FALSE
RETURNING *;

-- name: SoftDeleteUser :exec
UPDATE users 
SET is_deleted = TRUE, deleted_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE is_deleted = FALSE;


