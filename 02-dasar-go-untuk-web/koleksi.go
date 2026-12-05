package main

import "fmt"

// struct = kumpulan field dengan tipe berbeda, seperti "cetakan" data.
// Di aplikasi web, data dari request, response, dan database hampir selalu dibungkus struct.
// Nama field diawali huruf besar (exported) supaya bisa diakses package lain
// (misalnya package html/template atau database/sql).
type User struct {
	ID    int
	Name  string
	Email string
}

func contohStruct() {
	// Cara 1: deklarasi kosong (semua field berisi zero value), lalu diisi satu per satu
	var u1 User
	u1.Name = "Andi"
	u1.Email = "andi@mail.com"

	// Cara 2: struct literal dengan nama field (cara yang dianjurkan, jelas dan aman)
	u2 := User{
		ID:    1,
		Name:  "Budi",
		Email: "budi@mail.com", // koma di baris terakhir wajib kalau } ada di baris baru
	}

	// Cara 3: positional, urutan harus sama persis dengan urutan field (rawan salah)
	u3 := User{2, "Citra", "citra@mail.com"}

	// Mengakses dan mengubah field memakai titik
	fmt.Println(u2.Name)
	u2.Email = "budi@baru.com"

	// %+v mencetak struct lengkap dengan nama field-nya
	fmt.Printf("%+v\n%+v\n%+v\n", u1, u2, u3)
}

func contohSlice() {
	// slice = daftar yang ukurannya bisa bertambah (array dinamis).
	// Data list di Go (misalnya hasil query banyak baris) biasanya disimpan sebagai slice.

	// Membuat slice dari literal
	buah := []string{"apel", "jeruk", "mangga"}

	// Membuat slice dengan make: panjang awal 0, kapasitas 5 (ruang yang sudah disiapkan)
	angka := make([]int, 0, 5)
	angka = append(angka, 10, 20) // append menambah elemen di akhir, hasilnya WAJIB disimpan lagi

	// Mengambil sebagian slice: [awal:akhir], indeks akhir tidak ikut
	duaBuah := buah[0:2] // ["apel", "jeruk"]

	buah = append(buah, "anggur")              // tambah elemen di akhir
	fmt.Println(buah, len(buah))               // len = jumlah elemen
	fmt.Println(angka, len(angka), cap(angka)) // cap = kapasitas
	fmt.Println(duaBuah)

	// Iterasi dengan range; pakai _ kalau index tidak diperlukan
	for _, item := range buah {
		fmt.Println("-", item)
	}

	// Slice berisi struct, bentuk yang paling sering muncul di web (daftar produk, daftar user)
	users := []User{
		{ID: 1, Name: "Budi"},
		{ID: 2, Name: "Citra"},
	}
	for i, u := range users {
		fmt.Printf("%d: %s\n", i, u.Name)
	}

	// Array (ukuran tetap) jarang dipakai langsung, ukurannya bagian dari tipe
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Println(arr)
}

func contohMap() {
	// map = pasangan key-value (seperti dictionary). Cocok untuk lookup cepat, cache, konfigurasi.
	harga := map[string]int{
		"apel":  5000,
		"jeruk": 3000,
	}

	// Membuat map kosong dengan make (map nil tidak bisa diisi, harus di-make dulu)
	cache := make(map[int]string)
	cache[1] = "Budi"

	harga["mangga"] = 7000 // tambah key baru atau update key yang sudah ada
	delete(harga, "jeruk") // hapus key
	nilai := harga["apel"] // baca nilai; kalau key tidak ada, hasilnya zero value (0)
	fmt.Println(nilai, len(harga), cache)

	// Pola "value, ok": cara aman membedakan "tidak ada" dengan "nilainya 0"
	h, ada := harga["durian"]
	if !ada {
		fmt.Println("durian tidak ada di map, h =", h)
	}

	// Iterasi map: urutan selalu acak, jangan bergantung pada urutan
	for key, val := range harga {
		fmt.Printf("%s: %d\n", key, val)
	}
}
