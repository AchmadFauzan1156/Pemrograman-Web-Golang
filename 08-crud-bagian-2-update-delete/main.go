// CRUD lengkap: Create, Read, Update, Delete untuk tabel produk.
//
// Persiapan:
//   1. Jalankan db/schema.sql di MySQL
//   2. Salin .env.example menjadi .env, sesuaikan user/password
//   3. go mod tidy
//   4. go run .   lalu buka http://localhost:8080/produk
//
// Route CRUD lengkap:
//   GET  /produk              daftar
//   GET  /produk/form         form tambah
//   POST /produk              simpan baru
//   GET  /produk/{id}         detail
//   GET  /produk/{id}/edit    form edit (berisi data lama)
//   POST /produk/{id}/edit    simpan perubahan
//   GET  /produk/{id}/hapus   halaman konfirmasi hapus
//   POST /produk/{id}/hapus   hapus
//
// Aksi yang MENGUBAH data (simpan, ubah, hapus) selalu memakai POST, tidak pernah GET.

package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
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
	ID        int
	Name      string
	Price     int
	Stok      int
	Ket       string
	CreatedAt time.Time
}

// ProdukForm dipakai bersama oleh form TAMBAH dan form EDIT.
// Yang berbeda hanya Judul, Action (alamat tujuan submit), dan isi Produk:
//
//	tambah -> Produk kosong, Action "/produk"
//	edit   -> Produk berisi data lama (pre-fill), Action "/produk/{id}/edit"
//
// Dengan begitu cukup SATU template form dan SATU fungsi validasi.
type ProdukForm struct {
	Judul  string
	Action string
	Produk Produk
	Errors map[string]string
}

// ProdukList adalah data halaman daftar, termasuk pesan flash setelah redirect
type ProdukList struct {
	Flash  string
	Produk []Produk
}

// pesanFlash menerjemahkan KODE dari query string menjadi pesan.
// Teks pesan TIDAK diambil langsung dari URL, supaya orang tidak bisa membuat link
// berisi pesan palsu, contoh: /produk?pesan=Akun+Anda+diblokir...
var pesanFlash = map[string]string{
	"dibuat":  "Produk berhasil disimpan",
	"diubah":  "Produk berhasil diubah",
	"dihapus": "Produk berhasil dihapus",
}

// rupiah memformat angka jadi "Rp39.000.000"
func rupiah(n int) string {
	s := strconv.Itoa(n)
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

func add_one(n int) int {
	return n + 1
}

var funcs = template.FuncMap{"rupiah": rupiah, "add_one": add_one}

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
var tplProdukHapus = parseHalaman("produk/hapus.html")

func main() {
	_ = godotenv.Load() // baca .env jika ada

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN belum di-set (cek file .env)")
	}

	db, err := sql.Open("mysql", dsn) // db bertipe *sql.DB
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

	// create & read
	mux.HandleFunc("GET /produk", produkHandler(db))
	mux.HandleFunc("GET /produk/form", produkFormHandler)
	mux.HandleFunc("POST /produk", produkSimpanHandler(db))
	mux.HandleFunc("GET /produk/{id}", produkByIdHandler(db))

	// update
	mux.HandleFunc("GET /produk/{id}/edit", produkEditFormHandler(db))
	mux.HandleFunc("POST /produk/{id}/edit", produkUpdateHandler(db))

	// hapus
	mux.HandleFunc("GET /produk/{id}/hapus", produkKonfirmasiHapusHandler(db))
	mux.HandleFunc("POST /produk/{id}/hapus", produkDeleteHandler(db))

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// ===================== HELPER =====================

func serverError(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, "terjadi kesalahan di server", http.StatusInternalServerError)
}

func render(w http.ResponseWriter, tpl *template.Template, data any) {
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		serverError(w, err)
		return
	}
	buf.WriteTo(w)
}

// idDariPath mengambil {id} dari URL dan mengubahnya ke int.
// Mengembalikan ok=false (dan sudah menulis 400) kalau id bukan angka.
func idDariPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// produkDariForm membaca field form menjadi struct Produk.
// Dipakai oleh simpan DAN update, sehingga kode baca form tidak ditulis dua kali.
// Hanya field yang memang boleh diisi pengguna yang dibaca (bukan ID, bukan CreatedAt).
func produkDariForm(r *http.Request) (Produk, map[string]string) {
	price, errHarga := strconv.Atoi(r.PostFormValue("price"))
	stok, errStok := strconv.Atoi(r.PostFormValue("stok"))
	p := Produk{
		Name:  strings.TrimSpace(r.PostFormValue("name")),
		Price: price,
		Stok:  stok,
		Ket:   strings.TrimSpace(r.PostFormValue("keterangan")),
	}

	// satu fungsi validasi untuk tambah dan edit
	errs := map[string]string{}
	if p.Name == "" {
		errs["name"] = "Nama wajib diisi"
	}
	if errHarga != nil || p.Price < 0 {
		errs["price"] = "Harga harus angka 0 atau lebih"
	}
	if errStok != nil || p.Stok < 0 {
		errs["stok"] = "Stok harus angka 0 atau lebih"
	}
	return p, errs
}

// ===================== HANDLER: CREATE & READ =====================

func produkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		produk, err := ambilSemuaProduk(r.Context(), db)
		if err != nil {
			serverError(w, err)
			return
		}
		// Kode pesan dari URL (?pesan=dihapus) diterjemahkan lewat map.
		// Kode yang tidak dikenal menghasilkan "" sehingga tidak ada yang ditampilkan.
		flash := pesanFlash[r.URL.Query().Get("pesan")]

		render(w, tplProduk, ProdukList{Flash: flash, Produk: produk})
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
		p, errs := produkDariForm(r)
		if len(errs) > 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			render(w, tplProdukForm, ProdukForm{Judul: "Form Tambah Data Produk", Action: "/produk", Produk: p, Errors: errs})
			return
		}
		p.CreatedAt = time.Now()

		if _, err := simpanProduk(r.Context(), db, p); err != nil {
			serverError(w, err)
			return
		}
		// Pesan sukses dikirim lewat query string karena setelah redirect,
		// request GET berikutnya adalah request BARU yang tidak ingat apa-apa.
		http.Redirect(w, r, "/produk?pesan=dibuat", http.StatusSeeOther)
	}
}

func produkByIdHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDariPath(w, r)
		if !ok {
			return
		}
		produk, err := getProdukById(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, tplProdukDetail, produk)
	}
}

// ===================== HANDLER: UPDATE =====================

// produkEditFormHandler: ambil data lama dari database, tampilkan di form yang SAMA
// dengan form tambah, tetapi field-nya sudah terisi (pre-fill).
func produkEditFormHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDariPath(w, r)
		if !ok {
			return
		}
		// ambil data dari database
		produk, err := getProdukById(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		render(w, tplProdukForm, ProdukForm{
			Judul:  "Form Update Produk",
			Action: fmt.Sprintf("/produk/%d/edit", id), // form dikirim ke alamat edit
			Produk: produk,                             // isian lama
		})
	}
}

func produkUpdateHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDariPath(w, r)
		if !ok {
			return
		}
		p, errs := produkDariForm(r)
		// ID diambil dari URL, BUKAN dari isian form, karena URL itulah yang menentukan
		// data mana yang sedang diedit
		p.ID = id
		if len(errs) > 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			render(w, tplProdukForm, ProdukForm{
				Judul:  "Form Update Produk",
				Action: fmt.Sprintf("/produk/%d/edit", id),
				Produk: p,
				Errors: errs,
			})
			return
		}

		err := updateProduk(r.Context(), db, p)
		if errors.Is(err, sql.ErrNoRows) { // tidak ada baris yang berubah -> id tidak ada
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		http.Redirect(w, r, "/produk?pesan=diubah", http.StatusSeeOther)
	}
}

// ===================== HANDLER: DELETE =====================
// Kenapa hapus TIDAK boleh lewat link GET, misalnya <a href="/produk/5/hapus">?
//   - GET seharusnya AMAN: hanya membaca, tidak mengubah data
//   - Browser bisa melakukan prefetch link, crawler mesin pencari mengikuti semua link,
//     sehingga data bisa terhapus tanpa ada yang menekan tombol
// Karena itu GET hanya menampilkan halaman konfirmasi, penghapusan dilakukan oleh POST.

// produkKonfirmasiHapusHandler menampilkan "Yakin hapus produk X?" beserta tombolnya
func produkKonfirmasiHapusHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDariPath(w, r)
		if !ok {
			return
		}
		produk, err := getProdukById(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, tplProdukHapus, produk)
	}
}

func produkDeleteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDariPath(w, r)
		if !ok {
			return
		}

		// hapus data dari database
		err := hapusProdukById(r.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		http.Redirect(w, r, "/produk?pesan=dihapus", http.StatusSeeOther)
	}
}

// ===================== AKSES DATABASE =====================

// Kolom deleted_at dipakai untuk SOFT DELETE: data tidak benar-benar dihapus,
// hanya ditandai waktu penghapusannya. Karena itu semua SELECT wajib menyaring
// "deleted_at IS NULL" supaya data yang sudah dihapus tidak ikut tampil.

func ambilSemuaProduk(ctx context.Context, db *sql.DB) ([]Produk, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT id, nama, harga, stok, coalesce(keterangan,'') as keterangan, created_at FROM produk WHERE deleted_at IS NULL ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

func getProdukById(ctx context.Context, db *sql.DB, id int) (Produk, error) {
	var p Produk

	err := db.QueryRowContext(ctx,
		"SELECT id, nama, harga, stok, coalesce(keterangan,'') as keterangan, created_at FROM produk WHERE id = ? AND deleted_at IS NULL", id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &p.Ket, &p.CreatedAt)

	return p, err
}

func simpanProduk(ctx context.Context, db *sql.DB, p Produk) (int64, error) {
	res, err := db.ExecContext(ctx,
		"INSERT INTO produk (nama, harga, stok, keterangan, created_at) VALUES (?, ?, ?, ?, ?)",
		p.Name, p.Price, p.Stok, p.Ket, p.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()

	return id, err
}

// updateProduk menjalankan UPDATE lalu memeriksa RowsAffected.
func updateProduk(ctx context.Context, db *sql.DB, p Produk) error {
	// WHERE id=? wajib ada; tanpa WHERE, SEMUA baris tabel ikut berubah.
	// updated_at=NOW() mencatat kapan data terakhir diubah.
	res, err := db.ExecContext(ctx,
		"UPDATE produk SET nama=?, harga=?, stok=?, keterangan=?, updated_at=NOW() WHERE id=? AND deleted_at IS NULL",
		p.Name, p.Price, p.Stok, p.Ket, p.ID,
	)
	if err != nil {
		return err
	}
	// RowsAffected = jumlah baris yang terkena perintah.
	// 0 berarti tidak ada baris dengan id tersebut -> anggap "tidak ditemukan".
	// (Catatan: MySQL menghitung baris yang BENAR-BENAR berubah; karena updated_at selalu
	// berganti, baris yang ditemukan pasti terhitung.)
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// hapusProdukById melakukan SOFT DELETE.
//
// Hard delete vs soft delete:
//
//	Hard delete -> DELETE FROM produk WHERE id = ?
//	               baris hilang permanen, tidak bisa dikembalikan
//	Soft delete -> UPDATE produk SET deleted_at = NOW() WHERE id = ?
//	               baris tetap ada (bisa dipulihkan, riwayat terjaga), tapi
//	               semua SELECT harus menambahkan "WHERE deleted_at IS NULL"
//	               (alternatif lain: kolom boolean soft_delete = 1)
func hapusProdukById(ctx context.Context, db *sql.DB, id int) error {
	res, err := db.ExecContext(ctx,
		"UPDATE produk SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL", id,
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}
