-- 1. Tabla de Inventario (La fuente de la verdad)
CREATE TABLE IF NOT EXISTS inventory (
    sku VARCHAR(50) PRIMARY KEY,
    quantity INT NOT NULL CHECK (quantity >= 0), -- Evita negativos a nivel DB
    last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    version INT DEFAULT 1 -- Para Optimistic Locking
);

-- 2. Tabla de Reservas (Para cuando alguien está pagando en el checkout)
CREATE TABLE IF NOT EXISTS stock_reservations (
    reservation_id UUID PRIMARY KEY,
    sku VARCHAR(50) NOT NULL REFERENCES inventory(sku),
    quantity INT NOT NULL,
    reserved_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) DEFAULT 'PENDING' -- PENDING, CONFIRMED, EXPIRED
);

-- 3. Outbox Event Table (Para garantizar que no perdemos eventos)
CREATE TABLE IF NOT EXISTS event_outbox (
    id SERIAL PRIMARY KEY,
    event_type VARCHAR(50) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) DEFAULT 'PENDING',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Datos semilla (Seed data) para probar
INSERT INTO inventory (sku, quantity) VALUES 
('IPHONE-15', 10),
('PS5-SLIM', 50)
ON CONFLICT (sku) DO NOTHING;