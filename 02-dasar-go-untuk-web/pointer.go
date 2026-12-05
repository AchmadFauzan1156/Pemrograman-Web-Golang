package main

import "fmt"

// Pointer = variabel yang menyimpan ALAMAT memori dari variabel lain.
//   *T  -> tipe "pointer ke T"
//   &x  -> ambil alamat memori x
//   *p  -> dereference: baca/ubah nilai yang ditunjuk p
//
// Kenapa perlu pointer?
//   1. Supaya fungsi bisa mengubah variabel milik pemanggil
//   2. Supaya struct besar tidak di-copy setiap dikirim ke fungsi (lebih hemat)

// naikkanTanpaPointer menerima SALINAN nilai, jadi perubahan tidak terlihat di luar fungsi
func naikkanTanpaPointer(n int) {
	n = n + 10
}

// naikkanDenganPointer menerima alamat, jadi perubahan mengenai variabel aslinya
func naikkanDenganPointer(n *int) {
	*n = *n + 10
}

// gantiEmail menerima pointer ke struct; field diakses langsung dengan titik
// (Go otomatis melakukan dereference, tidak perlu menulis (*u).Email)
func gantiEmail(u *User, email string) {
	u.Email = email
}

func contohPointer() {
	x := 42
	p := &x         // p bertipe *int, berisi alamat x
	fmt.Println(p)  // mencetak alamat memori, misalnya 0xc000012345
	fmt.Println(*p) // 42, membaca nilai melalui pointer
	*p = 100        // mengubah nilai x melalui pointer
	fmt.Println(x)  // 100, x ikut berubah

	angka := 5
	naikkanTanpaPointer(angka)
	fmt.Println("tanpa pointer:", angka) // tetap 5

	naikkanDenganPointer(&angka)
	fmt.Println("dengan pointer:", angka) // menjadi 15

	u := User{Name: "Budi", Email: "lama@mail.com"}
	gantiEmail(&u, "baru@mail.com") // kirim alamat u
	fmt.Println(u.Email)            // baru@mail.com

	// Di web, pointer muncul di banyak tempat:
	//   r *http.Request -> request dikirim sebagai pointer agar tidak di-copy
	//   rows.Scan(&p.ID, &p.Name) -> Scan butuh alamat supaya bisa mengisi variabel kita
}
