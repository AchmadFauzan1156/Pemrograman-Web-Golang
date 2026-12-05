// Package service berisi aturan bisnis, termasuk aturan HAK AKSES yang butuh data
// (misalnya "produk INI milik user INI?").
//
// Di mana authorization dicek?
//
//	Request -> CSRF -> RequireLogin -> RequireRole -> Handler -> Service -> Repository
//	           asal?   siapa?          role cocok?               boleh ubah data INI?
//
//	Middleware -> sudah login? role cocok? (per route, contoh: /admin/* hanya admin)
//	Service    -> aturan yang butuh data (ownership)
//	Template   -> HANYA tampilan (menyembunyikan tombol), BUKAN pengamanan
//
// Aturan ditaruh di service, bukan di handler, supaya semua "pintu masuk" (halaman web,
// REST API, aplikasi mobile) memakai aturan yang sama.
package service

import (
	"context"
	"log"
	"strings"
	"time"

	"go-produk/internal/model"
	"go-produk/internal/repository"
)

// ValidasiError: error khusus untuk kesalahan input pengguna (400)
type ValidasiError struct {
	Pesan string
}

func (e *ValidasiError) Error() string { return e.Pesan }

type ProdukService struct {
	Repo *repository.ProdukRepo
}

// Daftar & Detail: semua user yang sudah login boleh melihat
func (s *ProdukService) Daftar(ctx context.Context) ([]model.Produk, error) {
	return s.Repo.Semua(ctx)
}

func (s *ProdukService) Detail(ctx context.Context, id int) (model.Produk, error) {
	return s.Repo.CariByID(ctx, id)
}

// Buat menerima u (user yang login) dari handler
func (s *ProdukService) Buat(ctx context.Context, u model.User, p model.Produk) (int64, error) {
	if err := validasi(p); err != nil {
		return 0, err
	}
	p.CreatedAt = time.Now()
	// Pemilik diambil dari SESSION (u), BUKAN dari form.
	// Kalau diambil dari <input type="hidden" name="user_id">, pengguna bisa mengubah
	// nilainya lewat DevTools dan membuat produk atas nama orang lain.
	p.UserID = u.ID
	return s.Repo.Tambah(ctx, p)
}

// UntukDiubah mengambil produk sekaligus memastikan u boleh mengubahnya.
// Dipakai oleh form edit (GET), simpan edit (POST), dan hapus (POST).
//
// Tanpa pengecekan ini terjadi IDOR (Insecure Direct Object Reference):
// user cukup mengganti angka di URL /produk/12/edit menjadi /produk/13/edit untuk
// mengedit data orang lain. Ini termasuk Broken Access Control, celah nomor 1 OWASP Top 10.
func (s *ProdukService) UntukDiubah(ctx context.Context, u model.User, id int) (model.Produk, error) {
	p, err := s.Repo.CariByID(ctx, id)
	if err != nil {
		return p, err
	}
	if !u.BolehUbah(p) { // aturan tunggal dari model
		return p, model.ErrForbidden
	}
	return p, nil
}

// Ubah: validasi input, cek hak akses, baru simpan.
// Pengecekan WAJIB ada di POST juga, bukan hanya di form GET; request POST bisa dikirim
// langsung (curl/Postman) tanpa pernah membuka form.
func (s *ProdukService) Ubah(ctx context.Context, u model.User, p model.Produk) error {
	if err := validasi(p); err != nil {
		return err
	}
	if _, err := s.UntukDiubah(ctx, u, p.ID); err != nil {
		return err
	}
	return s.Repo.Ubah(ctx, p)
}

func (s *ProdukService) Hapus(ctx context.Context, u model.User, id int) error {
	if _, err := s.UntukDiubah(ctx, u, id); err != nil {
		return err
	}
	if err := s.Repo.Hapus(ctx, id); err != nil {
		return err
	}
	// Catat aksi penting ke log: SIAPA melakukan APA (waktu otomatis dicatat package log)
	log.Printf("audit: user %d (%s) menghapus produk %d", u.ID, u.Role, id)
	return nil
}

func validasi(p model.Produk) error {
	if strings.TrimSpace(p.Name) == "" {
		return &ValidasiError{"Nama wajib diisi"}
	}
	if p.Price < 0 {
		return &ValidasiError{"Harga tidak boleh negatif"}
	}
	if p.Stok < 0 {
		return &ValidasiError{"Stok tidak boleh negatif"}
	}
	return nil
}
