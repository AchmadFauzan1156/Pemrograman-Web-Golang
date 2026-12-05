package main

import (
	"fmt"
	"html" // EscapeString: mengamankan teks dari user sebelum dimasukkan ke HTML
	"net/http"
	"strconv" // konversi string <-> angka
	"strings" // TrimSpace, Join, dll.
)

// formCari adalah halaman HTML berisi form dengan method GET.
// Tiga atribut penting form:
//
//	action -> path tujuan saat form dikirim (kosong = path halaman ini)
//	method -> GET atau POST (default GET)
//	name   -> nama tiap input, menjadi KEY yang dibaca server. Input tanpa name tidak ikut terkirim.
//
// Atribut required / type="number" / min adalah validasi di browser: bagus untuk kenyamanan
// pengguna, tapi TIDAK cukup untuk keamanan karena request bisa dikirim tanpa lewat form.
const formCari = `<!DOCTYPE html>
<html lang="id">
<head><meta charset="utf-8"><title>Pencarian</title></head>
<body>
	<h1>Pencarian</h1>
	<form action="/cari/hasil" method="GET">
		<p><label>Kata kunci <input type="text" name="q" placeholder="Kata kunci..." required></label></p>
		<p><label>Halaman <input type="number" name="hal" value="1" min="1"></label></p>
		<p>
			Tag:
			<label><input type="checkbox" name="tag" value="web"> web</label>
			<label><input type="checkbox" name="tag" value="go"> go</label>
			<label><input type="checkbox" name="tag" value="database"> database</label>
		</p>
		<button type="submit">Cari</button>
	</form>
	<p><a href="/">&larr; ke Buku Tamu</a></p>
</body>
</html>`

func formCariHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, formCari)
}

// hasilCariHandler membaca query string, contoh URL yang disusun browser:
//
//	/cari/hasil?q=golang+web&hal=2&tag=web&tag=go
//
// Spasi di URL dikodekan menjadi + atau %20, dan otomatis di-decode kembali jadi spasi.
func hasilCariHandler(w http.ResponseWriter, r *http.Request) {
	// r.URL.Query() menghasilkan url.Values, yaitu map[string][]string:
	// satu key bisa punya BANYAK nilai (contohnya checkbox tag)
	q := r.URL.Query()

	// Get mengembalikan nilai PERTAMA dari key, atau "" kalau tidak ada.
	// TrimSpace membuang spasi di awal/akhir supaya input "   " dianggap kosong.
	kata := strings.TrimSpace(q.Get("q"))
	if kata == "" {
		// Input wajib tidak ada -> kembalikan ke form
		http.Redirect(w, r, "/cari", http.StatusSeeOther)
		return
	}

	// Semua input dari HTTP selalu bertipe STRING. Untuk angka harus dikonversi.
	// strconv.Atoi mengubah string ke int dan mengembalikan error bila bukan angka.
	hal, err := strconv.Atoi(q.Get("hal"))
	if err != nil || hal < 1 {
		hal = 1 // input salah/tidak dikirim -> pakai nilai default, jangan sampai error
	}

	// q["tag"] mengambil SEMUA nilai dengan key tag, bertipe []string
	tags := q["tag"]

	// Has membedakan "tidak dikirim sama sekali" dengan "dikirim tapi kosong"
	adaHal := q.Has("hal")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "<h1>Hasil Pencarian</h1>")
	// Setiap nilai dari user yang ditampilkan di HTML WAJIB di-escape (lihat tamu.go)
	fmt.Fprintf(w, "<p>Mencari: <b>%s</b></p>", html.EscapeString(kata))
	fmt.Fprintf(w, "<p>Halaman: %d (parameter hal dikirim: %v)</p>", hal, adaHal)
	fmt.Fprintf(w, "<p>Tag: %s</p>", html.EscapeString(strings.Join(tags, ", ")))
	fmt.Fprint(w, `<p><a href="/cari">&larr; cari lagi</a></p>`)
}
