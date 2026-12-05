package handler

import "net/http"

// HalamanHandler melayani halaman statis sederhana.
// Renderer dititipkan sebagai field (dependency lewat struct), bukan variabel global.
type HalamanHandler struct {
	View *Renderer
}

// Home adalah METHOD dari *HalamanHandler dengan bentuk handler biasa (w, r),
// sehingga bisa didaftarkan langsung: mux.HandleFunc("GET /{$}", halaman.Home)
func (h *HalamanHandler) Home(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "home.html", nil)
}

func (h *HalamanHandler) Profil(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "profil.html", nil)
}
