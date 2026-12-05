// Package model berisi struct data yang dipakai bersama oleh semua lapisan.
package model

import (
	"errors"
	"time"
)

// ErrNotFound: error milik aplikasi, pengganti sql.ErrNoRows di lapisan atas
var ErrNotFound = errors.New("data tidak ditemukan")

type Produk struct {
	ID        int
	Name      string
	Price     int
	Stok      int
	Ket       string
	CreatedAt time.Time
	UserID    int64 // pemilik (pembuat) produk, dasar aturan OWNERSHIP
}
