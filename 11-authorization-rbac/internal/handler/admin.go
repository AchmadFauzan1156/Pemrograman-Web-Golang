package handler

import (
	"net/http"

	"go-produk/internal/service"
)

// AdminHandler melayani halaman khusus admin.
// Handler ini TIDAK mengecek role sendiri: route-nya sudah dibungkus
// middleware RequireRole(model.RoleAdmin) di main.go.
type AdminHandler struct {
	Svc  *service.AuthService
	View *Renderer
}

func (h *AdminHandler) Users(w http.ResponseWriter, r *http.Request) {
	users, err := h.Svc.DaftarUser(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, r, "admin/users.html", users)
}
