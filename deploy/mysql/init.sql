CREATE TABLE IF NOT EXISTS articles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price DECIMAL(12, 2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO articles (name, description, price, stock) VALUES
(
    'Mesa de comedor Helga',
    'Tablero rectangular de roble envejecido, patas de metal negro mate y cantos redondeados. Superficie lisa al tacto; ideal para seis comensales.',
    429.99,
    12
),
(
    'Silla tapizada Lisboa',
    'Respaldo alto con costuras verticales, tapizado en tela gris perla y asiento firme de espuma de alta densidad. Base giratoria cromada silenciosa.',
    189.50,
    30
),
(
    'Lámpara de pie Nordic',
    'Pantalla de lino blanco roto, trípode de madera clara y cable textil reforzado. Luz cálida regulable con pie dimmer.',
    75.00,
    8
);
