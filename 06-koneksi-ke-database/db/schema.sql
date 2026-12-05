-- Struktur tabel dan data awal.
-- Jalankan sekali, misalnya dari terminal:
--   mysql -u root -p < db/schema.sql
-- atau copy-paste ke phpMyAdmin / HeidiSQL / DBeaver.

CREATE DATABASE IF NOT EXISTS toko CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE toko;

CREATE TABLE IF NOT EXISTS produk (
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,           -- id unik, bertambah otomatis
    nama       VARCHAR(100) NOT NULL,                       -- wajib diisi
    harga      BIGINT NOT NULL,                             -- BIGINT -> int64 di Go
    stok       INT NOT NULL DEFAULT 0,                      -- INT -> int di Go
    keterangan TEXT NULL,                                   -- BOLEH NULL (perlu penanganan khusus di Go)
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP -- terisi otomatis saat INSERT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO produk (nama, harga, stok, keterangan) VALUES
    ('Kopi Arabika Gayo 250g', 85000, 40, 'Biji kopi sangrai medium dari Aceh'),
    ('Teh Melati Tubruk', 12500, 120, NULL),
    ('Gula Aren Cair 500ml', 32000, 0, 'Stok habis, restock minggu depan'),
    ('Keripik Tempe Pedas', 15000, 75, NULL),
    ('Madu Hutan Sumbawa', 98000, 18, 'Madu murni, cocok untuk oleh-oleh');
