// Package model berisi struct data yang dipakai BERSAMA oleh semua lapisan
// (repository, service, handler).
//
// Alur request pada arsitektur berlapis:
//
//	request -> Handler -> Service -> Repository -> MySQL
//	              \          |          /
//	               model.Produk (dipakai di semua lapisan)
//
// Model TIDAK berisi logika bisnis dan TIDAK meng-import package lain dari aplikasi ini,
// supaya bisa dipakai siapa saja tanpa membuat import melingkar (import cycle).
package model

import (
	"errors"
	"time"
)

// ErrNotFound adalah error milik APLIKASI (bukan milik database/sql).
// Repository mengubah sql.ErrNoRows menjadi ErrNotFound, sehingga lapisan di atasnya
// (service & handler) tidak perlu tahu apa pun tentang database/sql.
// Nama diawali huruf besar agar bisa dipakai package lain.
var ErrNotFound = errors.New("data tidak ditemukan")

// Produk mewakili satu baris tabel produk
type Produk struct {
	ID        int
	Name      string
	Price     int
	Stok      int
	Ket       string
	CreatedAt time.Time
}
