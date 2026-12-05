// Package belanja berada di folder belanja/, karena aturan Go: satu folder = satu package.
// Semua file .go di folder ini wajib menulis "package belanja".
// Dari package lain, package ini di-import dengan path: <nama module>/belanja -> "dasar-go/belanja".
package belanja

import (
	"errors"
	"fmt"
)

// Item diawali huruf besar sehingga bisa dipakai dari package main (exported).
type Item struct {
	Nama   string
	Harga  int
	Jumlah int
}

// Subtotal adalah METHOD milik Item: fungsi yang "menempel" pada sebuah tipe.
// (i Item) disebut receiver; di dalam method, i berisi item yang sedang dipanggil.
func (i Item) Subtotal() int {
	return i.Harga * i.Jumlah
}

// Daftar menyimpan slice Item. Field items berhuruf kecil, jadi tidak bisa diakses
// langsung dari luar package; pemakai wajib lewat method Tambah (data tetap tervalidasi).
type Daftar struct {
	items []Item
}

// Tambah memakai receiver pointer (*Daftar) karena method ini MENGUBAH isi daftar.
// Kalau receiver bukan pointer, yang diubah hanya salinan dan hasilnya hilang.
func (d *Daftar) Tambah(nama string, harga, jumlah int) error {
	// Validasi: harga dan jumlah harus lebih dari 0
	if harga <= 0 {
		return errors.New("harga " + nama + " harus lebih dari 0")
	}
	if jumlah <= 0 {
		return errors.New("jumlah " + nama + " harus lebih dari 0")
	}
	// Lolos validasi, tambahkan ke slice
	d.items = append(d.items, Item{Nama: nama, Harga: harga, Jumlah: jumlah})
	return nil
}

// Total menjumlahkan subtotal semua item. Receiver bukan pointer cukup karena hanya membaca.
func (d Daftar) Total() int {
	total := 0
	for _, it := range d.items {
		total += it.Subtotal() // += artinya total = total + ...
	}
	return total
}

// Tampilkan mencetak isi daftar dalam bentuk tabel sederhana
func (d Daftar) Tampilkan() {
	for i, it := range d.items {
		// %-12s = string rata kiri lebar 12, %8d = angka rata kanan lebar 8
		fmt.Printf("%d. %-12s %8d x %2d = %8d\n", i+1, it.Nama, it.Harga, it.Jumlah, it.Subtotal())
	}
}
