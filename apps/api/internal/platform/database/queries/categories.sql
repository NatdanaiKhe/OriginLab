-- name: CreateCategory :one
INSERT INTO product_categories (name, description)
VALUES (sqlc.narg('name')::text, sqlc.narg('description')::text)
RETURNING id, name, description, created_at, updated_at;

-- name: GetCategory :one
SELECT id, name, description, created_at, updated_at
FROM product_categories
WHERE is_active = TRUE AND id = $1;

-- name: ListCategories :many
SELECT id, name, description, created_at, updated_at
FROM product_categories 
WHERE is_active = TRUE
ORDER BY name ASC
LIMIT $1 OFFSET $2;

-- name: UpdateCategory :execrows
UPDATE product_categories
SET name = sqlc.narg('name')::text, description = sqlc.narg('description')::text, updated_at = NOW()
WHERE id = $1 AND is_active = TRUE;

-- name: DeleteCategory :execrows
UPDATE product_categories
SET is_active = FALSE, updated_at = NOW()
WHERE id = $1 AND is_active = TRUE;