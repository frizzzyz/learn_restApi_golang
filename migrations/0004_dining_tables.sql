-- Meja restoran. Status diubah manual oleh owner/admin lewat API, tidak
-- dihitung otomatis dari transaksi.

CREATE TABLE IF NOT EXISTS dining_tables (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(40) NOT NULL,
    capacity INTEGER NOT NULL DEFAULT 2,
    status VARCHAR(20) NOT NULL DEFAULT 'available',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT dining_tables_capacity_valid CHECK (capacity BETWEEN 1 AND 50),
    CONSTRAINT dining_tables_status_valid CHECK (status IN ('available', 'booked', 'maintenance', 'billed'))
);

CREATE UNIQUE INDEX IF NOT EXISTS dining_tables_name_lower_key ON dining_tables (lower(name));
CREATE INDEX IF NOT EXISTS dining_tables_status_idx ON dining_tables (status);
