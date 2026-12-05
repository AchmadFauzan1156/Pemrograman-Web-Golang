package main

import "fmt"

func contohPercabangan() {
	umur := 20

	// if di Go: kondisi TANPA tanda kurung ( ), dan kurung kurawal { } wajib walau satu baris
	if umur < 17 {
		fmt.Println("Belum boleh")
	} else if umur < 21 {
		fmt.Println("Boleh dengan izin")
	} else {
		fmt.Println("Boleh")
	}

	// if dengan statement pendek: variabel n hanya hidup di dalam blok if/else ini.
	// Pola ini sering dipakai untuk error: if err := f(); err != nil { ... }
	if n := len("golang"); n > 5 {
		fmt.Println("kata panjang, jumlah huruf:", n)
	}

	// switch lebih rapi daripada if bertingkat.
	// Di Go tidak perlu break: setelah satu case cocok, switch langsung selesai.
	metode := "POST"
	switch metode {
	case "GET":
		fmt.Println("Ambil data")
	case "POST":
		fmt.Println("Kirim data")
	case "PUT", "PATCH": // satu case boleh berisi beberapa nilai
		fmt.Println("Ubah data")
	default: // dijalankan bila tidak ada case yang cocok
		fmt.Println("Metode lain")
	}

	// switch tanpa ekspresi = pengganti if-else panjang, tiap case berisi kondisi
	nilai := 78
	switch {
	case nilai >= 85:
		fmt.Println("Nilai A")
	case nilai >= 70:
		fmt.Println("Nilai B")
	default:
		fmt.Println("Nilai C")
	}
}

func contohPerulangan() {
	// Go hanya punya SATU keyword perulangan: for. Tidak ada while maupun do-while.

	// a) Bentuk klasik: inisialisasi; kondisi; langkah
	for i := 0; i < 3; i++ {
		fmt.Println("baris ke-", i)
	}

	// b) Seperti while: hanya kondisi
	j := 0
	for j < 3 {
		fmt.Println("j =", j)
		j++ // ++ adalah statement tersendiri, bukan ekspresi
	}

	// c) Loop tak terbatas: for tanpa kondisi, dihentikan dengan break
	k := 0
	for {
		if k == 2 {
			break // keluar dari loop
		}
		k++
	}
	fmt.Println("k berhenti di", k)

	// d) for range: iterasi slice. Menghasilkan index dan nilai elemen.
	buah := []string{"apel", "jeruk", "mangga"}
	for i, b := range buah {
		fmt.Println(i, b)
	}

	// e) for range pada map: menghasilkan key dan value (urutannya acak!)
	harga := map[string]int{"apel": 5000, "jeruk": 3000}
	for nama, hrg := range harga {
		fmt.Println(nama, hrg)
	}

	// f) continue melompati sisa badan loop dan lanjut ke putaran berikutnya
	for i := 1; i <= 5; i++ {
		if i%2 == 0 { // % adalah sisa bagi; lewati angka genap
			continue
		}
		fmt.Println("ganjil:", i)
	}
}
