// Menerima input dari pengguna lewat URL (query string) dan form HTML.
//
// Jalankan: go run .
//   http://localhost:8080/        -> buku tamu (form POST)
//   http://localhost:8080/cari    -> form pencarian (form GET)
//
// File di project ini:
//   main.go -> daftar route dan menyalakan server
//   cari.go -> input lewat query string (GET): url.Values, konversi tipe dengan strconv
//   tamu.go -> input lewat body form (POST): ParseForm, validasi, escape, Post/Redirect/Get
//
// Untuk mendeteksi data race (dua request menulis data yang sama bersamaan), jalankan:
//   go run -race .

package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Buku tamu: path yang sama, method berbeda
	mux.HandleFunc("GET /{$}", formTamuHandler)    // tampilkan form + daftar tamu
	mux.HandleFunc("POST /{$}", simpanTamuHandler) // terima kiriman form

	// Pencarian: form GET hanya menyusun URL /cari/hasil?q=...&hal=...
	mux.HandleFunc("GET /cari", formCariHandler)
	mux.HandleFunc("GET /cari/hasil", hasilCariHandler)

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
