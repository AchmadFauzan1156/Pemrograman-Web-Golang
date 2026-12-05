// Package middleware berisi fungsi yang MEMBUNGKUS handler.
//
// Middleware dilewati request SEBELUM sampai ke handler (dan bisa juga melakukan sesuatu
// SESUDAH handler selesai):
//
//	request -> Logging -> mux -> handler
//
// Kalau ada pengecekan/aksi yang sama di banyak route (mencatat log, cek login, dsb.),
// itu tanda kode tersebut layak dijadikan middleware.
package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logging menerima handler berikutnya (next) dan mengembalikan handler baru.
// Bentuk func(http.Handler) http.Handler adalah bentuk standar middleware di Go.
func Logging(next http.Handler) http.Handler {
	// http.HandlerFunc mengubah fungsi biasa (w, r) menjadi tipe yang memenuhi http.Handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()  // SEBELUM handler: catat waktu mulai
		next.ServeHTTP(w, r) // teruskan request ke handler berikutnya
		// SESUDAH handler: catat method, path, dan lama proses
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(mulai))
	})
}
