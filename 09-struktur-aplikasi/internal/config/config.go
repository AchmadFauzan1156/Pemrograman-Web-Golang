// Package config membaca semua konfigurasi aplikasi dari environment variable di satu tempat.
package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config menampung semua pengaturan yang dibutuhkan aplikasi
type Config struct {
	Addr  string // alamat server, contoh ":8080"
	DBDSN string // alamat database
}

// Load membaca .env (jika ada) lalu mengisi Config
func Load() (Config, error) {
	_ = godotenv.Load() // baca .env jika ada

	cfg := Config{
		Addr:  getEnv("ADDR", ":8080"), // boleh tidak di-set, default :8080
		DBDSN: os.Getenv("DB_DSN"),     // wajib
	}
	if cfg.DBDSN == "" {
		return cfg, errors.New("DB_DSN belum di-set (cek file .env)")
	}
	return cfg, nil
}

// getEnv mengembalikan nilai environment variable, atau nilai default kalau kosong
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
