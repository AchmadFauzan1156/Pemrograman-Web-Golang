package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"go-produk/internal/model"
	"go-produk/internal/service"
)

// ProdukForm adalah data untuk template form (dipakai bersama tambah & edit)
type ProdukForm struct {
	Judul  string
	Action string
	Produk model.Produk
	Error  string // pesan validasi dari service, ditampilkan di atas form
}

// ProdukHandler hanya butuh service (bukan repository, bukan db) dan renderer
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
	h.View.Tampil(w, "produk/list.html", daftar)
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
	h.View.Tampil(w, "produk/detail.html", p)
}

func (h *ProdukHandler) FormTambah(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "produk/form.html", ProdukForm{
		Judul:  "Form Tambah Data Produk",
		Action: "/produk",
	})
}

func (h *ProdukHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	p := produkDariForm(r)
	if _, err := h.Svc.Buat(r.Context(), p); err != nil {
		// Kalau kesalahan input, tampilkan form lagi dengan pesannya
		if tampilFormLagi(w, h.View, err, ProdukForm{Judul: "Form Tambah Data Produk", Action: "/produk", Produk: p}) {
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
	p, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		gagal(w, err)
		return
	}
	h.View.Tampil(w, "produk/form.html", ProdukForm{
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
	p := produkDariForm(r)
	p.ID = id // id dari URL, bukan dari form
	if err := h.Svc.Ubah(r.Context(), p); err != nil {
		if tampilFormLagi(w, h.View, err, ProdukForm{Judul: "Form Update Produk", Action: fmt.Sprintf("/produk/%d/edit", id), Produk: p}) {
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
	if err := h.Svc.Hapus(r.Context(), id); err != nil {
		gagal(w, err)
		return
	}
	http.Redirect(w, r, "/produk", http.StatusSeeOther)
}

// ===================== HELPER =====================

// produkDariForm: kode baca form yang sebelumnya ditulis dua kali (simpan & update)
// disatukan di sini. Hanya 4 field yang boleh diisi pengguna yang dibaca.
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

// idDariPath mengambil {id} dari URL; kalau bukan angka langsung membalas 400
func idDariPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// tampilFormLagi: kalau err adalah ValidasiError, render form lagi (status 400) dan
// kembalikan true. Kalau bukan, kembalikan false agar pemanggil menangani dengan gagal().
func tampilFormLagi(w http.ResponseWriter, view *Renderer, err error, f ProdukForm) bool {
	var ve *service.ValidasiError
	if !errors.As(err, &ve) {
		return false
	}
	f.Error = ve.Pesan
	w.WriteHeader(http.StatusBadRequest)
	view.Tampil(w, "produk/form.html", f)
	return true
}

// gagal menerjemahkan error dari service menjadi status HTTP.
//
//	errors.As -> cek apakah err bertipe tertentu (di sini *ValidasiError), lalu ambil nilainya
//	errors.Is -> cek apakah err SAMA dengan error tertentu (di sini model.ErrNotFound)
//
// Keduanya tetap bekerja walaupun error sudah dibungkus dengan fmt.Errorf("...: %w", err).
func gagal(w http.ResponseWriter, err error) {
	var ve *service.ValidasiError
	switch {
	case errors.As(err, &ve):
		http.Error(w, ve.Pesan, http.StatusBadRequest)
	case errors.Is(err, model.ErrNotFound):
		http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
	default:
		// detail error hanya di log server, pengguna mendapat pesan umum
		log.Printf("error: %v", err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
	}
}
