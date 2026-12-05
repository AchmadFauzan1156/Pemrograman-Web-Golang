package handler

import (
	"errors"
	"net/http"

	"go-produk/internal/model"
	"go-produk/internal/service"
)

// AuthForm adalah data untuk template login/register: isian sebelumnya + pesan error.
// Password TIDAK pernah dikirim balik ke form.
type AuthForm struct {
	Nama  string
	Email string
	Error string
}

type AuthHandler struct {
	Svc          *service.AuthService
	View         *Renderer
	CookieSecure bool // true di production (HTTPS)
}

func (h *AuthHandler) FormRegister(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, r, "auth/register.html", AuthForm{})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	f := AuthForm{Nama: r.PostFormValue("nama"), Email: r.PostFormValue("email")}
	err := h.Svc.Register(r.Context(), f.Nama, f.Email, r.PostFormValue("password"))

	var ve *service.ValidasiError
	switch {
	case err == nil:
		// Berhasil daftar -> arahkan ke halaman login
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	case errors.As(err, &ve):
		f.Error = ve.Pesan
	case errors.Is(err, model.ErrEmailTerpakai):
		f.Error = "Email sudah terdaftar"
	default:
		gagal(w, err) // error lain -> 500 (fungsi gagal ada di handler/produk.go)
		return
	}
	// Gagal validasi: form tampil lagi, isian nama & email tetap ada
	w.WriteHeader(http.StatusBadRequest)
	h.View.Tampil(w, r, "auth/register.html", f)
}

func (h *AuthHandler) FormLogin(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, r, "auth/login.html", AuthForm{})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.PostFormValue("email")
	token, err := h.Svc.Login(r.Context(), email, r.PostFormValue("password"))
	if errors.Is(err, model.ErrLoginGagal) {
		// 401 Unauthorized = belum berhasil membuktikan identitas
		w.WriteHeader(http.StatusUnauthorized)
		h.View.Tampil(w, r, "auth/login.html", AuthForm{Email: email, Error: "Email atau password salah"})
		return
	}
	if err != nil {
		gagal(w, err)
		return
	}

	// Kirim token ke browser lewat cookie. Browser akan menyertakan cookie ini
	// di SETIAP request berikutnya ke situs yang sama.
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",              // berlaku untuk semua path di situs ini
		MaxAge:   7 * 24 * 60 * 60, // umur cookie 7 hari (dalam detik), sama dengan session di DB
		HttpOnly: true,             // tidak bisa dibaca JavaScript -> token aman dari pencurian lewat XSS
		Secure:   h.CookieSecure,   // true: cookie hanya dikirim lewat HTTPS
		// SameSite=Lax: cookie TIDAK ikut terkirim pada POST yang berasal dari situs lain,
		// sehingga mengurangi risiko CSRF (situs jahat mengirim form atas nama user)
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout: hapus session di SERVER dan hapus cookie di BROWSER
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// r.Cookie membaca cookie bernama "session" yang dikirim browser
	if c, err := r.Cookie("session"); err == nil {
		h.Svc.Logout(r.Context(), c.Value) // token dihapus dari tabel sessions
	}
	// MaxAge -1 menyuruh browser menghapus cookie tersebut
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
