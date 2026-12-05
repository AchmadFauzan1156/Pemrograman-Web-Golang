// Aplikasi produk dengan struktur berlapis.
//
// Struktur folder:
//   cmd/web/main.go            -> hanya MENYAMBUNG semua komponen (wiring)
//   internal/model/            -> struct data bersama
//   internal/repository/       -> SQL (urusan database)
//   internal/service/          -> aturan bisnis (validasi)
//   internal/handler/          -> urusan HTTP (baca request, render template)
//   internal/config/           -> konfigurasi dari environment
//   internal/middleware/       -> pembungkus handler (logging)
//   templates/, public/, db/   -> tampilan, file statis, skema database
//
// Folder internal/ istimewa: compiler Go MENOLAK import package di dalamnya dari luar
// module ini. Jadi kode di sana benar-benar privat untuk aplikasi ini.
//
// Tujuan pemisahan: setiap bagian punya SATU tanggung jawab, tampilan & fitur tetap sama.
//
// Persiapan: jalankan db/schema.sql, salin .env.example -> .env, lalu go mod tidy.
// Jalankan dari ROOT project (supaya path templates/ ketemu):
//   go run ./cmd/web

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

	// ===================== WIRING (menyambung dependency) =====================
	// Urutannya dari bawah ke atas: db -> ProdukRepo -> ProdukService -> ProdukHandler.
	// Setiap lapisan hanya menerima lapisan tepat di bawahnya lewat field struct.
	view := handler.NewRenderer()
	halaman := &handler.HalamanHandler{View: view}

	produkRepo := &repository.ProdukRepo{DB: db}
	produkSvc := &service.ProdukService{Repo: produkRepo}
	produk := &handler.ProdukHandler{Svc: produkSvc, View: view}

	// ===================== ROUTE =====================
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", halaman.Home)
	mux.HandleFunc("GET /profil", halaman.Profil)
	mux.HandleFunc("GET /produk", produk.Daftar)
	mux.HandleFunc("GET /produk/form", produk.FormTambah)
	mux.HandleFunc("POST /produk", produk.Simpan)
	mux.HandleFunc("GET /produk/{id}", produk.Detail)
	mux.HandleFunc("GET /produk/{id}/edit", produk.FormEdit)
	mux.HandleFunc("POST /produk/{id}/edit", produk.Update)
	mux.HandleFunc("POST /produk/{id}/hapus", produk.Hapus)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("public"))))

	// http.Server dengan timeout, dan seluruh mux dibungkus middleware Logging
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           middleware.Logging(mux),
		ReadHeaderTimeout: 5 * time.Second,  // batas membaca header request
		ReadTimeout:       10 * time.Second, // batas membaca seluruh request
		WriteTimeout:      30 * time.Second, // batas menulis response
		IdleTimeout:       60 * time.Second, // batas koneksi keep-alive menganggur
	}

	log.Printf("server jalan di %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}

// bukaDB membuka pool koneksi dan memastikan database bisa dihubungi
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
		db.Close() // tutup pool yang sudah dibuat sebelum mengembalikan error
		return nil, err
	}
	log.Println("database terhubung")
	return db, nil
}
