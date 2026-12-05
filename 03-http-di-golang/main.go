// Web server dengan beberapa route memakai package standar net/http.
//
// Jalankan: go run main.go
// Uji lewat browser (hanya bisa GET) atau curl (-i untuk melihat status code + header):
//   curl -i http://localhost:8080/
//   curl -i "http://localhost:8080/halo?nama=Andi"
//   curl -i http://localhost:8080/produk/1        -> 200 OK
//   curl -i http://localhost:8080/produk/99       -> 404 dengan pesan sendiri
//   curl -i -X POST http://localhost:8080/produk  -> 201 Created
//   curl -i -X DELETE http://localhost:8080/produk -> 405 Method Not Allowed (+ header Allow)
//   curl -i http://localhost:8080/ngawur          -> 404 bawaan, karena "/" memakai {$}
//   curl -i http://localhost:8080/files/img/logo.png
//   curl -i http://localhost:8080/redirect        -> 303 See Other ke /about
//
// Di Go, program kita sendiri yang menjadi web server (listen di port, menunggu request,
// mengirim response). Konsekuensinya: setiap ada perubahan kode, server harus di-restart.

package main

import (
	"fmt"      // menulis teks ke response
	"log"      // mencetak log ke terminal (lengkap dengan tanggal & jam)
	"net/http" // server, router (ServeMux), request & response
	"time"     // jam sekarang dan durasi timeout
)

// katalog adalah data contoh (pengganti database) bertipe map: key id, value nama produk
var katalog = map[string]string{
	"1": "Keyboard mekanik",
	"2": "Mouse wireless",
}

// ===================== HANDLER =====================
// Handler = fungsi yang menerima SATU request lalu menulis SATU response.
// Bentuknya selalu sama: dua parameter, tanpa nilai return.
//   w http.ResponseWriter -> tempat menulis jawaban (output)
//   r *http.Request       -> isi permintaan dari client (input)
// Response tidak di-return, melainkan DITULIS ke w.

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Urutan wajib saat menulis response: 1) header  2) status  3) body
	w.Header().Set("Content-Type", "text/html; charset=utf-8") // 1. header: body berupa HTML
	w.WriteHeader(http.StatusOK)                               // 2. status 200 (boleh tidak ditulis, default 200)
	fmt.Fprint(w, "<h1>Halaman Utama</h1>")                    // 3. body
	fmt.Fprint(w, "<ul>")
	fmt.Fprint(w, "<li><a href='/about'>Tentang</a></li>")
	fmt.Fprint(w, "<li><a href='/halo?nama=Andi'>Halo Andi</a></li>")
	fmt.Fprint(w, "<li><a href='/produk'>Semua produk</a></li>")
	fmt.Fprint(w, "<li><a href='/produk/1'>Produk 1</a></li>")
	fmt.Fprint(w, "<li><a href='/waktu'>Jam sekarang</a></li>")
	fmt.Fprint(w, "</ul>")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	// Content-Type tidak diset, Go menebaknya otomatis dari 512 byte pertama body (text/plain)
	fmt.Fprintln(w, "Server latihan Web Programming, dibuat dengan net/http.")
}

// haloHandler membaca QUERY STRING: /halo?nama=Andi
func haloHandler(w http.ResponseWriter, r *http.Request) {
	// r.URL.Query() mem-parse query string; Get mengembalikan "" kalau key tidak ada (tidak error)
	nama := r.URL.Query().Get("nama")
	if nama == "" {
		nama = "Pengunjung" // nilai default bila tidak dikirim
	}
	fmt.Fprintf(w, "Halo, %s!\n", nama) // Fprintf = tulis ke w dengan format (%s diganti nama)
}

// daftarProdukHandler menampilkan seluruh isi katalog (GET /produk)
func daftarProdukHandler(w http.ResponseWriter, r *http.Request) {
	for id, nama := range katalog { // urutan map acak
		fmt.Fprintf(w, "%s: %s\n", id, nama)
	}
}

// detailProdukHandler membaca PATH PARAMETER: /produk/{id}
func detailProdukHandler(w http.ResponseWriter, r *http.Request) {
	// PathValue mengambil nilai wildcard {id} dari pola route; untuk /produk/42 hasilnya "42"
	id := r.PathValue("id")

	nama, ada := katalog[id] // pola value, ok untuk cek keberadaan key
	if !ada {
		// Route-nya cocok tapi datanya tidak ada -> kirim 404 dengan pesan sendiri.
		// http.Error mengisi Content-Type, status code, dan body sekaligus.
		http.Error(w, "produk "+id+" tidak ditemukan", http.StatusNotFound)
		return // WAJIB return; tanpa ini baris di bawah tetap dijalankan
	}
	fmt.Fprintf(w, "Produk %s: %s\n", id, nama)
}

// simpanProdukHandler hanya menerima POST dan membalas 201 Created
func simpanProdukHandler(w http.ResponseWriter, r *http.Request) {
	// 201 Created = resource baru berhasil dibuat (balasan khas untuk POST).
	// Pakai konstanta http.StatusXxx, bukan angka langsung, agar mudah dibaca.
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Produk tersimpan.")
}

// fileHandler memakai wildcard {path...} yang menangkap SISA path (boleh lebih dari satu segmen)
func fileHandler(w http.ResponseWriter, r *http.Request) {
	// Untuk /files/img/logo.png hasilnya "img/logo.png"
	fmt.Fprintf(w, "File yang diminta: %s\n", r.PathValue("path"))
}

// waktuHandler menampilkan jam sekarang
func waktuHandler(w http.ResponseWriter, r *http.Request) {
	// Format waktu Go memakai tanggal acuan: Mon Jan 2 15:04:05 MST 2006
	// "15:04:05" berarti jam:menit:detik format 24 jam
	fmt.Fprintln(w, "Sekarang jam", time.Now().Format("15:04:05"))
}

// redirectHandler mengarahkan browser ke halaman lain
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	// http.Redirect mengirim status 3xx + header Location. Browser lalu membuka URL tersebut.
	// 303 See Other: "silakan buka halaman ini dengan GET"
	http.Redirect(w, r, "/about", http.StatusSeeOther)
}

// infoHandler menunjukkan apa saja yang bisa dibaca dari *http.Request
func infoHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Method     :", r.Method)                   // GET, POST, ...
	fmt.Fprintln(w, "Path       :", r.URL.Path)                 // /info
	fmt.Fprintln(w, "Query urut :", r.URL.Query().Get("urut"))  // dari ?urut=harga
	fmt.Fprintln(w, "Ada urut?  :", r.URL.Query().Has("urut"))  // bedakan "tidak dikirim" vs "kosong"
	fmt.Fprintln(w, "User-Agent :", r.Header.Get("User-Agent")) // dari header request
	// r.Body berisi body request (dipakai pada POST), r.Context() dibatalkan otomatis
	// kalau client memutus koneksi
}

// ===================== MAIN =====================

func main() {
	// ServeMux = router bawaan Go: tabel "pola URL -> handler"
	mux := http.NewServeMux()

	// Pola route (sejak Go 1.22): "[METHOD ][host]/[path]"
	//   "GET /about"        -> hanya method GET ke /about
	//   tanpa method        -> semua method diterima
	//   {nama}              -> wildcard satu segmen
	//   {nama...}           -> sisa path, wajib di akhir pola
	//   {$}                 -> hanya cocok kalau URL berhenti tepat di situ

	// "/{$}" hanya cocok untuk "/" persis. Tanpa {$}, pola "/" menjadi catch-all
	// sehingga /ngawur ikut masuk ke homeHandler.
	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /about", aboutHandler)
	mux.HandleFunc("GET /halo", haloHandler)
	mux.HandleFunc("GET /info", infoHandler)
	mux.HandleFunc("GET /waktu", waktuHandler)
	mux.HandleFunc("GET /redirect", redirectHandler)

	// Path yang sama boleh punya handler berbeda untuk method yang berbeda.
	// Method lain (misal DELETE /produk) otomatis dibalas 405 Method Not Allowed
	// lengkap dengan header "Allow: GET, HEAD, POST".
	mux.HandleFunc("GET /produk", daftarProdukHandler)
	mux.HandleFunc("POST /produk", simpanProdukHandler)

	// Wildcard {id} -> /produk/42 cocok, /produk/42/review tidak (hanya satu segmen)
	mux.HandleFunc("GET /produk/{id}", detailProdukHandler)

	// Prioritas: pola paling SPESIFIK yang menang, urutan pendaftaran tidak berpengaruh.
	// GET /produk/baru masuk ke sini walaupun /produk/{id} juga cocok, karena literal
	// "baru" lebih spesifik daripada wildcard.
	mux.HandleFunc("GET /produk/baru", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Form produk baru")
	})

	// {path...} menangkap sisa path
	mux.HandleFunc("GET /files/{path...}", fileHandler)

	// Catatan: dua pola yang sama-sama cocok untuk suatu path tapi tidak ada yang lebih
	// spesifik akan membuat program PANIC saat start, contohnya:
	//   mux.HandleFunc("/a/{x}", ...)
	//   mux.HandleFunc("/{y}/b", ...)  // "/a/b" cocok untuk keduanya -> konflik

	// http.Server memberi kontrol lebih daripada http.ListenAndServe, terutama TIMEOUT.
	// Tanpa timeout, satu client lambat/nakal bisa membuat koneksi menggantung selamanya.
	srv := &http.Server{
		Addr:         ":8080",           // alamat:port yang didengarkan
		Handler:      mux,               // router yang menerima semua request
		ReadTimeout:  5 * time.Second,   // batas waktu membaca request
		WriteTimeout: 10 * time.Second,  // batas waktu menulis response
		IdleTimeout:  120 * time.Second, // batas koneksi keep-alive menganggur
	}

	log.Println("Server jalan di http://localhost:8080")
	// log.Fatal mencetak error lalu menghentikan program. ListenAndServe hanya kembali
	// kalau terjadi error (misalnya port sudah dipakai program lain).
	log.Fatal(srv.ListenAndServe())
}
