-- name: CreateProduct :one
INSERT INTO products (name, description, price, stock_on_hand, image_url,category_id)
VALUES (sqlc.narg('name')::text, 
        sqlc.narg('description')::text, 
        sqlc.narg('price')::numeric, 
        sqlc.narg('stock_on_hand')::int, 
        sqlc.narg('image_url')::text,
        sqlc.narg('category_id')::int)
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
SELECT *
FROM products
WHERE id = $1
  AND is_active;

-- name: DeleteProduct :exec
UPDATE products SET is_active = false
WHERE id = $1;