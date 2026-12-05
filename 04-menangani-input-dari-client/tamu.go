package main

import (
	"fmt"
	"html" // EscapeString untuk mencegah XSS
	"net/http"
	"net/mail"     // ParseAddress untuk validasi format email
	"slices"       // Clone untuk menyalin slice
	"strings"      // TrimSpace dan Builder
	"sync"         // Mutex untuk mengamankan data bersama
	"time"         // waktu tamu mengisi
	"unicode/utf8" // RuneCountInString untuk menghitung KARAKTER, bukan byte
)

// Tamu adalah satu entri buku tamu
type Tamu struct {
	Nama  string
	Email string
	Pesan string
	Waktu time.Time
}

// Data disimpan di slice global (belum memakai database).
// Setiap request dilayani oleh goroutine sendiri, jadi dua request bisa berjalan BERSAMAAN.
// Kalau dua goroutine meng-append ke slice yang sama pada saat yang sama -> data race
// (data bisa hilang/rusak). sync.Mutex memastikan hanya satu goroutine yang masuk, yang lain antre.
var (
	mu         sync.Mutex
	daftarTamu []Tamu
)

// validasiTamu memeriksa SEMUA field lalu mengumpulkan pesan error per field.
// Lebih baik daripada berhenti di error pertama, karena pengguna bisa memperbaiki
// semua kesalahan sekaligus. Key map = nama field, value = pesan error.
func validasiTamu(nama, email, pesan string) map[string]string {
	errs := map[string]string{}

	// 1. Kosong: field wajib harus ada isinya
	// 2. Panjang: hitung karakter dengan utf8.RuneCountInString, BUKAN len().
	//    len() menghitung byte: len("Müller") = 7 padahal hurufnya 6.
	if nama == "" {
		errs["nama"] = "Nama wajib diisi"
	} else if utf8.RuneCountInString(nama) > 50 {
		errs["nama"] = "Nama maksimal 50 karakter"
	}

	// 3. Format: email boleh kosong, tapi kalau diisi harus valid
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			errs["email"] = "Format email tidak valid"
		}
	}

	if utf8.RuneCountInString(pesan) < 5 {
		errs["pesan"] = "Pesan minimal 5 karakter"
	} else if utf8.RuneCountInString(pesan) > 500 {
		errs["pesan"] = "Pesan maksimal 500 karakter"
	}

	return errs // map kosong berarti lolos validasi
}

// halamanHTML berisi placeholder %s yang diisi dengan fmt.Fprintf.
// Urutan: nilai nama, error nama, nilai email, error email, nilai pesan, error pesan, daftar tamu.
const halamanHTML = `<!DOCTYPE html>
<html lang="id">
<head><meta charset="utf-8"><title>Buku Tamu</title>
<style>small{color:#c0392b} body{font-family:sans-serif;max-width:640px;margin:24px auto}</style>
</head>
<body>
	<h1>Buku Tamu</h1>
	<form method="POST" action="/">
		<p>Nama:<br><input name="nama" value="%s"> <small>%s</small></p>
		<p>Email (opsional):<br><input name="email" value="%s"> <small>%s</small></p>
		<p>Pesan:<br><textarea name="pesan" rows="3" cols="40">%s</textarea> <small>%s</small></p>
		<button type="submit">Kirim</button>
	</form>
	<p><a href="/cari">Ke halaman pencarian &rarr;</a></p>
	<hr>
%s
</body>
</html>`

// daftarHTML menyusun daftar tamu menjadi potongan HTML
func daftarHTML(tamu []Tamu) string {
	if len(tamu) == 0 {
		return "<p>Belum ada tamu.</p>"
	}
	// strings.Builder: cara efisien menyambung banyak string
	var b strings.Builder
	for i := len(tamu) - 1; i >= 0; i-- { // loop mundur: tamu terbaru tampil paling atas
		t := tamu[i]
		// Nama dan pesan berasal dari user -> WAJIB di-escape.
		// Tanpa escape, isian <script>alert('x')</script> akan DIJALANKAN browser.
		// Ini disebut XSS (Cross-Site Scripting): penyerang bisa mencuri cookie/session user lain.
		// html.EscapeString mengubah < > & ' " menjadi entitas HTML (&lt; &gt; ...),
		// sehingga tampil sebagai teks biasa dan tidak dieksekusi.
		fmt.Fprintf(&b, "<p><strong>%s</strong> <small>%s</small><br>%s</p>\n",
			html.EscapeString(t.Nama),
			t.Waktu.Format("02 Jan 15:04"),
			html.EscapeString(t.Pesan))
	}
	return b.String()
}

// renderHalaman menampilkan form (beserta isian sebelumnya dan pesan error) dan daftar tamu
func renderHalaman(w http.ResponseWriter, status int, nama, email, pesan string, errs map[string]string) {
	// Salin data selagi memegang kunci, lalu LEPAS kunci sebelum menulis response.
	// Kunci dipegang sesingkat mungkin supaya request lain tidak lama mengantre.
	mu.Lock()
	tamu := slices.Clone(daftarTamu)
	mu.Unlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	// errs boleh nil; membaca map nil aman dan menghasilkan "" (tidak panic)
	fmt.Fprintf(w, halamanHTML,
		html.EscapeString(nama), errs["nama"], // isian lama juga di-escape (masuk ke atribut value="...")
		html.EscapeString(email), errs["email"],
		html.EscapeString(pesan), errs["pesan"],
		daftarHTML(tamu))
}

// formTamuHandler: GET / -> tampilkan form kosong
func formTamuHandler(w http.ResponseWriter, r *http.Request) {
	renderHalaman(w, http.StatusOK, "", "", "", nil)
}

// simpanTamuHandler: POST / -> baca body form, validasi, simpan
//
// Perbedaan GET dan POST:
//
//	GET  -> data di URL (query string), terlihat di address bar, bisa di-bookmark,
//	        aman di-refresh. Cocok untuk pencarian/filter.
//	POST -> data di BODY request, tidak terlihat di URL, refresh membuat browser bertanya
//	        "kirim ulang?". Cocok untuk mengirim/mengubah data.
//
// Body form dikirim dengan Content-Type: application/x-www-form-urlencoded,
// formatnya sama dengan query string (nama=Andi&pesan=Halo) hanya letaknya di body.
func simpanTamuHandler(w http.ResponseWriter, r *http.Request) {
	// Batasi ukuran body maksimal 64 KB, supaya orang tidak bisa mengirim data raksasa.
	// 64<<10 = 64 * 1024 byte.
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	// ParseForm membaca body SEKALI lalu menyimpan hasilnya di:
	//   r.PostForm -> hanya dari body
	//   r.Form     -> body digabung query string
	if err := r.ParseForm(); err != nil {
		http.Error(w, "form tidak valid", http.StatusBadRequest)
		return
	}

	// PostFormValue: ambil satu nilai HANYA dari body.
	// FormValue juga ada, tapi ikut mencari di query string sehingga field bisa
	// "disusupkan" lewat URL (misal POST /?role=admin). Untuk data form, pakai PostFormValue.
	// Untuk checkbox (banyak nilai) gunakan r.PostForm["nama_field"] yang mengembalikan []string.
	nama := strings.TrimSpace(r.PostFormValue("nama"))
	email := strings.TrimSpace(r.PostFormValue("email"))
	pesan := strings.TrimSpace(r.PostFormValue("pesan"))

	// Validasi di SERVER wajib dilakukan, walaupun di HTML sudah ada required/maxlength
	if errs := validasiTamu(nama, email, pesan); len(errs) > 0 {
		// Gagal validasi -> tampilkan form LAGI dengan isian sebelumnya + pesan error.
		// 422 Unprocessable Entity: request terbaca, tapi isinya tidak memenuhi aturan.
		renderHalaman(w, http.StatusUnprocessableEntity, nama, email, pesan, errs)
		return
	}

	// Lolos validasi -> simpan dengan mengunci mutex
	mu.Lock()
	daftarTamu = append(daftarTamu, Tamu{Nama: nama, Email: email, Pesan: pesan, Waktu: time.Now()})
	mu.Unlock()

	// Pola Post/Redirect/Get (PRG):
	//   POST /  -> 303 See Other, Location: /
	//   GET  /  -> 200, halaman berisi data terbaru
	// Kalau sukses langsung me-render halaman, menekan refresh akan mengirim ulang POST
	// (data dobel). Dengan redirect, refresh hanya mengulang GET yang aman.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
