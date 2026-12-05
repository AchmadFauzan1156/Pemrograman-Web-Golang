// Package service berisi ATURAN BISNIS (business logic): validasi dan keputusan
// "boleh atau tidak".
//   - TIDAK tahu http.Request (bukan urusan HTTP)
//   - TIDAK tahu SQL (bukan urusan database)
//
// Keuntungannya: halaman HTML dan REST API (kalau ada) bisa memakai service yang sama,
// dan aturan bisnis bisa diuji (unit test) tanpa server maupun database.
package service

import (
	"context"
	"strings"
	"time"

	"go-produk/internal/model"
	"go-produk/internal/repository"
)

// ValidasiError adalah tipe error KHUSUS untuk kesalahan input pengguna.
// Dengan tipe tersendiri, handler bisa membedakan:
//
//	salah input (400 Bad Request) vs. kesalahan server (500 Internal Server Error)
type ValidasiError struct {
	Pesan string
}

// Error membuat *ValidasiError memenuhi interface bawaan "error".
// Interface error hanya mensyaratkan satu method: Error() string.
func (e *ValidasiError) Error() string { return e.Pesan }

// ProdukService bergantung pada repository (dependency lewat field struct)
type ProdukService struct {
	Repo *repository.ProdukRepo
}

// Daftar dan Detail tidak punya aturan khusus, jadi langsung diteruskan ke repository
func (s *ProdukService) Daftar(ctx context.Context) ([]model.Produk, error) {
	return s.Repo.Semua(ctx)
}

func (s *ProdukService) Detail(ctx context.Context, id int) (model.Produk, error) {
	return s.Repo.CariByID(ctx, id)
}

// Buat memvalidasi lalu menyimpan produk baru
func (s *ProdukService) Buat(ctx context.Context, p model.Produk) (int64, error) {
	if err := validasi(p); err != nil {
		return 0, err
	}
	// CreatedAt diisi oleh service (aturan aplikasi), bukan oleh handler maupun pengguna
	p.CreatedAt = time.Now()
	return s.Repo.Tambah(ctx, p)
}

// Ubah memvalidasi lalu memperbarui produk
func (s *ProdukService) Ubah(ctx context.Context, p model.Produk) error {
	if err := validasi(p); err != nil {
		return err
	}
	return s.Repo.Ubah(ctx, p)
}

func (s *ProdukService) Hapus(ctx context.Context, id int) error {
	return s.Repo.Hapus(ctx, id)
}

// validasi dikumpulkan di SATU tempat untuk Buat dan Ubah.
// Kalau ada aturan baru, cukup ditambahkan di sini.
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
