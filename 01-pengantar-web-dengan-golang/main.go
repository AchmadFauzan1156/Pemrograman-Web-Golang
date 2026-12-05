// Program web paling sederhana di Go: satu file, satu handler, satu port.
//
// Cara menjalankan:
//   go run main.go        -> kompilasi sementara lalu langsung jalan (untuk development)
//   go build -o hello-web -> kompilasi jadi satu file binary (untuk production)
//
// Lalu buka http://localhost:8080 di browser. Hentikan server dengan Ctrl+C.
//
// Gambaran besar web programming:
//   Browser (client) --- HTTP request --->  Program Go (server)
//   Browser (client) <-- HTTP response ---  Program Go (server)
// Browser meminta sesuatu, server memproses lalu mengirim jawaban (HTML/teks/JSON),
// kemudian browser menampilkan (render) jawaban itu menjadi halaman.

// package main menandakan file ini bagian dari program yang bisa dieksekusi (bukan library)
package main

// import memanggil package lain yang dibutuhkan
import (
	"fmt"      // fmt untuk menulis teks (ke terminal maupun ke response)
	"net/http" // net/http adalah package standar Go untuk membuat web server (tanpa framework)
)

// func main adalah titik awal (entry point) program; dijalankan pertama kali saat program start
func main() {
	// HandleFunc memasang "handler" (fungsi penjawab) ke sebuah URL path.
	// Path "/" di sini menangkap semua alamat, karena belum ada route lain yang lebih spesifik.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// w (ResponseWriter) = tempat kita menulis jawaban untuk browser
		// r (*Request)       = berisi semua informasi permintaan dari browser

		// r.Method berisi HTTP method (GET, POST, ...), r.URL.Path berisi path yang diakses.
		// Dicetak ke terminal supaya terlihat ada request yang masuk.
		fmt.Println("Ada yang akses:", r.Method, r.URL.Path)

		// Fprint menulis teks ke w, teks ini yang akan dikirim sebagai body response ke browser
		fmt.Fprint(w, "Halo! Anda berhasil akses web server Go!")
	})

	// Handler kedua untuk melihat "isi" sebuah HTTP request.
	// Coba buka: http://localhost:8080/info?nama=budi&kelas=A
	// Path "/info" lebih spesifik daripada "/", jadi request ke /info masuk ke sini.
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		// Anatomi URL: scheme://host:port/path?query#fragment
		//   http://localhost:8080/info?nama=budi#atas
		//   scheme   = http (atau https bila terenkripsi SSL/TLS)
		//   host     = localhost
		//   port     = 8080 (default 80 untuk http, 443 untuk https)
		//   path     = /info
		//   query    = nama=budi (pasangan key=value setelah tanda ?)
		//   fragment = #atas (hanya dipakai browser, TIDAK dikirim ke server)

		// Header Content-Type memberi tahu browser format body yang dikirim (di sini teks biasa)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")

		// Method = kata kerja HTTP: GET (ambil), POST (kirim baru), PUT/PATCH (ubah), DELETE (hapus)
		fmt.Fprintln(w, "Method     :", r.Method)
		// Host = nama server yang dituju client
		fmt.Fprintln(w, "Host       :", r.Host)
		// Path = bagian URL setelah host, menentukan resource apa yang diminta
		fmt.Fprintln(w, "Path       :", r.URL.Path)
		// RawQuery = query string mentah setelah tanda ?
		fmt.Fprintln(w, "Query      :", r.URL.RawQuery)
		// Header = metadata tambahan dari client, misalnya User-Agent (identitas browser)
		fmt.Fprintln(w, "User-Agent :", r.Header.Get("User-Agent"))
		// Proto = versi protokol HTTP yang dipakai
		fmt.Fprintln(w, "Protokol   :", r.Proto)

		// Status code tidak ditulis manual, sehingga Go otomatis mengirim 200 OK.
		// Kelompok status code:
		//   2xx berhasil (200 OK, 201 Created)
		//   3xx redirect (301 Moved Permanently)
		//   4xx kesalahan client (400 Bad Request, 401 Unauthorized, 403 Forbidden, 404 Not Found)
		//   5xx kesalahan server (500 Internal Server Error, 503 Service Unavailable)
	})

	// Informasi di terminal bahwa server sudah siap
	fmt.Println("Server berjalan di http://localhost:8080")
	fmt.Println("Tekan Ctrl+C untuk menghentikan")

	// ListenAndServe menyalakan web server di port 8080.
	// Program Go sendiri yang menjadi web server, tidak butuh Apache/Nginx di depannya.
	// Fungsi ini "memblokir": program terus berjalan menunggu request sampai dihentikan.
	// Argumen nil artinya memakai router bawaan (DefaultServeMux) yang diisi oleh http.HandleFunc di atas.
	http.ListenAndServe(":8080", nil)
}
