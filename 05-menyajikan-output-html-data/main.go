// Menyajikan output ke browser: HTML lewat html/template, data lewat JSON, dan file statis.
//
// Jalankan dari folder project ini (path templates/ dan public/ relatif terhadap folder
// tempat perintah dijalankan):
//   go run .
//
// Halaman:
//   http://localhost:8080/              beranda
//   http://localhost:8080/produk        daftar produk ({{range}}, {{if}}, fungsi template)
//   http://localhost:8080/produk/1      detail produk ({{with}})
//   http://localhost:8080/escape        contoh escape otomatis sesuai konteks
//   http://localhost:8080/api/produk    data produk dalam format JSON
//   http://localhost:8080/static/style.css  file statis

package main

import (
	"bytes"         // Buffer: tempat render sementara sebelum dikirim
	"encoding/json" // mengubah struct Go menjadi JSON
	"html/template" // template HTML dengan escape otomatis
	"log"
	"net/http"
	"strconv"
	"time"
)

// Produk adalah data yang akan ditampilkan. Field WAJIB diawali huruf besar
// supaya bisa diakses dari template ({{.Name}}) dan dari encoding/json.
// Tag `json:"..."` menentukan nama key saat diubah ke JSON.
type Produk struct {
	ID        int       `json:"id"`
	Name      string    `json:"nama"`
	Price     int       `json:"harga"`
	Stok      int       `json:"stok"`
	Ket       string    `json:"keterangan"`
	CreatedAt time.Time `json:"created_at"`
}

// DataProduk adalah data contoh di memori (belum memakai database)
var DataProduk = []Produk{
	{ID: 1, Name: "Iphone Duo", Price: 39000000, Stok: 5, Ket: "Layar <b>lipat</b> dua", CreatedAt: time.Now().Add(-48 * time.Hour)},
	{ID: 2, Name: "Samsung Fold 8", Price: 30000000, Stok: 0, Ket: "", CreatedAt: time.Now().Add(-24 * time.Hour)},
	{ID: 3, Name: "Kopi Arabika Gayo 250g", Price: 85000, Stok: 40, Ket: "Biji kopi sangrai medium", CreatedAt: time.Now()},
}

// ===================== FUNGSI TEMPLATE =====================
// Template hanya punya fungsi bawaan terbatas (len, printf, index, eq, gt, dll.).
// Format khusus seperti rupiah dibuat sebagai fungsi Go lalu didaftarkan lewat FuncMap.

// rupiah memformat angka jadi "Rp39.000.000"
func rupiah(n int) string {
	s := strconv.Itoa(n) // int -> string, misal "39000000"
	hasil := ""
	for i, c := range s {
		// sisipkan titik tiap 3 digit dari kanan, kecuali setelah tanda minus
		if i > 0 && (len(s)-i)%3 == 0 && s[i-1] != '-' {
			hasil += "."
		}
		hasil += string(c)
	}
	return "Rp" + hasil
}

// add_one dipakai untuk nomor urut tabel (index range dimulai dari 0)
func add_one(n int) int {
	return n + 1
}

// funcs memetakan NAMA di template -> fungsi Go. Di template dipanggil: {{rupiah .Price}}
var funcs = template.FuncMap{"rupiah": rupiah, "add_one": add_one}

// ===================== PARSING TEMPLATE =====================

// parseHalaman menggabungkan layout + potongan bersama + file halaman menjadi satu template.
// Setiap halaman punya template sendiri, karena setiap halaman mendefinisikan blok
// "content" yang berbeda. Kalau semua halaman diparse jadi satu, blok "content" akan
// saling menimpa.
//
// template.Must: kalau parsing gagal (file tidak ada / sintaks salah), program langsung
// panic saat START, bukan saat pengguna membuka halaman. Kesalahan jadi cepat ketahuan.
//
// template.New("layout").Funcs(funcs): fungsi harus didaftarkan SEBELUM ParseFiles,
// karena saat parsing Go memeriksa apakah fungsi yang dipanggil di template ada.
func parseHalaman(file string) *template.Template {
	return template.Must(template.New("layout").Funcs(funcs).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/footer.html",
		"templates/"+file,
	))
}

// Template diparse SEKALI sebagai variabel package-level (saat program menyala),
// bukan di setiap request, supaya cepat.
var tplHome = parseHalaman("home.html")
var tplProduk = parseHalaman("produk/list.html")
var tplProdukDetail = parseHalaman("produk/detail.html")
var tplEscape = parseHalaman("escape.html")

// ===================== DATA UNTUK TEMPLATE =====================
// Data yang dikirim ke template bisa berupa apa saja (struct, map, slice).
// Cara yang dianjurkan: satu struct per halaman, supaya isi halaman jelas.

type halamanDaftar struct {
	Title  string
	Produk []Produk
}

type halamanEscape struct {
	Title    string
	Teks     string        // string biasa -> di-escape otomatis
	Link     string        // nilai untuk atribut href
	HTMLAman template.HTML // template.HTML -> ditampilkan APA ADANYA (tanpa escape)
}

// ===================== HANDLER =====================

// render menjalankan template ke buffer dulu. Kalau terjadi error di tengah eksekusi,
// pengguna tidak menerima halaman setengah jadi, melainkan pesan error 500.
func render(w http.ResponseWriter, tpl *template.Template, data any) {
	var buf bytes.Buffer
	// ExecuteTemplate menjalankan template bernama "layout" (didefinisikan di layout.html),
	// bukan Execute, karena file utama kita berisi {{define "layout"}}.
	if err := tpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render gagal: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w) // kirim hasil render yang sudah lengkap
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// map juga bisa dipakai sebagai data; di template diakses {{.Title}}
	render(w, tplHome, map[string]any{
		"Title":  "Beranda",
		"Jumlah": len(DataProduk),
	})
}

func produkHandler(w http.ResponseWriter, r *http.Request) {
	render(w, tplProduk, halamanDaftar{
		Title:  "Daftar Produk",
		Produk: DataProduk,
	})
}

func produkDetailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}
	// Cari produk dengan id tersebut; pointer nil artinya tidak ketemu
	var ketemu *Produk
	for i := range DataProduk {
		if DataProduk[i].ID == id {
			ketemu = &DataProduk[i]
			break
		}
	}
	// ketemu boleh nil; template memakai {{with}} untuk menangani kasus kosong
	render(w, tplProdukDetail, map[string]any{
		"Title":  "Detail Produk",
		"Produk": ketemu,
	})
}

func escapeHandler(w http.ResponseWriter, r *http.Request) {
	render(w, tplEscape, halamanEscape{
		Title: "Contextual Escaping",
		Teks:  `<script>alert("XSS")</script> & "kutip"`,
		Link:  "javascript:alert(1)", // URL berbahaya, akan diganti #ZgotmplZ
		// template.HTML hanya untuk HTML yang KITA buat sendiri, jangan untuk input user
		HTMLAman: template.HTML("<b>tebal</b> dan <i>miring</i>"),
	})
}

// apiProdukHandler mengirim data sebagai JSON, format yang biasa dipakai aplikasi
// mobile/JavaScript. Tidak ada template; struct langsung di-encode.
func apiProdukHandler(w http.ResponseWriter, r *http.Request) {
	// Content-Type memberi tahu client bahwa body berformat JSON
	w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode menulis JSON langsung ke response
	if err := json.NewEncoder(w).Encode(DataProduk); err != nil {
		log.Printf("encode json: %v", err)
	}
}

// ===================== MAIN =====================

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /produk", produkHandler)
	mux.HandleFunc("GET /produk/{id}", produkDetailHandler)
	mux.HandleFunc("GET /escape", escapeHandler)
	mux.HandleFunc("GET /api/produk", apiProdukHandler)

	// FILE STATIS: CSS, JS, gambar dikirim APA ADANYA, tidak lewat template.
	// http.Dir("public") -> hanya isi folder public yang bisa diakses (jangan taruh file rahasia di sini).
	// http.FileServer  -> handler siap pakai untuk melayani file dari folder.
	// StripPrefix      -> buang "/static/" dari URL sebelum mencari file,
	//                     sehingga /static/style.css dicari sebagai public/style.css.
	// Catatan: tanpa index.html, URL /static/ akan menampilkan daftar isi folder;
	// karena itu disediakan public/index.html kosong.
	fs := http.FileServer(http.Dir("public"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
