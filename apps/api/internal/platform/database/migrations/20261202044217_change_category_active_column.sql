-- +goose Up
UPDATE product_categories SET active = TRUE WHERE active IS NULL;
ALTER TABLE product_categories
  ALTER COLUMN active SET NOT NULL,
  ALTER COLUMN active SET DEFAULT TRUE;
ALTER TABLE product_categories RENAME COLUMN active TO is_active;

-- +goose Down
ALTER TABLE product_categories RENAME COLUMN is_active TO active;
ALTER TABLE product_categories
  ALTER COLUMN active DROP NOT NULL;
