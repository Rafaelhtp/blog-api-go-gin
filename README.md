# Blog API — Go Gin

[![CI](https://github.com/Rafaelhtp/blog-api-go-gin/actions/workflows/ci.yml/badge.svg)](https://github.com/Rafaelhtp/blog-api-go-gin/actions/workflows/ci.yml)

REST API blog/post yang dibangun dengan Go dan Gin. Fitur utama:

- **Autentikasi JWT**: register, login, logout, serta lihat & ubah profil.
- **Manajemen peran**: dua role, `member` dan `admin`. Registrasi publik selalu menghasilkan akun `member`; akun `admin` hanya dibuat oleh seeder database. Endpoint admin dilindungi middleware `RequireRole("admin")`.
- **Manajemen artikel**: CRUD artikel milik user, *publish/unpublish* (toggle), dan statistik artikel.
- **Endpoint publik**: daftar & detail artikel yang sudah terbit (pencarian `q` dan filter `category`), serta daftar kategori.
- **AI generate**: pembuatan draf artikel otomatis lewat endpoint kompatibel OpenAI, dengan opsi menambahkan konteks dari *web search*.
- **Dokumentasi OpenAPI**: Swagger UI tersedia langsung dari server.

## Tech Stack

| Komponen | Library |
|---|---|
| Bahasa | Go 1.27 |
| HTTP framework | Gin (`github.com/gin-gonic/gin`) |
| ORM | GORM (`gorm.io/gorm`) + driver `gorm.io/driver/postgres` |
| Database | PostgreSQL (SQLite in-memory via `github.com/glebarez/sqlite` untuk pengujian) |
| Autentikasi | JWT (`github.com/golang-jwt/jwt/v5`), hashing password `golang.org/x/crypto/bcrypt` |
| Dokumentasi API | Swaggo (`github.com/swaggo/swag` + `github.com/swaggo/gin-swagger`) |
| Konfigurasi | `github.com/joho/godotenv` |

## Struktur Proyek

Arsitektur *feature-based*: setiap fitur memiliki handler, service, repository, dan DTO sendiri.

```
.
├── main.go                     # Entry point: load config, koneksi DB, migrasi, seed, jalankan router
├── docs/                       # Spesifikasi OpenAPI (api.json, swagger.json/yaml) + registrasi Swaggo
├── internal/
│   ├── config/                 # Pembacaan environment variable (.env)
│   ├── database/               # Model GORM (User, Post), koneksi, AutoMigrate, seeder admin
│   ├── features/
│   │   ├── auth/               # Register, login, profil, penerbitan JWT
│   │   ├── post/               # Artikel: publik, milik user, statistik, admin
│   │   └── ai/                 # AI generate artikel (OpenAI client + search client)
│   ├── middleware/             # CORS, autentikasi JWT, RequireRole, rate limiter
│   ├── response/               # Format respons JSON standar (success / fail / error)
│   └── server/                 # Router Gin: grup /api, Swagger, NoRoute
├── .github/workflows/ci.yml    # GitHub Actions: vet, build, test
└── Jenkinsfile                 # Pipeline Jenkins: test, build, Trivy scan, package, deploy
```

## Endpoint API

Semua endpoint berada di bawah prefix **`/api`**. Endpoint dengan keterangan **JWT** membutuhkan header `Authorization: Bearer <token>`.

### Auth — `/api/auth`

| Method | Endpoint | Auth / Role | Deskripsi |
|---|---|---|---|
| POST | `/api/auth/register` | Publik | Registrasi user baru (`username`, `email`, `password`). Akun yang dibuat selalu ber-role `member` |
| POST | `/api/auth/login` | Publik | Login, mengembalikan token JWT dan data user |
| POST | `/api/auth/logout` | JWT | Logout |
| GET | `/api/auth/profile` | JWT | Mengambil profil user yang sedang login |
| PUT | `/api/auth/profile` | JWT | Memperbarui username, email, dan/atau password |

### Publik — `/api/public`

| Method | Endpoint | Auth / Role | Deskripsi |
|---|---|---|---|
| GET | `/api/public/posts` | Publik | Daftar artikel terbit; query opsional `q` (pencarian) dan `category` |
| GET | `/api/public/posts/:slug` | Publik | Detail artikel terbit berdasarkan slug |
| GET | `/api/public/categories` | Publik | Daftar kategori (`Teknologi`, `Pendidikan`, `Gaya Hidup`, `Bisnis`, `Opini`, `Umum`) |

### Post milik user — `/api/posts`

| Method | Endpoint | Auth / Role | Deskripsi |
|---|---|---|---|
| GET | `/api/posts` | JWT | Daftar artikel milik user |
| POST | `/api/posts` | JWT | Membuat artikel baru (kategori default `Umum`) |
| GET | `/api/posts/stats` | JWT | Statistik artikel milik user |
| GET | `/api/posts/:id` | JWT (pemilik) | Detail artikel milik user |
| PUT | `/api/posts/:id` | JWT (pemilik) | Memperbarui artikel |
| PATCH | `/api/posts/:id` | JWT (pemilik) | Memperbarui artikel (sebagian) |
| DELETE | `/api/posts/:id` | JWT (pemilik) | Menghapus artikel |
| PATCH | `/api/posts/:id/toggle-publish` | JWT (pemilik) | Mengubah status *publish/unpublish* |

### AI Generate

| Method | Endpoint | Auth / Role | Deskripsi |
|---|---|---|---|
| POST | `/api/posts/ai-generate` | JWT | Membuat draf artikel dengan AI. Body: `topic` (wajib), `category`, `include_web_search` |

### Admin — `/api/admin`

| Method | Endpoint | Auth / Role | Deskripsi |
|---|---|---|---|
| GET | `/api/admin/users` | JWT + role `admin` | Daftar seluruh user |
| GET | `/api/admin/posts` | JWT + role `admin` | Daftar seluruh artikel |
| GET | `/api/admin/users/:id/posts` | JWT + role `admin` | Daftar artikel milik user tertentu |

### Dokumentasi

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/swagger/index.html` | Swagger UI |
| GET | `/api.json` | Spesifikasi OpenAPI (host & scheme menyesuaikan request) |

Seluruh API juga dilindungi rate limiter (default 1000 request/menit per client), dan route yang tidak terdaftar mengembalikan `404 Endpoint not found`.

## Cara Menjalankan

### Prasyarat

- Go 1.27.4 atau lebih baru
- PostgreSQL

### Environment Variables

Salin `.env.example` menjadi `.env`, lalu sesuaikan nilainya. Di luar production semua variabel bersifat opsional; jika kosong, nilai default di bawah digunakan (lihat `internal/config/config.go`).

> **Production:** saat `APP_ENV=production` (tidak peka huruf besar/kecil), `APP_KEY` dan `ADMIN_PASSWORD` **wajib** diisi. Server menolak berjalan (keluar dengan pesan `konfigurasi production tidak aman`) jika salah satunya kosong atau masih bernilai default (`default_secret_key` / `admin`).

| Variabel | Default | Deskripsi |
|---|---|---|
| `APP_ENV` | `development` | Environment aplikasi |
| `APP_PORT` | `8081` | Port HTTP server |
| `APP_KEY` | `default_secret_key` | Secret untuk menandatangani JWT. **Wajib diisi nilai non-default di production** |
| `ADMIN_USERNAME` | `admin` | Username akun admin yang dibuat seeder saat startup |
| `ADMIN_PASSWORD` | `admin` | Password akun admin hasil seeder. **Wajib diisi nilai non-default di production** |
| `DB_CONNECTION` | `pgsql` | Driver database: `pgsql` atau `sqlite` |
| `DB_HOST` | `127.0.0.1` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_DATABASE` | `pabwe_p9_blog` | Nama database (path file jika `sqlite`) |
| `DB_USERNAME` | `postgres` | User PostgreSQL |
| `DB_PASSWORD` | *(kosong)* | Password PostgreSQL |
| `DB_SSLMODE` | `disable` | Mode SSL PostgreSQL |
| `SEARCH_ENGINE_ENDPOINT` | `https://delcom.org/api/v1/search` | Endpoint web search untuk konteks AI generate |
| `OPENAI_ENDPOINT` | `https://delcom.org/api/v1` | Base URL API kompatibel OpenAI |
| `OPENAI_KEY` | *(kosong)* | API key layanan AI |
| `OPENAI_MODEL` | `gpt-3.5-turbo` | Model yang digunakan untuk AI generate |

### Menjalankan Server

```bash
git clone https://github.com/Rafaelhtp/blog-api-go-gin.git
cd blog-api-go-gin

cp .env.example .env      # lalu sesuaikan isinya

go mod download
go run main.go
```

Saat startup, server otomatis menjalankan migrasi tabel dan membuat dua akun awal:

- admin: `ADMIN_USERNAME` / `ADMIN_PASSWORD` (default `admin` / `admin`)
- member: `member` / `member`

Ganti atau hapus akun bawaan ini sebelum dipakai di production.

Server berjalan di `http://localhost:8081` (sesuai `APP_PORT`). Dokumentasi Swagger UI dapat diakses di:

```
http://localhost:8081/swagger/index.html
```

## Testing & Coverage

Test menggunakan SQLite in-memory, sehingga **tidak membutuhkan PostgreSQL**.

```bash
go test ./... -cover
```

Hasil aktual (Go 1.27.4): **33 test function lulus, 0 gagal**, di 9 package.

| Package | Test | Coverage |
|---|---:|---:|
| `docs` | 3 | 100.0% |
| `internal/config` | 5 | 100.0% |
| `internal/database` | 5 | 100.0% |
| `internal/features/ai` | 4 | 100.0% |
| `internal/features/auth` | 3 | 100.0% |
| `internal/features/post` | 3 | 100.0% |
| `internal/middleware` | 4 | 100.0% |
| `internal/response` | 3 | 100.0% |
| `internal/server` | 3 | 100.0% |
| **Total** (termasuk `main.go`) | **33** | **97.8%** |

Seluruh package di `docs/` dan `internal/` memiliki coverage 100%. Total 97.8% karena `main.go` (entry point yang membutuhkan database sungguhan) tidak diuji.

Untuk melihat coverage per fungsi:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## CI/CD

- **GitHub Actions** (`.github/workflows/ci.yml`): menjalankan `go vet`, `go build`, dan `go test -v -cover ./...` pada setiap push dan pull request ke `main`/`master`.
- **Jenkins** (`Jenkinsfile`): test + coverage, build binary Linux, Trivy security scan, packaging source, publish, dan deploy.
