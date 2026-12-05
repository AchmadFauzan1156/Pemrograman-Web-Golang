package handler

import (
	"net/http"

	"go-produk/internal/middleware"
)

// HalamanHandler melayani halaman sederhana
type HalamanHandler struct {
	View *Renderer
}

// Home menampilkan nama user yang sedang login.
// User diambil dari context yang sudah diisi middleware RequireLogin.
func (h *HalamanHandler) Home(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	h.View.Tampil(w, r, "home.html", u)
}

func (h *HalamanHandler) Profil(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserDari(r.Context())
	h.View.Tampil(w, r, "profil.html", u)
}
