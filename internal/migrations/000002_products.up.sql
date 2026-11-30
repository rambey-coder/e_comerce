

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name VARCHAR NOT NULL,
    sku VARCHAR UNIQUE NOT NULL,
    price_kobo BIGINT NOT NULL,       
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- fast retrieval of the product name 
CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);
-- fast retrieval of the active products
CREATE INDEX IF NOT EXISTS idx_active_products ON products(id) WHERE deleted_at IS NULL;