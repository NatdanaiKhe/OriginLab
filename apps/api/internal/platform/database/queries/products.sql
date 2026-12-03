-- name: CreateProduct :one
INSERT INTO products (name, description, price, stock_on_hand, image_url, category_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, name, description, price, stock_on_hand, image_url, category_id, created_at, updated_at;

-- name: CountProducts :one
SELECT COUNT(*)::bigint
FROM products
WHERE is_active
  AND (sqlc.narg('category_id')::int IS NULL OR category_id = sqlc.narg('category_id'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR name ILIKE '%' || sqlc.narg('search') || '%'
    OR description ILIKE '%' || sqlc.narg('search') || '%'
  );

-- name: ListProducts :many
SELECT
  p.id,
  p.name,
  p.description,
  p.price,
  p.category_id,
  p.stock_on_hand,
  p.image_url,
  pc.name AS category_name,
  p.created_at,
  p.updated_at
FROM products p
LEFT JOIN product_categories pc ON pc.id = p.category_id
WHERE p.is_active
  AND (sqlc.narg('category_id')::int IS NULL OR p.category_id = sqlc.narg('category_id')::int)
  AND (
    sqlc.narg('search')::text IS NULL
    OR p.name ILIKE '%' || sqlc.narg('search') || '%'
    OR p.description ILIKE '%' || sqlc.narg('search') || '%'
  )
ORDER BY p.created_at DESC, p.id DESC
LIMIT $1 OFFSET $2;

-- name: GetProduct :one
SELECT
  p.id,
  p.name,
  p.description,
  p.price,
  p.stock_on_hand,
  p.image_url,
  p.category_id,
  pc.name AS category_name,
  p.is_active,
  p.created_at,
  p.updated_at
FROM products p
LEFT JOIN product_categories pc ON pc.id = p.category_id
WHERE p.id = $1
  AND p.is_active;

-- name: UpdateProduct :one
UPDATE products
SET name = $2,
    description = $3,
    price = $4,
    stock_on_hand = $5,
    image_url = $6,
    category_id = $7,
    updated_at = now()
WHERE id = $1
  AND is_active
RETURNING id, name, description, price, stock_on_hand, image_url, category_id, created_at, updated_at;


-- name: DeleteProduct :execrows
UPDATE products
SET is_active = false, updated_at = now()
WHERE id = $1
  AND is_active;
