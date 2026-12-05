// Menghubungkan aplikasi web Go ke database MySQL lalu menampilkan isi tabel.
//
// Persiapan:
//   1. Jalankan db/schema.sql di MySQL (membuat database toko + tabel produk + data awal)
//   2. Salin .env.example menjadi .env, sesuaikan user/password
//   3. Download dependency (sekali saja): go mod tidy
//   4. Jalankan: go run .   lalu buka http://localhost:8080/produk
//
// Tips auto reload saat development (server restart otomatis setiap file berubah):
//   go install github.com/bokwoon95/wgo@latest
//   wgo run -file .html main.go
// Kalau perintah wgo tidak dikenali, tambahkan folder %USERPROFILE%\go\bin ke PATH.

package main

import (
	"bytes"
	"context"      // batas waktu dan pembatalan operasi
	"database/sql" // package STANDAR Go untuk semua database relasional (MySQL, PostgreSQL, ...)
	"html/template"
	"log"
	"net/http"
	"os" // membaca environment variable
	"strconv"
	"time"

	// Driver = implementasi khusus untuk satu jenis database.
	// Tanda _ artinya package di-import HANYA untuk efek sampingnya: saat di-load, driver
	// mendaftarkan dirinya dengan nama "mysql" ke database/sql. Kode kita sendiri tidak
	// memanggil package ini langsung, cukup memakai API database/sql, sehingga driver
	// bisa diganti (misalnya ke PostgreSQL) tanpa mengubah banyak kode.
	_ "github.com/go-sql-driver/mysql"

	// godotenv membaca file .env lalu memasukkan isinya ke environment variable
	"github.com/joho/godotenv"
)

// Produk mewakili satu baris tabel produk.
// Tipe Go disesuaikan dengan tipe kolom MySQL:
//
//	BIGINT -> int64, INT -> int, VARCHAR/TEXT -> string, TIMESTAMP -> time.Time
type Produk struct {
	ID        int64
	Name      string
	Price     int64
	Stok      int
	Ket       string // kolom keterangan bisa NULL, lihat penanganannya di ambilSemuaProduk
	CreatedAt time.Time
}

// rupiah memformat angka jadi "Rp39.000.000"
func rupiah(n int64) string {
	s := strconv.FormatInt(n, 10) // int64 -> string basis 10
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

func main() {
	// ===================== 1. KONFIGURASI DARI ENVIRONMENT =====================
	// Data rahasia (password database) TIDAK ditulis di kode, tapi dibaca dari environment
	// variable. Saat development nilainya disimpan di file .env (jangan di-commit).
	_ = godotenv.Load() // baca .env jika ada; error diabaikan karena di server bisa saja tanpa .env

	dsn := os.Getenv("DB_DSN") // DSN = Data Source Name, "alamat lengkap" database
	if dsn == "" {
		log.Fatal("DB_DSN belum di-set (cek file .env)")
	}

	// ===================== 2. MEMBUKA DATABASE =====================
	// sql.Open BELUM menghubungi server MySQL; ia hanya menyiapkan objek *sql.DB.
	// Error di sini hanya muncul kalau nama driver salah atau format DSN rusak.
	db, err := sql.Open("mysql", dsn) // db bertipe *sql.DB
	if err != nil {
		log.Fatal(err)
	}
	// defer menunda pemanggilan sampai fungsi main selesai: pool ditutup saat program berhenti
	defer db.Close()

	// *sql.DB BUKAN satu koneksi, melainkan POOL (kumpulan koneksi):
	//   - query butuh koneksi -> ambil satu dari pool (atau buat baru)
	//   - query selesai       -> koneksi dikembalikan ke pool untuk dipakai query berikutnya
	// Aturan: buat SATU *sql.DB di main() untuk seluruh aplikasi, lalu bagikan ke handler.
	// Aman dipakai banyak request bersamaan. JANGAN sql.Open di dalam handler
	// (setiap request membuat pool baru -> koneksi menumpuk).

	// Batasi ukuran pool. Default MaxOpenConns tidak terbatas, sehingga traffic tinggi bisa
	// menghabiskan jatah koneksi MySQL ("too many connections").
	db.SetMaxOpenConns(25)                 // maksimal koneksi yang terbuka bersamaan
	db.SetMaxIdleConns(25)                 // koneksi menganggur yang tetap disimpan untuk dipakai ulang
	db.SetConnMaxLifetime(5 * time.Minute) // ganti koneksi yang sudah tua sebelum diputus MySQL

	// ===================== 3. CEK KONEKSI SAAT STARTUP =====================
	// Karena sql.Open tidak benar-benar terhubung, kita PING sekali di awal.
	// Lebih baik program gagal saat dinyalakan daripada saat pengguna pertama datang.
	// context.WithTimeout memberi batas tunggu 5 detik; tanpa ini program bisa menggantung
	// lama kalau host database salah.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // lepaskan resource context setelah selesai

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("database tidak bisa dihubungi: %v", err)
	}
	log.Println("database terhubung")
	// Ping cukup sekali di sini, tidak perlu di setiap request.

	// ===================== 4. ROUTE =====================
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/produk", http.StatusSeeOther)
	})
	// produkHandler(db) MENGEMBALIKAN handler. Dengan cara ini db "dititipkan" ke handler
	// tanpa memakai variabel global (pola closure).
	mux.HandleFunc("GET /produk", produkHandler(db))
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// produkHandler adalah fungsi yang mengembalikan http.HandlerFunc.
// Fungsi di dalamnya masih bisa mengakses variabel db dari fungsi luar (closure).
func produkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// r.Context() dibatalkan otomatis jika pengguna menutup tab, sehingga query yang
		// sedang berjalan ikut dihentikan dan koneksi cepat kembali ke pool
		produk, err := ambilSemuaProduk(r.Context(), db)
		if err != nil {
			// Error detail dicatat di log server, pengguna hanya melihat pesan umum
			log.Printf("ambil produk: %v", err)
			http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
			return
		}

		var buf bytes.Buffer
		if err := tplProduk.ExecuteTemplate(&buf, "layout", produk); err != nil {
			log.Printf("render: %v", err)
			http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
			return
		}
		buf.WriteTo(w)
	}
}

// ambilSemuaProduk menjalankan SELECT yang menghasilkan BANYAK baris.
// Konvensi Go: ctx context.Context selalu menjadi parameter PERTAMA.
func ambilSemuaProduk(ctx context.Context, db *sql.DB) ([]Produk, error) {
	// QueryContext dipakai untuk SELECT banyak baris, hasilnya *sql.Rows (seperti kursor).
	// Kolom ditulis EKSPLISIT (hindari SELECT *): kalau tabel ditambah kolom baru,
	// urutan Scan tidak ikut rusak.
	rows, err := db.QueryContext(ctx,
		"SELECT id, nama, harga, stok, keterangan, created_at FROM produk ORDER BY id")
	if err != nil {
		return nil, err
	}
	// rows.Close WAJIB. Selama rows belum ditutup, koneksi tidak kembali ke pool.
	// defer memastikan Close dipanggil apa pun yang terjadi (termasuk return karena error).
	defer rows.Close()

	var hasil []Produk
	// rows.Next() maju ke baris berikutnya; mengembalikan false kalau baris habis atau error
	for rows.Next() {
		var p Produk

		// Kolom keterangan bisa bernilai NULL. Scan NULL ke string biasa akan error:
		//   "converting NULL to string is unsupported"
		// Solusi 1 (dipakai di sini): tampung ke sql.NullString yang punya field Valid.
		// Solusi 2: ubah di SQL dengan COALESCE(keterangan, '') sehingga NULL menjadi ''.
		// Solusi terbaik saat merancang tabel: NOT NULL DEFAULT '' jika "kosong" sudah cukup;
		// NULL hanya dipakai kalau "tidak diisi" memang berbeda arti dengan "kosong".
		var ket sql.NullString

		// Scan menyalin nilai kolom ke variabel Go. Butuh POINTER (&) supaya bisa mengisi,
		// dan urutannya HARUS sama dengan urutan kolom di SELECT.
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stok, &ket, &p.CreatedAt); err != nil {
			return nil, err
		}

		if ket.Valid { // Valid = true kalau nilainya bukan NULL
			p.Ket = ket.String
		}
		hasil = append(hasil, p)
	}
	// rows.Err() menangkap error yang terjadi DI TENGAH iterasi (misalnya koneksi putus),
	// yang tidak terlihat dari rows.Next() saja
	return hasil, rows.Err()
}
