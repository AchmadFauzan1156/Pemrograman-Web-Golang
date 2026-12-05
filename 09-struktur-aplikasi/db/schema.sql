-- Jalankan sekali: mysql -u root -p < db/schema.sql

CREATE DATABASE IF NOT EXISTS go_produk_struktur CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE go_produk_struktur;

CREATE TABLE IF NOT EXISTS produk (
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama       VARCHAR(100) NOT NULL,
    harga      INT NOT NULL DEFAULT 0,
    stok       INT NOT NULL DEFAULT 0,
    keterangan TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL,
    deleted_at TIMESTAMP NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO produk (nama, harga, stok, keterangan) VALUES
    ('Iphone Duo', 39000000, 5, 'Layar lipat dua'),
    ('Samsung Fold 8', 30000000, 3, ''),
    ('Kopi Arabika Gayo 250g', 85000, 40, 'Biji kopi sangrai medium dari Aceh');
