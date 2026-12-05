package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt" // hashing password

	"go-produk/internal/model"
	"go-produk/internal/repository"
)

// AuthService berisi aturan register, login, dan logout.
// ValidasiError sudah didefinisikan di service/produk.go; karena satu package, bisa langsung dipakai.
type AuthService struct {
	Users    *repository.UserRepo
	Sessions *repository.SessionRepo
}

// Register memvalidasi data lalu menyimpan user dengan password yang sudah di-hash.
//
// Kenapa password di-HASH dengan bcrypt?
//   - Hash adalah fungsi satu arah: dari hash tidak bisa dikembalikan ke password asli
//   - bcrypt sengaja dibuat LAMBAT dan memakai salt acak, sehingga menebak jutaan password
//     menjadi sangat mahal kalau database bocor
//   - Plaintext, MD5, atau SHA256 biasa TIDAK disarankan: terlalu cepat untuk ditebak
func (s *AuthService) Register(ctx context.Context, nama, email, password string) error {
	nama = strings.TrimSpace(nama)
	// email dinormalisasi ke huruf kecil supaya "Budi@Mail.com" dan "budi@mail.com" dianggap sama
	email = strings.ToLower(strings.TrimSpace(email))

	if nama == "" {
		return &ValidasiError{"Nama wajib diisi"}
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return &ValidasiError{"Format email tidak valid"}
	}
	if len(password) < 8 || len(password) > 72 { // bcrypt maksimal 72 byte
		return &ValidasiError{"Password 8 sampai 72 karakter"}
	}

	// GenerateFromPassword menghasilkan hash (sudah termasuk salt) dari password.
	// DefaultCost menentukan seberapa lambat proses hash-nya.
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.Users.Tambah(ctx, nama, email, string(hash))
}

// Login mengembalikan token session baru jika email dan password cocok.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	id, hash, err := s.Users.HashByEmail(ctx, email)
	// Email tidak terdaftar dan password salah diberi pesan yang SAMA ("email atau password
	// salah"), supaya penyerang tidak bisa mengetahui email mana yang terdaftar.
	if errors.Is(err, model.ErrNotFound) {
		return "", model.ErrLoginGagal
	}
	if err != nil {
		return "", err
	}

	// CompareHashAndPassword meng-hash password yang diketik lalu membandingkannya dengan
	// hash di database. Hasil nil berarti cocok.
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", model.ErrLoginGagal
	}

	// Setiap login berhasil selalu membuat token BARU
	return s.Sessions.Buat(ctx, id)
}

// UserDariToken dipakai middleware untuk mengetahui siapa pemilik cookie session
func (s *AuthService) UserDariToken(ctx context.Context, token string) (model.User, error) {
	return s.Sessions.UserDariToken(ctx, token)
}

// DaftarUser dipakai halaman admin. Pengecekan "hanya admin" dilakukan oleh middleware
// RequireRole pada route-nya.
func (s *AuthService) DaftarUser(ctx context.Context) ([]model.User, error) {
	return s.Users.Semua(ctx)
}

// Logout menghapus session di server
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.Sessions.Hapus(ctx, token)
}
