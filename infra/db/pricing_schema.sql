CREATE TABLE IF NOT EXISTS product_pricing (
    sku VARCHAR(50) PRIMARY KEY REFERENCES inventory(sku),
    base_cost DECIMAL(10, 2) NOT NULL, -- Lo que nos costó a nosotros
    current_price DECIMAL(10, 2) NOT NULL, -- A cuánto lo vendemos hoy
    min_margin DECIMAL(5, 2) DEFAULT 0.10, -- Margen mínimo (ej: 10%)
    competitor_price DECIMAL(10, 2) -- Último precio visto en la competencia
);

-- Datos de prueba
INSERT INTO product_pricing (sku, base_cost, current_price, competitor_price) VALUES 
('IPHONE-15', 800.00, 1000.00, 950.00),
('PS5-SLIM', 400.00, 500.00, 490.00)
ON CONFLICT (sku) DO NOTHING;