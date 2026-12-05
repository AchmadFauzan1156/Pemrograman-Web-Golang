// Aplikasi produk + autentikasi + otorisasi (RBAC + ownership).
//
// Matriks akses (dirancang SEBELUM menulis kode):
//
//	Aksi                                   Tamu   User   Admin
//	Login, register                         ya     ya     ya
//	Lihat daftar & detail produk            -      ya     ya
//	Tambah produk                           -      ya     ya
//	Edit / hapus produk milik sendiri       -      ya     ya
//	Edit / hapus produk milik orang lain    -      -      ya
//	Lihat daftar pengguna (/admin/users)    -      -      ya
//
// Persiapan:
//   1. Jalankan db/schema.sql
//   2. Salin .env.example -> .env, lalu go mod tidy
//   3. go run ./cmd/web, daftar akun lewat /register
//   4. Jadikan akun itu admin (lihat bagian bawah db/schema.sql), login ulang
//   5. Uji aturan: go test ./...
//
// Alur akhir:
//
//	CSRF -> Logging -> mux ─┬─ /login, /register                      (publik)
//	                        └─ RequireLogin -> privat ─┬─ /produk...   (user & admin)
//	                                                   └─ RequireRole -> /admin/users (admin)

package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"go-produk/internal/config"
	"go-produk/internal/handler"
	"go-produk/internal/middleware"
	"go-produk/internal/model"
	"go-produk/internal/repository"
	"go-produk/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := bukaDB(cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// ===================== WIRING =====================
	view := handler.NewRenderer()
	halaman := &handler.HalamanHandler{View: view}

	produkRepo := &repository.ProdukRepo{DB: db}
	produkSvc := &service.ProdukService{Repo: produkRepo}
	produk := &handler.ProdukHandler{Svc: produkSvc, View: view}

	authSvc := &service.AuthService{
		Users:    &repository.UserRepo{DB: db},
		Sessions: &repository.SessionRepo{DB: db},
	}
	authH := &handler.AuthHandler{Svc: authSvc, View: view, CookieSecure: cfg.CookieSecure}
	authMw := &middleware.Auth{Svc: authSvc}

	admin := &handler.AdminHandler{Svc: authSvc, View: view}
	// khususAdmin adalah middleware yang hanya meloloskan role admin
	khususAdmin := middleware.RequireRole(model.RoleAdmin)

	// ===================== ROUTE PRIVAT (wajib login) =====================
	// DENY BY DEFAULT: semua route di sini otomatis wajib login.
	// Route publik hanya yang SENGAJA didaftarkan di mux publik di bawah.
	privat := http.NewServeMux()
	privat.HandleFunc("GET /{$}", halaman.Home)
	privat.HandleFunc("GET /profil", halaman.Profil)
	privat.HandleFunc("GET /produk", produk.Daftar)
	privat.HandleFunc("GET /produk/form", produk.FormTambah)
	privat.HandleFunc("POST /produk", produk.Simpan)
	privat.HandleFunc("GET /produk/{id}", produk.Detail)
	privat.HandleFunc("GET /produk/{id}/edit", produk.FormEdit)
	privat.HandleFunc("POST /produk/{id}/edit", produk.Update)
	privat.HandleFunc("POST /produk/{id}/hapus", produk.Hapus)
	privat.HandleFunc("POST /logout", authH.Logout)

	// khusus admin: handler dibungkus RequireRole.
	// http.HandlerFunc(admin.Users) mengubah method biasa menjadi http.Handler.
	privat.Handle("GET /admin/users", khususAdmin(http.HandlerFunc(admin.Users)))

	// ===================== ROUTE PUBLIK =====================
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", authH.FormLogin)
	mux.HandleFunc("POST /login", authH.Login)
	mux.HandleFunc("GET /register", authH.FormRegister)
	mux.HandleFunc("POST /register", authH.Register)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))
	mux.Handle("/", authMw.RequireLogin(privat)) // sisanya lewat RequireLogin

	// ===================== PROTEKSI CSRF =====================
	// CSRF (Cross-Site Request Forgery): situs lain mengirim request ATAS NAMA user.
	// Contoh: admin sedang login, lalu membuka situs jahat berisi
	//   <form method="POST" action="https://go-produk.id/produk/3/hapus"></form>
	//   <script>document.forms[0].submit()</script>
	// Browser ikut mengirim cookie session -> produk terhapus dengan hak admin.
	//
	// Lapisan perlindungan:
	//   1. Cookie SameSite=Lax (sudah dipasang saat login)
	//   2. Aksi yang mengubah data HANYA lewat POST, tidak pernah lewat GET
	//   3. Tolak POST yang berasal dari origin (situs) lain:
	//      http.NewCrossOriginProtection() bawaan Go 1.25+ memeriksa header
	//      Sec-Fetch-Site / Origin yang dikirim browser.
	//      (Go versi lama: pakai token CSRF di setiap form, misalnya gorilla/csrf.)
	csrf := http.NewCrossOriginProtection()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           csrf.Handler(middleware.Logging(mux)), // CSRF dicek paling awal
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("server jalan di %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}

func bukaDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	log.Println("database terhubung")
	return db, nil
}
