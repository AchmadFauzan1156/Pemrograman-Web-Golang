// File berakhiran _test.go adalah unit test. Jalankan dengan:
//
//	go test ./...
//
// Aturan bisnis yang ada di model/service bisa diuji TANPA server dan TANPA database.
package model

import "testing"

// Uji bukan hanya "admin bisa", tapi juga KASUS NEGATIF: "user lain TIDAK bisa".
// Celah authorization biasanya ada di kasus negatif yang lupa diuji.
func TestBolehUbah(t *testing.T) {
	produkBudi := Produk{ID: 1, Name: "Kopi", UserID: 10} // produk milik user id 10

	// Tabel kasus uji (table-driven test): setiap baris = satu skenario
	kasus := []struct {
		nama    string
		user    User
		harapan bool
	}{
		{"admin boleh mengubah produk siapa saja", User{ID: 1, Role: RoleAdmin}, true},
		{"pemilik boleh mengubah produknya", User{ID: 10, Role: RoleUser}, true},
		{"user lain TIDAK boleh", User{ID: 11, Role: RoleUser}, false},
		{"role tidak dikenal TIDAK dianggap admin", User{ID: 12, Role: "gudang"}, false},
	}

	for _, k := range kasus {
		// t.Run membuat sub-test bernama, sehingga yang gagal mudah dikenali
		t.Run(k.nama, func(t *testing.T) {
			if hasil := k.user.BolehUbah(produkBudi); hasil != k.harapan {
				t.Errorf("BolehUbah = %v, seharusnya %v", hasil, k.harapan)
			}
		})
	}
}
