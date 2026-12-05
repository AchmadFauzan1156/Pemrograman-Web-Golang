// Package handler mengurus HTTP: baca request, panggil service, tulis response.
package handler

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"go-produk/internal/middleware"
	"go-produk/internal/model"
)

// rupiah memformat angka jadi "Rp39.000.000"
func rupiah(n int) string {
	s := strconv.Itoa(n)
	hasil := ""
	for i, c := range s {
		// sisipkan titik tiap 3 digit dari kanan, kecuali setelah tanda minus
		if i > 0 && (len(s)-i)%3 == 0 && s[i-1] != '-' {
			hasil += "."
		}
		hasil += string(c)
	}
	return "Rp" + hasil
}

func addOne(n int) int {
	return n + 1
}

// Template perlu tahu SIAPA yang login (nama di header, menu admin, tombol Edit/Hapus).
// Caranya: fungsi template "user" yang mengembalikan user yang sedang login.
// Saat parsing, fungsi ini harus sudah TERDAFTAR, jadi diisi versi "kosong" dulu;
// isinya diganti per request di Tampil.
var funcs = template.FuncMap{
	"rupiah":  rupiah,
	"add_one": addOne,
	"user":    func() model.User { return model.User{} }, // diganti per request di Tampil
}

type Renderer struct {
	tpl map[string]*template.Template
}

func NewRenderer() *Renderer {
	halaman := []string{"home.html", "profil.html", "produk/list.html", "produk/form.html", "produk/detail.html",
		"auth/login.html", "auth/register.html",
		"admin/users.html"} // halaman khusus admin

	rd := &Renderer{tpl: make(map[string]*template.Template)}
	for _, file := range halaman {
		rd.tpl[file] = template.Must(template.New("layout").Funcs(funcs).ParseFiles(
			"templates/layout.html",
			"templates/header.html",
			"templates/sidebar.html",
			"templates/footer.html",
			"templates/"+file,
		))
	}
	return rd
}

// Tampil sekarang butuh r untuk mengambil user dari context.
// Di template, fungsi "user" berisi user yang sedang login (kosong kalau belum login).
func (rd *Renderer) Tampil(w http.ResponseWriter, r *http.Request, file string, data any) {
	u, _ := middleware.UserDari(r.Context())

	// Clone: setiap request mendapat SALINAN template sendiri.
	// Kalau fungsi "user" diganti langsung di template bersama, dua request yang berjalan
	// bersamaan bisa saling menimpa -> user A melihat nama user B.
	tpl := template.Must(rd.tpl[file].Clone())
	tpl.Funcs(template.FuncMap{"user": func() model.User { return u }})

	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render %s: %v", file, err)
		http.Error(w, "Terjadi kesalahan pada server", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}
