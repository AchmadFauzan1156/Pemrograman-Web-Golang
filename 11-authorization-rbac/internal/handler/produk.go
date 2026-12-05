package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"go-produk/internal/middleware"
	"go-produk/internal/model"
	"go-produk/internal/service"
)

type ProdukForm struct {
	Judul  string
	Action string
	Produk model.Produk
	Error  string
}

// ProdukHandler TIDAK memutuskan boleh/tidak. Tugasnya hanya:
// ambil user dari context -> panggil service -> terjemahkan error menjadi status HTTP.
type ProdukHandler struct {
	Svc  *service.ProdukService
	View *Renderer
}

func (h *ProdukHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	daftar, err := h.Svc.Daftar(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, r, "produk/list.html", daftar)
}

func (h *ProdukHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, r, "produk/detail.html", p)
}

func (h *ProdukHandler) FormTambah(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, r, "produk/form.html", ProdukForm{
		Judul:  "Form Tambah Data Produk",
		Action: "/produk",
	})
}

func (h *ProdukHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	// Identitas user diambil dari context (hasil session di server), bukan dari form/URL
	u, _ := middleware.UserDari(r.Context())
	p := produkDariForm(r)
	if _, err := h.Svc.Buat(r.Context(), u, p); err != nil {
		if tampilFormLagi(w, r, h.View, err, ProdukForm{Judul: "Form Tambah Data Produk", Action: "/produk", Produk: p}) {
			return
		}
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/produk", http.StatusSeeOther)
}

func (h *ProdukHandler) FormEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	// Form edit (GET) juga dicek haknya, bukan hanya saat submit (POST)
	u, _ := middleware.UserDari(r.Context())
	p, err := h.Svc.UntukDiubah(r.Context(), u, id)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, r, "produk/form.html", ProdukForm{
		Judul:  "Form Update Produk",
		Action: fmt.Sprintf("/produk/%d/edit", id),
		Produk: p,
	})
}

func (h *ProdukHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	u, _ := middleware.UserDari(r.Context())
	p := produkDariForm(r)
	p.ID = id
	if err := h.Svc.Ubah(r.Context(), u, p); err != nil {
		if tampilFormLagi(w, r, h.View, err, ProdukForm{Judul: "Form Update Produk", Action: fmt.Sprintf("/produk/%d/edit", id), Produk: p}) {
			return
		}
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/produk", http.StatusSeeOther)
}

func (h *ProdukHandler) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(w, r)
	if !ok {
		return
	}
	u, _ := middleware.UserDari(r.Context())
	if err := h.Svc.Hapus(r.Context(), u, id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/produk", http.StatusSeeOther)
}

// ===================== HELPER =====================

// produkDariForm hanya membaca 4 field yang BOLEH diubah pengguna.
// Ini mencegah MASS ASSIGNMENT: walaupun penyerang menambahkan field user_id=1 atau
// role=admin ke form, field itu tidak pernah dibaca sehingga tidak ikut tersimpan.
func produkDariForm(r *http.Request) model.Produk {
	price, _ := strconv.Atoi(r.PostFormValue("price"))
	stok, _ := strconv.Atoi(r.PostFormValue("stok"))
	return model.Produk{
		Name:  r.PostFormValue("name"),
		Price: price,
		Stok:  stok,
		Ket:   r.PostFormValue("keterangan"),
	}
}

func idDariPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func tampilFormLagi(w http.ResponseWriter, r *http.Request, view *Renderer, err error, f ProdukForm) bool {
	var ve *service.ValidasiError
	if !errors.As(err, &ve) {
		return false
	}
	f.Error = ve.Pesan
	w.WriteHeader(http.StatusBadRequest)
	view.Tampil(w, r, "produk/form.html", f)
	return true
}

// gagal menerjemahkan error dari service menjadi status HTTP
func gagal(w http.ResponseWriter, err error) {
	var ve *service.ValidasiError
	switch {
	case errors.As(err, &ve):
		http.Error(w, ve.Pesan, http.StatusBadRequest)
	case errors.Is(err, model.ErrForbidden):
		// sudah login, tapi tidak berhak -> 403
		http.Error(w, "Akses ditolak", http.StatusForbidden)
	case errors.Is(err, model.ErrNotFound):
		http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
	default:
		log.Printf("error: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
	}
}
