-- name: GetUserByID
SELECT id, email, password, status, registration_data
FROM users
WHERE id=$1