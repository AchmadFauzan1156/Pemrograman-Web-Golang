package repository

import (
	"context"
	"crypto/rand" // generator acak yang aman untuk keamanan (BUKAN math/rand yang bisa ditebak)
	"database/sql"
	"errors"

	"go-produk/internal/model"
)

// SessionRepo mengurus tabel sessions.
//
// HTTP bersifat STATELESS: setiap request berdiri sendiri, server tidak ingat siapa yang
// sudah login. Solusinya SESSION: server menyimpan data login di tabel sessions
// (token -> user_id), browser hanya membawa TOKEN acak lewat cookie di setiap request.
//
//	POST /login (email+password benar)
//	  <- Set-Cookie: session=K7F2...; HttpOnly
//	GET /produk
//	  -> Cookie: session=K7F2...
//	  server cek tabel sessions: K7F2... milik user id 3 -> lolos
type SessionRepo struct {
	DB *sql.DB
}

// Buat membuat session baru untuk user dan mengembalikan token-nya
func (r *SessionRepo) Buat(ctx context.Context, userID int64) (string, error) {
	// rand.Text() menghasilkan string acak 128 bit (26 karakter) dari crypto/rand.
	// Token harus tidak bisa ditebak; kalau bisa ditebak, orang lain bisa "menjadi" user ini.
	token := rand.Text()
	// Session berlaku 7 hari, dihitung oleh MySQL
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES (?, ?, NOW() + INTERVAL 7 DAY)`, token, userID)
	return token, err
}

// UserDariToken mencari user pemilik token yang BELUM kedaluwarsa, sekaligus ROLE-nya.
// Role dibaca ulang dari database di SETIAP request (bukan disimpan di cookie), sehingga
// kalau admin menurunkan role seseorang, perubahan langsung berlaku di request berikutnya
// tanpa menunggu user tersebut logout.
func (r *SessionRepo) UserDariToken(ctx context.Context, token string) (model.User, error) {
	var u model.User
	// JOIN sessions dengan users untuk langsung mendapat data user.
	// Syarat expires_at > NOW() membuat session kedaluwarsa otomatis tidak lolos.
	err := r.DB.QueryRowContext(ctx, `
		SELECT u.id, u.nama, u.email, u.role
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > NOW()`, token,
	).Scan(&u.ID, &u.Nama, &u.Email, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}
	return u, err
}

// Hapus menghapus session (dipakai saat logout), sehingga token lama tidak berlaku lagi
func (r *SessionRepo) Hapus(ctx context.Context, token string) error {
	_, err := r.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
	return err
}
