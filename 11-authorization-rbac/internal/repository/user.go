package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	// Di sini driver di-import BIASA (bukan _) karena kita memakai tipe mysql.MySQLError
	// untuk membaca nomor error dari MySQL
	"github.com/go-sql-driver/mysql"

	"go-produk/internal/model"
)

// UserRepo mengurus tabel users
type UserRepo struct {
	DB *sql.DB
}

// Tambah menyimpan user baru. Yang disimpan adalah HASH password, bukan password asli.
func (r *UserRepo) Tambah(ctx context.Context, nama, email, hash string) error {
	_, err := r.DB.ExecContext(ctx,
		"INSERT INTO users (nama, email, password_hash) VALUES (?, ?, ?)",
		nama, email, hash)

	// Kolom email bersifat UNIQUE: DATABASE yang menjamin tidak ada email dobel.
	// Kalau email sudah ada, MySQL menolak dengan error nomor 1062 (Duplicate entry).
	// errors.As mengecek apakah err bertipe *mysql.MySQLError lalu mengisinya ke me.
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 { // duplicate entry
		return model.ErrEmailTerpakai
	}
	if err != nil {
		return fmt.Errorf("tambah user: %w", err)
	}
	return nil
}

// HashByEmail hanya dipakai saat login: mengambil id dan hash password berdasarkan email.
func (r *UserRepo) HashByEmail(ctx context.Context, email string) (int64, string, error) {
	var id int64
	var hash string
	err := r.DB.QueryRowContext(ctx,
		"SELECT id, password_hash FROM users WHERE email = ?", email,
	).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", model.ErrNotFound
	}
	return id, hash, err
}

// Semua mengambil daftar user untuk halaman admin (tanpa password hash)
func (r *UserRepo) Semua(ctx context.Context) ([]model.User, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT id, nama, email, role FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("daftar user: %w", err)
	}
	defer rows.Close()

	var hasil []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Nama, &u.Email, &u.Role); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		hasil = append(hasil, u)
	}
	return hasil, rows.Err()
}
