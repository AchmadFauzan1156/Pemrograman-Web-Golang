package main // satu folder = satu package, jadi file ini juga package main

import "fmt"

// Variabel di level package (di luar fungsi) WAJIB memakai var, tidak boleh :=
var namaAplikasi = "Belajar Go" // tipe otomatis menjadi string

func contohVariabel() {
	// ---- Cara 1: var -> deklarasi eksplisit, boleh tanpa nilai awal ----
	var nama string        // belum diisi, otomatis berisi zero value "" (string kosong)
	var umur int           // zero value int adalah 0
	var alamat = "Jakarta" // tipe ditebak dari nilainya (string)

	// ---- Cara 2: := -> short variable declaration, hanya boleh di dalam fungsi ----
	kota := "Semarang" // tipe otomatis string
	tahun := 2026      // tipe otomatis int

	// Mengubah isi variabel yang SUDAH ada memakai =, bukan :=
	nama = "Budi"
	umur = 21

	// Aturan := : minimal satu variabel di sisi kiri harus baru.
	// kota := "Solo"  -> ERROR, karena kota sudah dideklarasikan sebelumnya
	kota, provinsi := "Solo", "Jawa Tengah" // boleh, karena provinsi adalah variabel baru

	fmt.Println(namaAplikasi, nama, umur, alamat, kota, provinsi, tahun)

	// ---- Tipe data dasar ----
	var teks string = "Halo"     // string: teks, ditulis dengan kutip ganda
	var bulat int = 42           // int: bilangan bulat
	var desimal float64 = 3.14   // float64: bilangan desimal
	var benar bool = true        // bool: true/false
	var besar int64 = 9000000000 // int64: int dengan ukuran pasti 64 bit (dipakai untuk id BIGINT database)
	var b byte = 'A'             // byte: alias uint8, satu byte data
	var r rune = 'é'             // rune: alias int32, satu karakter Unicode (kutip tunggal)

	// %v mencetak nilai apa adanya, %T mencetak tipe datanya
	fmt.Printf("%v (%T)\n", teks, teks)
	fmt.Printf("%v (%T)\n", bulat, bulat)
	fmt.Printf("%v (%T)\n", desimal, desimal)
	fmt.Printf("%v (%T)\n", benar, benar)
	fmt.Printf("%v (%T)\n", besar, besar)
	fmt.Printf("%v (%T)\n", b, b)
	fmt.Printf("%c (%T)\n", r, r) // %c mencetak rune sebagai karakter

	// Kutip tunggal = rune, kutip ganda = string, angka = int
	var x = 'A' // rune (int32), nilainya 65
	var y = "A" // string
	var z = 65  // int
	fmt.Printf("%T %T %T\n", x, y, z)

	// ---- Zero value: nilai default saat variabel tidak diberi nilai ----
	var s string      // ""
	var i int         // 0
	var f float64     // 0
	var ok bool       // false
	var p *int        // nil (pointer kosong)
	var sl []string   // nil (slice kosong)
	var m map[int]int // nil (map kosong)
	fmt.Printf("%q %d %v %v %v %v %v\n", s, i, f, ok, p, sl, m)
}
