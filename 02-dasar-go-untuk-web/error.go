package main

import (
	"errors"
	"fmt"
	"os" // untuk mengakses file sistem
)

// Go TIDAK punya try/catch. Error adalah nilai biasa yang dikembalikan oleh fungsi.
// Pola standar:
//   hasil, err := sesuatu()
//   if err != nil {
//       // tangani error, lalu return / pakai nilai cadangan
//   }
//   // pakai hasil
// Kodenya lebih panjang, tapi alur error selalu terlihat jelas dan tidak ada error yang
// "lolos" diam-diam.

// ErrTidakDitemukan adalah error yang dibuat sekali lalu dipakai ulang (sentinel error),
// sehingga pemanggil bisa membandingkan jenis error dengan errors.Is
var ErrTidakDitemukan = errors.New("data tidak ditemukan")

// cariUser mensimulasikan pencarian data
func cariUser(id int) (string, error) {
	data := map[int]string{1: "Budi", 2: "Citra"}
	nama, ada := data[id]
	if !ada {
		// fmt.Errorf membuat error berformat. %w "membungkus" error lain di dalamnya,
		// jadi informasi asli (ErrTidakDitemukan) tetap bisa dicek oleh pemanggil.
		return "", fmt.Errorf("user %d: %w", id, ErrTidakDitemukan)
	}
	return nama, nil
}

func contohError() {
	// Contoh nyata: membaca file yang tidak ada
	data, err := os.ReadFile("config.json")
	if err != nil {
		// Di program sungguhan biasanya log.Fatal (hentikan program) atau return error ke pemanggil
		fmt.Println("Gagal baca file:", err)
	} else {
		fmt.Println(string(data)) // []byte diubah ke string untuk dicetak
	}

	// Error buatan sendiri
	_, err = bagi(1, 0) // fungsi bagi ada di fungsi.go
	fmt.Println("error:", err)

	// Membedakan jenis error dengan errors.Is (tetap bekerja walau error sudah dibungkus %w)
	_, err = cariUser(99)
	if errors.Is(err, ErrTidakDitemukan) {
		fmt.Println("tangani khusus 'tidak ditemukan':", err)
	}

	// Kasus sukses: err bernilai nil
	nama, err := cariUser(1)
	if err == nil {
		fmt.Println("ketemu:", nama)
	}
}
