# Persiapan UAS: Pemrograman Web dengan Go

Setiap folder adalah project Go yang berdiri sendiri (punya `go.mod` sendiri). Urutannya dari dasar sampai lanjut, dan tiap project melanjutkan konsep dari project sebelumnya.

| No  | Folder                           | Konsep                                                                                                                     | Cara jalan                          |
| --- | -------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
| 01  | `01-pengantar-web-dengan-golang` | client-server, HTTP, handler pertama, `go run` vs `go build`                                                               | `go run main.go`                    |
| 02  | `02-dasar-go-untuk-web`          | variabel, tipe data, fungsi, if/switch/for, struct, slice, map, pointer, error, package                                    | `go run .` (program terminal)       |
| 03  | `03-http-di-golang`              | `net/http`, ServeMux, pola route Go 1.22 (`GET /x/{id}`, `{$}`, `{path...}`), status code, header, `http.Server` + timeout | `go run main.go`                    |
| 04  | `04-menangani-input-dari-client` | query string, form GET/POST, `ParseForm`, validasi server, XSS & escape, mutex, Post/Redirect/Get                          | `go run .`                          |
| 05  | `05-menyajikan-output-html-data` | `html/template`, `range`/`if`/`with`, FuncMap, layout, contextual escaping, file statis, JSON                              | `go run .`                          |
| 06  | `06-koneksi-ke-database`         | `database/sql`, driver MySQL, DSN & `.env`, connection pool, `PingContext`, `Query`/`Scan`, NULL                           | `go run .`                          |
| 07  | `07-crud-bagian-1-create-read`   | INSERT, `LastInsertId`, placeholder (anti SQL injection), `QueryRow`, `sql.ErrNoRows`, context                             | `go run .`                          |
| 08  | `08-crud-bagian-2-update-delete` | UPDATE, `RowsAffected`, form edit pre-fill, hapus via POST, soft delete, flash message                                     | `go run .`                          |
| 09  | `09-struktur-aplikasi`           | model / repository / service / handler, config, middleware, dependency lewat struct                                        | `go run ./cmd/web`                  |
| 10  | `10-session-authentication`      | register, login, logout, bcrypt, session & cookie, middleware `RequireLogin`                                               | `go run ./cmd/web`                  |
| 11  | `11-authorization-rbac`          | role admin/user, ownership, IDOR, `RequireRole`, CSRF, unit test aturan akses                                              | `go run ./cmd/web`, `go test ./...` |

## Project dengan database (06-11)

1. Jalankan `db/schema.sql` di MySQL. Tiap project memakai database sendiri, jadi tidak saling bentrok.
2. Salin `.env.example` menjadi `.env`, lalu sesuaikan user dan password MySQL.
3. `go mod tidy` untuk mengunduh dependency.
4. Jalankan dari folder project tersebut, karena path `templates/` dan `public/` dibaca relatif terhadap folder tempat perintah dijalankan.

Untuk project 11, daftar akun dulu lewat `/register`, lalu jadikan akun itu admin dengan perintah `UPDATE` yang ada di bagian bawah `db/schema.sql`.
