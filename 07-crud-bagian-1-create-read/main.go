// CRUD bagian Create & Read: menyimpan data baru ke MySQL dan membacanya kembali.
//
// Persiapan:
//   1. Jalankan db/schema.sql di MySQL
//   2. Salin .env.example menjadi .env, sesuaikan user/password
//   3. go mod tidy
//   4. go run .   lalu buka http://localhost:8080/produk
//
// Route:
//   GET  /produk        daftar produk (+ pencarian ?q=)
//   GET  /produk/form   form tambah produk
//   POST /produk        simpan produk baru
//   GET  /produk/{id}   detail satu produk

package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors" // errors.Is untuk membedakan jenis error
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Produk struct {
	ID        int64
	Name      string
	Price     int64
	Stok      int
	Ket       string
	CreatedAt time.Time
}

// ProdukForm adalah data untuk halaman form: isian sebelumnya + pesan error per field
type ProdukForm struct {
	Judul  string
	Action string
	Produk Produk
	Errors map[string]string
}

// ProdukList adalah data untuk halaman daftar
type ProdukList struct {
	Q      string // kata kunci pencarian (ditampilkan lagi di kotak cari)
	Produk []Produk
}

// rupiah memformat angka jadi "Rp39.000.000"
func rupiah(n int64) string {
	s := strconv.FormatInt(n, 10)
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

var funcs = template.FuncMap{"rupiah": rupiah}

func parseHalaman(file string) *template.Template {
	return template.Must(template.New("layout").Funcs(funcs).ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/sidebar.html",
		"templates/footer.html",
		"templates/"+file,
	))
}

var tplProduk = parseHalaman("produk/list.html")
var tplProdukForm = parseHalaman("produk/form.html")
var tplProdukDetail = parseHalaman("produk/detail.html")

func main() {
	_ = godotenv.Load() // baca .env jika ada

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN belum di-set (cek file .env)")
	}

	db, err := sql.Open("mysql", dsn) // db bertipe *sql.DB (pool koneksi)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("database tidak bisa dihubungi: %v", err)
	}
	log.Println("database terhubung")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/produk", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /produk", produkHandler(db))
	mux.HandleFunc("GET /produk/form", produkFormHandler)
	mux.HandleFunc("POST /produk", produkSimpanHandler(db))
	// /produk/form tidak bentrok dengan /produk/{id}: literal "form" lebih spesifik
	mux.HandleFunc("GET /produk/{id}", produkByIdHandler(db))

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// ===================== HELPER ERROR =====================
// Error dari MySQL bisa berisi nama tabel, kolom, bahkan potongan query, contoh:
//   Error 1054 (42S22): Unknown column 'judl' in 'field list'
// Informasi ini berguna untuk developer, tapi BERBAHAYA kalau dilihat penyerang.
// Jadi: detail dicatat di log server, pengguna hanya menerima pesan umum.

// serverError -> 500, kesalahan di sisi server
func serverError(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, "terjadi kesalahan di server", http.StatusInternalServerError)
}

// clientError -> 4xx, kesalahan dari request pengguna
func clientError(w http.ResponseWriter, status int, pesan string) {
	http.Error(w, pesan, status)
}

// notFound -> 404, data yang diminta tidak ada
func notFound(w http.ResponseWriter) {
	clientError(w, http.StatusNotFound, "data tidak ditemukan")
}

// render menjalankan template ke buffer dulu supaya error tidak menghasilkan halaman setengah jadi
func render(w http.ResponseWriter, tpl *template.Template, data any) {
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		serverError(w, err)
		return
	}
	buf.WriteTo(w)
}

// ===================== HANDLER =====================

func produkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))

		// Oper r.Context() ke SEMUA fungsi yang mengakses database.
		// Context ini dibatalkan saat pengguna menutup tab / koneksi putus, sehingga query
		// ikut berhenti dan koneksi cepat kembali ke pool.
		produk, err := ambilSemuaProduk(r.Context(), db, q)
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, tplProduk, ProdukList{Q: q, Produk: produk})
	}
}

func produkFormHandler(w http.ResponseWriter, r *http.Request) {
	render(w, tplProdukForm, ProdukForm{
		Judul:  "Form Tambah Data Produk",
		Action: "/produk",
	})
}

func produkSimpanHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Semua input form berupa string; angka dikonversi dengan strconv.
		// ParseInt(s, 10, 64) -> basis 10, ukuran 64 bit (int64)
		name := strings.TrimSpace(r.PostFormValue("name"))
		price, errHarga := strconv.ParseInt(r.PostFormValue("price"), 10, 64)
		stok, errStok := strconv.Atoi(r.PostFormValue("stok"))
		ket := strings.TrimSpace(r.PostFormValue("keterangan"))

		// buat variabel tipe produk -> masukkan data dari form
		p := Produk{
			Name:      name,
			Price:     price,
			Stok:      stok,
			Ket:       ket,
			CreatedAt: time.Now(),
		}

		// Validasi di server: kumpulkan semua error per field
		errs := map[string]string{}
		if name == "" {
			errs["name"] = "Nama wajib diisi"
		}
		if errHarga != nil || price < 0 {
			errs["price"] = "Harga harus angka 0 atau lebih"
		}
		if errStok != nil || stok < 0 {
			errs["stok"] = "Stok harus angka 0 atau lebih"
		}
		if len(errs) > 0 {
			// Tampilkan form lagi dengan isian sebelumnya + pesan error
			w.WriteHeader(http.StatusUnprocessableEntity)
			render(w, tplProdukForm, ProdukForm{
				Judul:  "Form Tambah Data Produk",
				Action: "/produk",
				Produk: p,
				Errors: errs,
			})
			return
		}

		// simpan produk ke tabel di database
		id, err := simpanProduk(r.Context(), db, p)
		if err != nil {
			serverError(w, err)
			return
		}

		// id hasil LastInsertId dipakai untuk redirect ke halaman detail produk baru.
		// Pola Post/Redirect/Get: setelah POST sukses selalu redirect (303), bukan render.
		http.Redirect(w, r, fmt.Sprintf("/produk/%d", id), http.StatusSeeOther)
	}
}

func produkByIdHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Path parameter selalu string; ubah ke int64. Kalau bukan angka -> 400 Bad Request
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			clientError(w, http.StatusBadRequest, "ID tidak valid")
			return
		}

		// ambil data dari database
		produk, err := getProdukById(r.Context(), db, id)

		// Bedakan "data tidak ada" (404) dengan "error lain" (500).
		// errors.Is mengecek apakah err adalah (atau membungkus) sql.ErrNoRows.
		if errors.Is(err, sql.ErrNoRows) {
			notFound(w)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		render(w, tplProdukDetail, produk)
	}
}

// ===================== AKSES DATABASE =====================

// simpanProduk menjalankan INSERT. Untuk perintah yang TIDAK mengembalikan baris
// (INSERT, UPDATE, DELETE) pakai ExecContext, hasilnya sql.Result.
func simpanProduk(ctx context.Context, db *sql.DB, p Produk) (int64, error) {
	// Tanda ? adalah PLACEHOLDER. Nilai dikirim TERPISAH dari teks SQL, sehingga isi input
	// selalu dianggap DATA, tidak pernah dijalankan sebagai perintah SQL (anti SQL injection).
	// Jumlah ? harus sama dengan jumlah nilai, dan urutannya harus sesuai.
	// (Keterangan kosong disimpan sebagai NULL lewat NULLIF di SQL.)
	res, err := db.ExecContext(ctx,
		"INSERT INTO produk (nama, harga, stok, keterangan, created_at) VALUES (?, ?, ?, NULLIF(?, ''), ?)",
		p.Name, p.Price, p.Stok, p.Ket, p.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	// LastInsertId = id AUTO_INCREMENT dari baris yang baru saja masuk
	id, err := res.LastInsertId()

	return id, err
}

// getProdukById membaca SATU baris.
func getProdukById(ctx context.Context, db *sql.DB, id int64) (Produk, error) {
	var p Produk

	// QueryRowContext dipakai untuk hasil paling banyak satu baris.
	// Tidak perlu rows.Close(); koneksi otomatis dikembalikan setelah Scan.
	// Kalau tidak ada baris yang cocok, Scan mengembalikan sql.ErrNoRows.
	// COALESCE(keterangan, '') mengubah NULL menjadi '' sehingga bisa di-Scan ke string.
	err := db.QueryRowContext(ctx,
		"SELECT id, nama, harga, stok, COALESCE(keterangan, '') AS keterangan, created_at FROM produk WHERE id = ?", id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &p.Ket, &p.CreatedAt)

	return p, err
}

// ambilSemuaProduk membaca banyak baris, dengan filter pencarian opsional.
func ambilSemuaProduk(ctx context.Context, db *sql.DB, kata string) ([]Produk, error) {
	// ===== Kenapa TIDAK boleh menyusun SQL dengan menyambung string? =====
	// Kode rentan:
	//   q := "SELECT ... FROM produk WHERE nama LIKE '%" + kata + "%'"
	// Kalau pengguna mengetik:   ' UNION SELECT id, password, 0, 0, '', NOW() FROM users --
	// SQL yang dijalankan menjadi:
	//   SELECT ... WHERE nama LIKE '%' UNION SELECT id, password, ... FROM users -- %'
	// Isi tabel lain (misalnya password) ikut tampil di halaman. Inilah SQL INJECTION.
	//
	// Solusi: placeholder ?. Tanda % untuk LIKE ditempel ke NILAI, bukan ke teks SQL.
	// Catatan: placeholder hanya untuk NILAI, tidak bisa untuk nama tabel/kolom.
	query := "SELECT id, nama, harga, stok, COALESCE(keterangan, '') AS keterangan, created_at FROM produk"
	var args []any // argumen untuk placeholder; any = tipe apa saja
	if kata != "" {
		query += " WHERE nama LIKE ?"
		args = append(args, "%"+kata+"%")
	}
	query += " ORDER BY id DESC"

	// args... "membuka" slice menjadi argumen satu per satu
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // wajib, supaya koneksi kembali ke pool

	var hasil []Produk
	for rows.Next() {
		var p Produk
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &p.Ket, &p.CreatedAt); err != nil {
			return nil, err
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}
