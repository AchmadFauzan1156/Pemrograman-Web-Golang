// Kumpulan contoh sintaks dasar Go yang paling sering dipakai saat membuat aplikasi web.
//
// Cara menjalankan (perhatikan titiknya):
//   go run .
// "go run ." menjalankan SEMUA file .go di folder ini sekaligus, karena semuanya satu package.
// Kalau memakai "go run main.go" saja, fungsi di file lain (variabel.go, dst.) tidak ikut terbaca.
//
// Aturan penulisan Go:
//   - tidak ada titik koma (;) di akhir baris
//   - kurung kurawal buka { harus di baris yang sama dengan func/if/for
//   - satu folder = satu package; semua file di folder ini wajib "package main"

package main

import (
	"fmt" // untuk mencetak ke terminal

	"dasar-go/belanja" // package buatan sendiri: nama module (dari go.mod) + nama folder
)

// main adalah entry point. Syarat program Go bisa dijalankan: ada package main dan func main.
// func main tidak punya parameter dan tidak mengembalikan nilai.
func main() {
	judul("1. Variabel & Tipe Data")
	contohVariabel() // didefinisikan di variabel.go

	judul("2. Fungsi")
	contohFungsi() // didefinisikan di fungsi.go

	judul("3. Percabangan & Perulangan")
	contohPercabangan() // didefinisikan di kontrol.go
	contohPerulangan()

	judul("4. Struct, Slice, Map")
	contohStruct() // didefinisikan di koleksi.go
	contohSlice()
	contohMap()

	judul("5. Pointer")
	contohPointer() // didefinisikan di pointer.go

	judul("6. Error Handling")
	contohError() // didefinisikan di error.go

	judul("7. Package Sendiri: Daftar Belanja")
	contohBelanja()
}

// contohBelanja memakai package "belanja" yang ada di subfolder belanja/.
// Hanya nama yang diawali huruf BESAR (exported) yang bisa dipakai dari package lain,
// misalnya belanja.Daftar dan belanja.Item. Nama berhuruf kecil bersifat privat.
func contohBelanja() {
	// &belanja.Daftar{} membuat struct Daftar lalu mengambil pointer-nya,
	// supaya method Tambah bisa mengubah isi daftar yang sama.
	d := &belanja.Daftar{}

	// Tambah mengembalikan error kalau data tidak valid; error wajib dicek
	if err := d.Tambah("Beras 5kg", 75000, 1); err != nil {
		fmt.Println("gagal:", err)
	}
	if err := d.Tambah("Telur", 2500, 10); err != nil {
		fmt.Println("gagal:", err)
	}
	// Contoh input yang salah: harga 0 akan ditolak oleh validasi
	if err := d.Tambah("Gula", 0, 2); err != nil {
		fmt.Println("gagal:", err)
	}

	// Tampilkan isi daftar dan totalnya
	d.Tampilkan()
	fmt.Println("Total belanja:", d.Total())
}

// judul hanya membantu mencetak pemisah antar bagian supaya output mudah dibaca
func judul(teks string) {
	fmt.Println() // baris kosong
	fmt.Println("==========", teks, "==========")
}
