-- Jalankan sekali: mysql -u root -p < db/schema.sql

CREATE DATABASE IF NOT EXISTS go_produk_auth CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE go_produk_auth;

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

-- Tabel pengguna. Password TIDAK disimpan apa adanya, hanya hash bcrypt-nya.
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama          VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE, -- UNIQUE: database menjamin email tidak dobel
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Tabel session: token acak -> user. Browser hanya menyimpan token di cookie.
CREATE TABLE IF NOT EXISTS sessions (
    token      VARCHAR(64) PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    expires_at DATETIME NOT NULL,
    -- ON DELETE CASCADE: kalau user dihapus, semua session miliknya ikut terhapus
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO produk (nama, harga, stok, keterangan) VALUES
    ('Iphone Duo', 39000000, 5, 'Layar lipat dua'),
    ('Kopi Arabika Gayo 250g', 85000, 40, 'Biji kopi sangrai medium dari Aceh');
