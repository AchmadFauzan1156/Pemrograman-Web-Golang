package model

import "errors"

// Error milik aplikasi didefinisikan di model (seperti ErrNotFound) supaya bisa dipakai
// bersama oleh repository, service, dan handler tanpa saling meng-import.
var (
	ErrEmailTerpakai = errors.New("email sudah terdaftar")
	ErrLoginGagal    = errors.New("email atau password salah")
)

// User TIDAK memuat password hash, jadi aman dikirim ke handler dan template.
// Hash password hanya dibaca repository saat proses login, lalu tidak disimpan di mana pun.
type User struct {
	ID    int64
	Nama  string
	Email string
}
