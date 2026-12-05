-- Jalankan sekali: mysql -u root -p < db/schema.sql

CREATE DATABASE IF NOT EXISTS go_produk_rbac CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE go_produk_rbac;

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama          VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    -- DEFAULT 'user': akun baru otomatis mendapat role TERENDAH (least privilege),
    -- sehingga kode register tidak perlu diubah dan tidak ada yang bisa daftar sebagai admin
    role          VARCHAR(20) NOT NULL DEFAULT 'user',
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS sessions (
    token      VARCHAR(64) PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    expires_at DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS produk (
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama       VARCHAR(100) NOT NULL,
    harga      INT NOT NULL DEFAULT 0,
    stok       INT NOT NULL DEFAULT 0,
    keterangan TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL,
    deleted_at TIMESTAMP NULL,
    user_id    BIGINT NOT NULL, -- pemilik produk (dasar aturan ownership)
    FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =====================================================================
-- ADMIN PERTAMA dibuat MANUAL lewat database (bukan lewat form), supaya
-- tidak ada jalan bagi pengguna biasa untuk menjadikan dirinya admin.
-- Langkah:
--   1. Jalankan aplikasi, daftar akun lewat /register
--   2. Jalankan perintah di bawah (ganti email dengan email akun tersebut)
--   3. Logout lalu login lagi (atau cukup refresh: role dibaca ulang tiap request)
--
-- UPDATE users SET role = 'admin' WHERE email = 'admin@contoh.com';
-- =====================================================================

-- ---------------------------------------------------------------------
-- Jika melanjutkan database dari versi sebelumnya (tabel users & produk sudah ada
-- TANPA kolom role/user_id), pakai migrasi ini sebagai pengganti CREATE di atas:
--
-- ALTER TABLE users ADD role VARCHAR(20) NOT NULL DEFAULT 'user';
-- UPDATE users SET role = 'admin' WHERE email = 'admin@contoh.com';
-- -- user_id dibuat NULL dulu, diisi, baru dijadikan NOT NULL agar produk lama tidak error
-- ALTER TABLE produk ADD user_id BIGINT NULL;
-- UPDATE produk SET user_id = (SELECT id FROM users WHERE role = 'admin' LIMIT 1);
-- ALTER TABLE produk MODIFY user_id BIGINT NOT NULL,
--     ADD FOREIGN KEY (user_id) REFERENCES users(id);
-- ---------------------------------------------------------------------
