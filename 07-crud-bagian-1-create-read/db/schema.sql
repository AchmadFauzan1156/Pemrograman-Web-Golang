-- Jalankan sekali: mysql -u root -p < db/schema.sql

CREATE DATABASE IF NOT EXISTS toko_crud1 CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE toko_crud1;

CREATE TABLE IF NOT EXISTS produk (
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama       VARCHAR(100) NOT NULL,
    harga      BIGINT NOT NULL,
    stok       INT NOT NULL DEFAULT 0,
    keterangan TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO produk (nama, harga, stok, keterangan) VALUES
    ('Kopi Arabika Gayo 250g', 85000, 40, 'Biji kopi sangrai medium dari Aceh'),
    ('Teh Melati Tubruk', 12500, 120, NULL),
    ('Madu Hutan Sumbawa', 98000, 18, 'Madu murni, cocok untuk oleh-oleh');
