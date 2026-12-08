# Sistem Booking Customer Member

Aplikasi booking layanan untuk customer member. Backend memakai Go + SQLite (REST API), frontend memakai React (Vite).

Setiap layanan punya kuota harian per tanggal. Setiap booking yang berhasil mendapat nomor urut harian per layanan, misalnya `EXP-20261210-01`, tanpa duplikat dan tanpa lompatan walaupun banyak request masuk bersamaan.

## Daftar isi

- [Teknologi](#teknologi)
- [Cakupan](#cakupan)
- [Cara menjalankan](#cara-menjalankan)
- [Akun demo](#akun-demo)
- [Skema database](#skema-database)
- [Cara kuota dan nomor urut dijaga tetap benar](#cara-kuota-dan-nomor-urut-dijaga-tetap-benar)
- [Migration dan seeder](#migration-dan-seeder)
- [API](#api)
- [Test](#test)
- [Struktur folder](#struktur-folder)
- [Keterbatasan](#keterbatasan)

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.27 (`net/http`, routing pola Go 1.22) |
| Database | SQLite lewat driver `modernc.org/sqlite` (murni Go, tanpa CGO) |
| Password | bcrypt (`golang.org/x/crypto`) |
| Frontend | React 19, React Router 7, Vite 8 |
| Deploy | Docker Compose (nginx untuk frontend) |

## Cakupan

Wajib:
- Daftar layanan beserta harga dan sisa kuota pada tanggal tertentu.
- Buat booking dengan validasi kuota. Booking ditolak (409) kalau kuota tanggal itu sudah penuh.
- Nomor urut harian per layanan otomatis, format `<KODE>-<YYYYMMDD>-<NN>`.
- Riwayat dan detail booking milik member.
- HTTP status code dan validasi input yang konsisten, dengan format respons yang sama di semua endpoint.
- Web responsif (desktop dan HP) dengan state loading, kosong, dan error.
- Migration dan seeder SQLite yang bisa dijalankan ulang.

Opsional yang dikerjakan:
- Login dan register (token Bearer, password di-hash bcrypt).
- Pembatalan booking (kuota kembali).
- Reschedule (pindah jadwal) dari dialog pembatalan: booking lama dibatalkan dan booking baru dibuat di tanggal baru dalam satu transaksi.
- API docs (OpenAPI 3 dan Swagger UI).
- Docker Compose.

## Cara menjalankan

### Tanpa Docker

Kebutuhan:
- Go 1.27 (versi di `backend/go.mod` adalah `1.27.4`).
- Node 22.12 atau lebih baru (atau 20.19+), syarat Vite 8.

Terminal 1, backend:

```bash
cd backend
go run .
```

Saat start, backend otomatis menjalankan migration dan seeder, lalu server aktif di `http://localhost:8080`.

Terminal 2, frontend:

```bash
cd frontend
npm install
npm run dev
```

Buka `http://localhost:5173`. Vite meneruskan semua request `/api` ke backend di port 8080 (lihat `frontend/vite.config.js`).

| Alamat | Isi |
|---|---|
| http://localhost:5173 | Web |
| http://localhost:8080 | API |
| http://localhost:8080/api/docs | Dokumentasi API (Swagger UI) |

Swagger UI memuat berkas JS dan CSS dari CDN `unpkg.com`, jadi halaman docs butuh internet. Spesifikasi mentahnya ada di `/api/openapi.yaml`.

Variabel environment backend:

| Variabel | Default | Fungsi |
|---|---|---|
| `PORT` | `8080` | Port server |
| `DB_PATH` | `booking.db` | Lokasi file SQLite |

Frontend memakai `VITE_API_URL` (opsional, default kosong, artinya memakai alamat yang sama dengan halaman) untuk menunjuk ke API di alamat lain.

### Dengan Docker

Dari folder yang berisi `docker-compose.yml`:

```bash
docker compose up --build -d
```

Kalau perintah `docker compose` (pakai spasi) tidak dikenali di mesinmu, pakai `docker-compose up --build -d`.

| Alamat | Isi |
|---|---|
| http://localhost:3001 | Web |
| http://localhost:3001/api | API (contoh: `/api/services`) |
| http://localhost:3001/api/docs | Dokumentasi API (Swagger UI) |

Semua lewat port 3001. Port backend (8080) tidak dibuka ke host, jadi `http://localhost:8080` akan ditolak (`connection refused`). Itu normal: nginx di container frontend meneruskan request `/api/` ke backend di jaringan internal Docker. Kalau butuh akses langsung ke 8080 (misalnya untuk Postman), tambahkan `ports: ["8080:8080"]` di service `backend`, atau jalankan backend tanpa Docker.

Port web diatur di `docker-compose.yml` (`"3001:80"`). Kalau port itu sudah dipakai, ganti angka di sebelah kiri.

Cek status, backend harus `healthy`:

```bash
docker compose ps
```

Matikan (data tetap tersimpan di volume `booking-data`):

```bash
docker compose down
```

Hapus semua data dan mulai dari awal:

```bash
docker compose down -v
```

Catatan:
- Frontend disajikan nginx. Request `/api/` diteruskan ke container backend, dan path lain dikembalikan ke `index.html` supaya refresh di halaman seperti `/bookings/1` tidak 404.
- Container backend memakai `TZ=Asia/Jakarta`, sehingga "hari ini" dihitung dengan jam Indonesia, bukan UTC.
- Build pertama butuh internet untuk mengunduh image dan dependency.

## Akun demo

Dibuat oleh seeder (`backend/db/seeds/001_members.sql`):

| Email | Password |
|---|---|
| `budi@example.com` | `password123` |

Akun baru bisa dibuat lewat halaman **Daftar**.

Layanan contoh dari seeder (`backend/db/seeds/002_services.sql`):

| Kode | Nama | Harga | Kuota harian |
|---|---|---|---|
| `EXP` | Layanan Express | Rp 150.000 | 3 |
| `REG` | Layanan Reguler | Rp 75.000 | 10 |
| `PRM` | Layanan Premium | Rp 250.000 | 5 |

## Skema database

SQLite, dengan `foreign_keys` dinyalakan di setiap koneksi.

```
members 1 ──< bookings >── 1 services
   │
   1
   │
   └──< sessions
```

### `members`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | INTEGER PK AUTOINCREMENT | |
| `name` | TEXT NOT NULL | |
| `email` | TEXT NOT NULL UNIQUE | Disimpan huruf kecil |
| `phone` | TEXT | Opsional |
| `password_hash` | TEXT | Hash bcrypt (ditambah migration 004) |
| `created_at` | TEXT NOT NULL | Default `CURRENT_TIMESTAMP` (UTC) |

### `services`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | INTEGER PK AUTOINCREMENT | |
| `code` | TEXT NOT NULL UNIQUE | Awalan kode booking, misal `EXP` |
| `name` | TEXT NOT NULL | |
| `price` | INTEGER NOT NULL | `CHECK (price >= 0)` |
| `daily_quota` | INTEGER NOT NULL | `CHECK (daily_quota > 0)` |

### `bookings`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `id` | INTEGER PK AUTOINCREMENT | |
| `booking_code` | TEXT NOT NULL UNIQUE | Misal `EXP-20261210-01` |
| `member_id` | INTEGER NOT NULL | FK ke `members(id)` |
| `service_id` | INTEGER NOT NULL | FK ke `services(id)` |
| `booking_date` | TEXT NOT NULL | Format `YYYY-MM-DD`, bisa dibandingkan langsung sebagai teks |
| `seq_no` | INTEGER NOT NULL | `CHECK (seq_no > 0)` |
| `status` | TEXT NOT NULL | `CONFIRMED` (default) atau `CANCELLED` (`CHECK`) |
| `created_at` | TEXT NOT NULL | Default `CURRENT_TIMESTAMP` (UTC) |

Constraint penting: `UNIQUE (service_id, booking_date, seq_no)`. Ini pengaman terakhir di level database supaya nomor urut tidak mungkin dobel.

Index: `idx_bookings_member (member_id)` dan `idx_bookings_service_date (service_id, booking_date)`.

### `sessions`

| Kolom | Tipe | Keterangan |
|---|---|---|
| `token` | TEXT PK | 32 byte acak, ditulis heksadesimal |
| `member_id` | INTEGER NOT NULL | FK ke `members(id)`, `ON DELETE CASCADE` |
| `expires_at` | TEXT NOT NULL | Format RFC 3339 (UTC), berlaku 7 hari |
| `created_at` | TEXT NOT NULL | |

### `schema_migrations`

Mencatat migration yang sudah dijalankan: `version` (PK) dan `applied_at`.

## Cara kuota dan nomor urut dijaga tetap benar

Logikanya ada di `backend/internal/store/booking.go`, fungsi `CreateBooking`.

1. Koneksi dibuka dengan `_txlock=immediate` dan `SetMaxOpenConns(1)` (`backend/db/db.go`). Setiap transaksi langsung mengambil lock tulis (`BEGIN IMMEDIATE`), jadi dua booking yang masuk bersamaan pasti antri dan tidak bisa membaca data yang sama. `busy_timeout` 5 detik membuat yang antri menunggu, bukan langsung gagal.
2. Seluruh proses berjalan dalam satu transaksi: ambil layanan dan kuotanya, hitung booking `CONFIRMED` pada tanggal itu (kalau sudah mencapai kuota, tolak dengan 409), ambil `MAX(seq_no) + 1`, lalu `INSERT` dan `COMMIT`.
3. Nomor urut dibuat di transaksi yang sama dengan `INSERT`. Kalau ada langkah yang gagal, semuanya di-rollback, sehingga nomor tidak terpakai sia-sia.
4. `UNIQUE (service_id, booking_date, seq_no)` menjadi pengaman terakhir di database.
5. Sisa kuota tidak disimpan sebagai angka, tapi dihitung dari jumlah booking `CONFIRMED` (`daily_quota - COUNT(...)`). Saat booking dibatalkan, kuota otomatis kembali tanpa ada angka yang perlu diperbarui.
6. `MAX(seq_no)` ikut menghitung booking yang dibatalkan, jadi nomor yang pernah dipakai tidak dipakai ulang. Contoh: kalau sudah ada tiga booking pada hari itu dan `-01` dibatalkan, booking berikutnya mendapat `-04`, bukan `-01` lagi.

Test `TestCreateBooking_ConcurrentRespectsQuotaAndSequence` menjalankan 10 goroutine yang memesan layanan Express (kuota 3) sekaligus. Hasil yang diharapkan: tepat 3 sukses dengan nomor 01, 02, 03, dan 7 ditolak.

## Migration dan seeder

File SQL ada di `backend/db/migrations/` dan `backend/db/seeds/`, dibenamkan ke binary lewat `go:embed`. Keduanya aman dijalankan ulang.

| Perintah | Fungsi |
|---|---|
| `go run .` | Migration, seeder, lalu jalankan server |
| `go run . migrate` | Hanya migration |
| `go run . seed` | Hanya seeder |
| `go run . reset` | Hapus file database, lalu migration dan seeder dari awal |

Dijalankan dari folder `backend/`.

- **Migration** dijalankan berurutan menurut nama file. Versi yang sudah jalan dicatat di tabel `schema_migrations`, jadi menjalankannya dua kali tidak melakukan apa-apa. Setiap file dijalankan bersama pencatatannya dalam satu transaksi.
  1. `001_create_members.sql`
  2. `002_create_services.sql`
  3. `003_create_bookings.sql`
  4. `004_add_member_auth.sql` (kolom `password_hash` dan tabel `sessions`)
- **Seeder** memakai `INSERT ... ON CONFLICT DO UPDATE`, jadi menjalankannya ulang memperbarui data yang sama dan tidak membuat baris dobel.

Migration yang sudah pernah dijalankan tidak boleh diedit. Perubahan skema dibuat sebagai file migration baru.

## API

Semua respons memakai format yang sama:

```json
{ "success": true,  "data": { }, "error": null }
{ "success": false, "data": null, "error": "Pesan error" }
```

Endpoint yang membutuhkan login memakai header `Authorization: Bearer <token>`. Token didapat dari login atau register.

| Method | Path | Login | Keterangan |
|---|---|---|---|
| POST | `/api/auth/register` | tidak | Daftar, langsung dapat token |
| POST | `/api/auth/login` | tidak | Login |
| POST | `/api/auth/logout` | ya | Token jadi tidak berlaku |
| GET | `/api/members/me` | ya | Profil member |
| GET | `/api/services?date=YYYY-MM-DD` | tidak | Layanan, harga, dan sisa kuota. `date` kosong berarti hari ini |
| POST | `/api/bookings` | ya | Buat booking. Body: `{"service_id": 1, "booking_date": "2026-12-10"}` |
| GET | `/api/bookings` | ya | Riwayat booking member, terbaru di atas |
| GET | `/api/bookings/{id}` | ya | Detail booking |
| PATCH | `/api/bookings/{id}/cancel` | ya | Batalkan booking |
| PATCH | `/api/bookings/{id}/reschedule` | ya | Pindah jadwal. Body: `{"booking_date": "2026-12-11"}`. Balikin booking baru (kode baru), booking lama jadi `CANCELLED` |
| GET | `/api/docs` | tidak | Swagger UI |
| GET | `/api/openapi.yaml` | tidak | Spesifikasi OpenAPI |

### Status code

| Kode | Kapan |
|---|---|
| 200 | Berhasil (ambil data, login, logout, batal) |
| 201 | Booking atau akun berhasil dibuat |
| 400 | Body bukan JSON, field kosong atau salah format, tanggal booking sudah lewat, id bukan angka positif |
| 401 | Belum login, token salah atau kedaluwarsa, email atau password salah |
| 404 | Layanan, booking, atau endpoint tidak ditemukan. Booking milik member lain juga 404 |
| 409 | Kuota penuh, email sudah terdaftar, booking sudah dibatalkan, atau tanggal booking sudah lewat saat dibatalkan |
| 500 | Kesalahan server. Detailnya hanya ditulis ke log, klien hanya menerima pesan umum |

Booking milik member lain sengaja dibalas 404, bukan 403, supaya id booking tidak bisa ditebak.

### Contoh dengan curl

Contoh di bawah memakai backend yang dijalankan tanpa Docker (port 8080). Kalau memakai Docker, ganti `localhost:8080` dengan `localhost:3001`, karena nginx meneruskan request `/api` ke backend.

Login:

```bash
curl -X POST localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"budi@example.com","password":"password123"}'
```

Buat booking (ganti `<token>` dengan token dari login):

```bash
curl -X POST localhost:8080/api/bookings \
  -H "Authorization: Bearer <token>" \
  -H 'Content-Type: application/json' \
  -d '{"service_id":1,"booking_date":"2026-12-10"}'
```

## Test

Backend:

```bash
cd backend
go test -race -cover ./...
```

Yang diuji:
- `db`: migration dan seeder dijalankan dua kali, jumlah baris tetap benar.
- `internal/store`: format kode booking, 10 booking bersamaan pada kuota 3, nomor urut reset per tanggal dan per layanan, sisa kuota, nomor yang dibatalkan tidak dipakai ulang, kuota kembali setelah batal, member lain tidak bisa melihat booking.
- `internal/api`: status code di semua endpoint, booking ke-4 ditolak 409, bentuk JSON, CORS preflight, batal booking (kuota kembali, batal dua kali, tanggal sudah lewat), semua endpoint yang butuh login menolak tanpa token, validasi register dan login, logout, sesi kedaluwarsa, dan akses lintas member.

Coverage per package pada saat README ini ditulis: `internal/api` 86,2%, `db` 71,4%, `internal/store` 42,0%. Angka `store` rendah karena fungsi member dan session baru diuji lewat test `api`, bukan test `store` sendiri.

Test API mengunci "hari ini" ke 4 Desember 2026, sehingga hasilnya tidak bergantung tanggal saat test dijalankan.

Frontend:

```bash
cd frontend
npm run lint
npm run build
```

Frontend belum punya test otomatis. Lint dan build saja yang dijalankan.

## Struktur folder

```
backend/
  main.go                  perintah: serve | migrate | seed | reset
  Dockerfile
  db/
    db.go                  buka koneksi SQLite
    migrate.go             runner migration
    seed.go                runner seeder
    migrate_test.go
    migrations/            001-004 (file .sql)
    seeds/                 001_members.sql, 002_services.sql
  internal/
    store/                 semua query SQL (tanpa HTTP)
    api/                   handler HTTP, auth, docs, openapi.yaml
    testdb/                helper database sementara untuk test
frontend/
  Dockerfile, nginx.conf
  src/
    api.js                 semua panggilan ke backend, simpan token login
    format.js              format rupiah, tanggal, waktu
    auth/AuthContext.jsx   status login
    hooks/useApi.js        loading, error, dan data
    components/            Layout, RequireAuth, StatusView, StatusBadge
    pages/                 Home, Login, Register, Booking, BookingList, BookingDetail, NotFound
docker-compose.yml
```

Pembagian tanggung jawab: `db` hanya mengurus database (koneksi, skema, data awal), `store` hanya mengurus query dan tidak tahu soal HTTP, `api` hanya mengurus HTTP (baca request, validasi, panggil store, tulis respons) dan tidak menulis SQL.

## Keterbatasan

- **SQLite, satu instance.** Penulisan diserialkan lewat satu koneksi dan lock tulis. Cocok untuk satu proses server, tapi tidak untuk menjalankan beberapa replika backend yang berbagi satu file database.
- **Token disimpan di `localStorage`** karena paling sederhana. Kekurangannya, token bisa dibaca script kalau ada celah XSS. Alternatifnya cookie `HttpOnly`.
- **Tidak ada rate limiting** di endpoint mana pun, termasuk login dan register.
- **Sesi kedaluwarsa tidak dihapus dari tabel `sessions`.** Sesi yang lewat masa berlaku ditolak saat dipakai, tapi barisnya tetap ada.
- **Tidak ada batas tanggal terjauh.** Booking boleh untuk tanggal berapa pun asal tidak di masa lalu.
- **Kuota hanya per layanan per tanggal**, belum ada slot jam.
- **Definisi "hari ini" mengikuti zona waktu server.** Di Docker diatur `Asia/Jakarta`. Di mesin lokal mengikuti zona waktu mesin. Frontend memakai tanggal lokal browser, jadi kalau zona waktu browser dan server berbeda, tanggal "hari ini" bisa berbeda.
- **Booking tidak bisa diubah** (misalnya ganti tanggal), hanya dibatalkan. Booking yang tanggalnya sudah lewat tidak bisa dibatalkan.
- **Format nomor urut dua digit** (`-01`). Nomor di atas 99 akan menjadi tiga digit. Dengan kuota harian sekarang (maksimal 10) hal ini tidak terjadi.
- **Swagger UI butuh internet** karena aset diambil dari CDN `unpkg.com`.
- **Akun demo memakai password yang tertulis di seeder.** Ini hanya untuk keperluan tes dan perlu diganti kalau dipakai selain untuk demo.
- **Frontend tidak punya test otomatis.**
