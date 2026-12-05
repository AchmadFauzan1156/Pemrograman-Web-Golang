package model

import "errors"

var (
	ErrEmailTerpakai = errors.New("email sudah terdaftar")
	ErrLoginGagal    = errors.New("email atau password salah")
	// ErrForbidden: user sudah login (identitas jelas) tapi TIDAK BERHAK melakukan aksi ini
	ErrForbidden = errors.New("akses ditolak")
)

// Authentication vs Authorization:
//   Authentication -> "kamu siapa?"  (login, dicek lewat session)
//   Authorization  -> "kamu boleh apa?" (dicek SETELAH authentication, di SETIAP request)
//
// Status HTTP yang sesuai:
//   belum login                       -> 401 (di web: redirect ke /login)
//   sudah login tapi tidak berhak     -> 403 Forbidden
//   data rahasia milik orang lain     -> boleh 404, supaya keberadaan datanya tidak bocor
//
// RBAC (Role-Based Access Control): hak ditentukan oleh ROLE user.
//   User --punya--> Role --punya--> Permission --atas--> Resource
//   Budi    user       produk:edit       produk milik Budi
//   Ani     admin      user:lihat        halaman /admin/users
// Model lain: ACL (daftar user per data), Ownership (pemilik data), ABAC (atribut user,
// data, dan konteks). Aplikasi ini memakai kombinasi RBAC + Ownership.

// Role ditulis sebagai KONSTANTA, bukan string "admin" yang diketik di banyak tempat.
// Salah ketik konstanta = error saat compile; salah ketik string = bug diam-diam.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User tidak memuat password hash, aman dikirim ke handler dan template
type User struct {
	ID    int64
	Nama  string
	Email string
	Role  string
}

// IsAdmin memakai ALLOW-LIST: hanya role yang persis "admin" yang dianggap admin.
// Jangan memakai deny-list seperti `Role != "user"`, karena role baru apa pun
// (misalnya "gudang") akan otomatis mendapat hak admin.
func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// BolehUbah: SATU-SATUNYA aturan siapa yang boleh mengubah/menghapus produk.
// Dipakai di service (penegakan aturan) DAN di template (menampilkan/menyembunyikan tombol).
// Satu aturan di satu tempat -> tidak ada versi aturan yang berbeda-beda.
func (u User) BolehUbah(p Produk) bool {
	return u.IsAdmin() || p.UserID == u.ID // admin boleh semua, user hanya miliknya
}
