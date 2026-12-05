package main

import (
	"errors" // untuk membuat nilai error sendiri
	"fmt"
)

// Bentuk umum fungsi:
//   func namaFungsi(param1 tipe1, param2 tipe2) tipeReturn { ... }
// Tipe ditulis SETELAH nama parameter (kebalikan dari C/C++/Java).

// sapa menerima satu string dan mengembalikan satu string
func sapa(nama string) string {
	return "Halo, " + nama + "!" // operator + menyambung string
}

// tambah: dua parameter bertipe sama boleh disingkat (a, b int)
func tambah(a, b int) int {
	return a + b
}

// bagi mengembalikan DUA nilai: hasil dan error.
// Pola (hasil, error) adalah pola paling umum di Go, terutama di kode web & database.
func bagi(a, b int) (int, error) {
	if b == 0 {
		// errors.New membuat error berisi pesan; hasil diisi 0 karena tidak terpakai
		return 0, errors.New("pembagi tidak boleh nol")
	}
	return a / b, nil // nil artinya "tidak ada error"
}

func contohFungsi() {
	hasil := sapa("Budi") // memanggil fungsi, nilai return disimpan ke variabel
	fmt.Println(hasil)

	fmt.Println("3 + 4 =", tambah(3, 4))

	// Menerima dua nilai return sekaligus
	h, err := bagi(10, 2)
	if err != nil { // selalu cek error dulu sebelum memakai hasilnya
		fmt.Println("error:", err)
	} else {
		fmt.Println("10 / 2 =", h)
	}

	// Kasus error: pembagi 0
	_, err = bagi(10, 0) // _ (blank identifier) membuang nilai yang tidak dipakai
	if err != nil {
		fmt.Println("error:", err)
	}

	// Fungsi juga bisa disimpan di variabel (anonymous function).
	// Pola ini dipakai saat mendaftarkan handler web: http.HandleFunc("/", func(w, r) {...})
	kali := func(a, b int) int {
		return a * b
	}
	fmt.Println("3 x 4 =", kali(3, 4))
}
