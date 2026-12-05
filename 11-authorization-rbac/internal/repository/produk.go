// Package repository adalah lapisan yang mengurus DATABASE.
//   - SATU-SATUNYA tempat yang berisi SQL di seluruh aplikasi
//   - mengembalikan struct model, bukan *sql.Rows
//   - menerjemahkan error database (sql.ErrNoRows) menjadi error aplikasi (model.ErrNotFound)
//
// Kalau suatu saat MySQL diganti PostgreSQL, cukup lapisan ini yang diubah.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go-produk/internal/model" // import package di dalam module: <nama module>/<path folder>
)

// ProdukRepo menyimpan *sql.DB sebagai field (DEPENDENCY lewat struct).
// Tidak ada lagi variabel global db atau db yang dioper ke setiap fungsi;
// cukup buat ProdukRepo{DB: db} sekali di main lalu panggil method-nya.
type ProdukRepo struct {
	DB *sql.DB
}

// kolomProduk dipakai oleh dua query (Semua dan CariByID), jadi dijadikan konstanta
// supaya daftar kolom (dan urutannya untuk Scan) cukup ditulis sekali
// user_id ikut diambil karena dibutuhkan untuk mengecek kepemilikan
const kolomProduk = "id, nama, harga, stok, coalesce(keterangan,'') as keterangan, created_at, user_id"

// Semua mengambil seluruh produk yang belum dihapus.
// Nama method dibuat pendek (Semua, CariByID, Tambah, Ubah, Hapus) karena konteksnya
// sudah jelas dari receiver ProdukRepo.
func (r *ProdukRepo) Semua(ctx context.Context) ([]model.Produk, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomProduk+" FROM produk WHERE deleted_at IS NULL ORDER BY id")
	if err != nil {
		// %w membungkus error asli + menambahkan konteks "daftar produk".
		// Log akan berbunyi "daftar produk: <error asli>", memudahkan mencari sumber masalah.
		return nil, fmt.Errorf("daftar produk: %w", err)
	}
	defer rows.Close()

	var hasil []model.Produk
	for rows.Next() {
		var p model.Produk
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &p.Ket, &p.CreatedAt, &p.UserID); err != nil {
			return nil, fmt.Errorf("scan produk: %w", err)
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}

// CariByID mengambil satu produk berdasarkan id
func (r *ProdukRepo) CariByID(ctx context.Context, id int) (model.Produk, error) {
	var p model.Produk
	err := r.DB.QueryRowContext(ctx,
		"SELECT "+kolomProduk+" FROM produk WHERE id = ? AND deleted_at IS NULL", id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &p.Ket, &p.CreatedAt, &p.UserID)
	// Terjemahkan error database menjadi error aplikasi
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	if err != nil {
		return p, fmt.Errorf("cari produk %d: %w", id, err)
	}
	return p, nil
}

// Tambah menyimpan produk baru dan mengembalikan id-nya
func (r *ProdukRepo) Tambah(ctx context.Context, p model.Produk) (int64, error) {
	res, err := r.DB.ExecContext(ctx,
		"INSERT INTO produk (nama, harga, stok, keterangan, created_at, user_id) VALUES (?, ?, ?, ?, ?, ?)",
		p.Name, p.Price, p.Stok, p.Ket, p.CreatedAt, p.UserID,
	)
	if err != nil {
		return 0, fmt.Errorf("tambah produk: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui produk berdasarkan p.ID
func (r *ProdukRepo) Ubah(ctx context.Context, p model.Produk) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE produk SET nama=?, harga=?, stok=?, keterangan=?, updated_at=NOW() WHERE id=? AND deleted_at IS NULL",
		p.Name, p.Price, p.Stok, p.Ket, p.ID,
	)
	if err != nil {
		return fmt.Errorf("ubah produk %d: %w", p.ID, err)
	}
	return pastikanAdaBaris(res)
}

// Hapus melakukan soft delete (mengisi deleted_at)
func (r *ProdukRepo) Hapus(ctx context.Context, id int) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE produk SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id,
	)
	if err != nil {
		return fmt.Errorf("hapus produk %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}

// pastikanAdaBaris: pengecekan RowsAffected yang sama di Ubah dan Hapus dijadikan satu helper.
// Huruf kecil di depan -> hanya bisa dipakai di dalam package repository.
func pastikanAdaBaris(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
