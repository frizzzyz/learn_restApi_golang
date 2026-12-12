-- Fase 5: stok produk dihapus, penjualan disimpan permanen, dan setiap
-- pembuatan transaksi dicatat di audit_logs.
--
-- Riwayat penjualan tidak boleh dihapus fisik. Tidak ada endpoint DELETE
-- untuk sales; koreksi status memakai kolom status.

ALTER TABLE products DROP COLUMN IF EXISTS stock;

-- Nomor invoice memakai sequence global. Tanggal tetap ikut tanggal transaksi,
-- jadi nomor tidak pernah bentrok walau beberapa kasir checkout bersamaan.
CREATE SEQUENCE IF NOT EXISTS sales_invoice_seq START 1;

CREATE TABLE IF NOT EXISTS sales (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    invoice_number VARCHAR(40) NOT NULL,
    table_label VARCHAR(40),
    total NUMERIC(12, 2) NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'paid',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sales_total_not_negative CHECK (total >= 0),
    CONSTRAINT sales_status_valid CHECK (status IN ('paid', 'void'))
);

CREATE UNIQUE INDEX IF NOT EXISTS sales_invoice_number_key ON sales (invoice_number);
CREATE INDEX IF NOT EXISTS sales_created_at_idx ON sales (created_at);
CREATE INDEX IF NOT EXISTS sales_user_id_idx ON sales (user_id);

CREATE TABLE IF NOT EXISTS sale_items (
    id BIGSERIAL PRIMARY KEY,
    sale_id BIGINT NOT NULL REFERENCES sales (id) ON DELETE RESTRICT,
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE RESTRICT,
    product_name VARCHAR(120) NOT NULL,
    product_sku VARCHAR(40) NOT NULL,
    quantity INTEGER NOT NULL,
    unit_price NUMERIC(12, 2) NOT NULL,
    subtotal NUMERIC(12, 2) NOT NULL,
    note VARCHAR(200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT sale_items_quantity_positive CHECK (quantity > 0),
    CONSTRAINT sale_items_price_not_negative CHECK (unit_price >= 0),
    CONSTRAINT sale_items_subtotal_not_negative CHECK (subtotal >= 0)
);

CREATE INDEX IF NOT EXISTS sale_items_sale_id_idx ON sale_items (sale_id);
CREATE INDEX IF NOT EXISTS sale_items_product_id_idx ON sale_items (product_id);

CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    sale_id BIGINT NOT NULL REFERENCES sales (id) ON DELETE RESTRICT,
    payment_method VARCHAR(20) NOT NULL DEFAULT 'cash',
    amount_paid NUMERIC(12, 2) NOT NULL,
    change_amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    paid_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT payments_amount_paid_not_negative CHECK (amount_paid >= 0),
    CONSTRAINT payments_change_not_negative CHECK (change_amount >= 0),
    CONSTRAINT payments_method_valid CHECK (payment_method IN ('cash'))
);

CREATE UNIQUE INDEX IF NOT EXISTS payments_sale_id_key ON payments (sale_id);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users (id) ON DELETE RESTRICT,
    action VARCHAR(60) NOT NULL,
    entity VARCHAR(40) NOT NULL,
    entity_id BIGINT,
    detail TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON audit_logs (entity, entity_id);
CREATE INDEX IF NOT EXISTS audit_logs_created_at_idx ON audit_logs (created_at);
