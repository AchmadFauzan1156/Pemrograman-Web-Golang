package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"go-produk/internal/model"
	"go-produk/internal/service"
)

// ctxKey adalah tipe KHUSUS untuk key context.
// Kalau key memakai string biasa (misal "user"), bisa bentrok dengan package lain yang
// kebetulan memakai string sama. Tipe sendiri dijamin unik.
type ctxKey struct{}

// Auth menyimpan dependency yang dibutuhkan middleware
type Auth struct {
	Svc *service.AuthService
}

// RequireLogin memastikan request berasal dari user yang sudah login.
// Kalau belum, user diarahkan ke /login dan handler tujuan TIDAK dijalankan.
func (a *Auth) RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil cookie session; kalau tidak ada berarti belum login
		c, err := r.Cookie("session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// 2. Cocokkan token dengan tabel sessions
		u, err := a.Svc.UserDariToken(r.Context(), c.Value)
		if errors.Is(err, model.ErrNotFound) { // token palsu atau sudah kedaluwarsa
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err != nil {
			log.Printf("cek session: %v", err)
			http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
			return
		}

		// 3. User yang login "dititipkan" ke context request.
		// context.WithValue membuat context BARU berisi pasangan key -> value,
		// r.WithContext membuat salinan request yang membawa context baru tersebut.
		// Handler setelahnya bisa mengambil user lewat UserDari(r.Context()).
		ctx := context.WithValue(r.Context(), ctxKey{}, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserDari mengambil user yang sedang login dari context.
// ok=false kalau tidak ada (request tidak melewati RequireLogin).
func UserDari(ctx context.Context) (model.User, bool) {
	// .(model.User) adalah type assertion: memastikan nilai bertipe model.User
	u, ok := ctx.Value(ctxKey{}).(model.User)
	return u, ok
}

// RequireRole dipasang SETELAH RequireLogin: user di context sudah terisi.
//
// Bentuknya fungsi yang MENGEMBALIKAN middleware, supaya role-nya bisa dipilih:
//
//	khususAdmin := RequireRole(model.RoleAdmin)
//	privat.Handle("GET /admin/users", khususAdmin(handlerAdmin))
//
// Tidak butuh query tambahan: role sudah ikut terbaca saat RequireLogin mengecek session.
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserDari(r.Context())
			if !ok { // belum login -> ke halaman login
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			// Allow-list: hanya role yang SAMA PERSIS yang lolos
			if u.Role != role {
				http.Error(w, "Akses ditolak", http.StatusForbidden) // 403
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
