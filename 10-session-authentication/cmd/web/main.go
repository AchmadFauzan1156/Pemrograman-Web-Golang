// Aplikasi produk + autentikasi (register, login, logout) berbasis session & cookie.
// Semua halaman produk WAJIB login.
//
// Persiapan:
//   1. Jalankan db/schema.sql (tabel produk, users, sessions)
//   2. Salin .env.example -> .env
//   3. go mod tidy   (mengunduh golang.org/x/crypto untuk bcrypt)
//   4. go run ./cmd/web   lalu buka http://localhost:8080 -> diarahkan ke /login -> daftar akun
//
// Alur request:
//   Logging -> mux ─┬─ /login, /register          (publik, tanpa login)
//                   └─ RequireLogin -> privat ─── /, /profil, /produk..., /logout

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

	// Komponen autentikasi: dua repository (users & sessions) -> satu service
	authSvc := &service.AuthService{
		Users:    &repository.UserRepo{DB: db},
		Sessions: &repository.SessionRepo{DB: db},
	}
	authH := &handler.AuthHandler{Svc: authSvc, View: view, CookieSecure: cfg.CookieSecure}
	authMw := &middleware.Auth{Svc: authSvc}

	// ===================== ROUTE PRIVAT (wajib login) =====================
	// Semua route yang butuh login didaftarkan ke mux "privat"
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
	privat.HandleFunc("POST /logout", authH.Logout) // logout lewat POST, bukan link GET

	// ===================== ROUTE PUBLIK =====================
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", authH.FormLogin)
	mux.HandleFunc("POST /login", authH.Login)
	mux.HandleFunc("GET /register", authH.FormRegister)
	mux.HandleFunc("POST /register", authH.Register)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))
	// "/" tanpa method dan tanpa {$} menangkap SEMUA path yang tidak cocok di atas,
	// lalu meneruskannya ke mux privat melalui RequireLogin.
	// Hasilnya "deny by default": route baru di privat otomatis wajib login.
	mux.Handle("/", authMw.RequireLogin(privat))

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           middleware.Logging(mux), // tetap mux (yang publik) sebagai pintu masuk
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
