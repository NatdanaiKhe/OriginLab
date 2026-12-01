-- +goose Up
CREATE TABLE product_categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    active BOOLEAN DEFAULT TRUE,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

ALTER TABLE products ADD COLUMN category_id INTEGER REFERENCES product_categories(id);


-- +goose Down
ALTER TABLE products DROP COLUMN category_id;
DROP TABLE product_categories;
