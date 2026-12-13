# POS REST API (Golang + Gin + PostgreSQL)

Fondasi proyek mengikuti `PRD_POS_REST_API_Golang_Gin_PostgreSQL.md`. Fase 1
sampai 7 sudah jalan: server, PostgreSQL, migrasi, CRUD kategori dan produk,
login JWT, pembatasan role, checkout tunai, riwayat transaksi, ringkasan
dashboard, dan pengaturan status meja manual.

## Yang sudah ada

- Module Go `pos-api` dengan Gin v1.12, GORM v1.31, driver PostgreSQL, dan godotenv.
- Konfigurasi lewat `.env`, gagal cepat kalau `DATABASE_URL` atau `JWT_SECRET` belum diisi.
- Koneksi database dengan connection pool dan ping saat start.
- `GET /health` yang benar-benar mengecek database (200 sehat, 503 kalau DB mati).
- Format response seragam `{success, message, data, errors}`.
- Migrasi SQL yang di-embed ke binary dan dijalankan berurutan lewat `cmd/migrate`.
- CRUD kategori dan produk dengan validasi, pagination, pencarian, dan filter.
- Uang disimpan sebagai `NUMERIC(12,2)` dan dikirim sebagai string, bukan float.
- Login email + password (Argon2id), token JWT, dan role `owner`, `admin`, `cashier`.
- Middleware auth memuat ulang pengguna dari database, jadi akun nonaktif langsung kehilangan akses.
- Checkout tunai menyimpan header, item, pembayaran, dan audit log dalam satu transaksi database.
- Riwayat transaksi tidak punya endpoint hapus; nomor invoice memakai sequence agar unik saat checkout bersamaan.
- Ringkasan dashboard menghitung penjualan sungguhan per hari, produk terlaris, dan transaksi terbaru.
- Tabel meja menyimpan status manual `available`, `booked`, `maintenance`, dan `billed`; status tidak berubah otomatis dari transaksi.
- Stok produk dihapus dari skema, API, dan tampilan. Produk selalu bisa dipesan; pengaturan stok dilakukan di luar aplikasi.
- `docker-compose.yml` untuk PostgreSQL 18.
- Graceful shutdown.
- Frontend kasir React + Vite di `web/`: login ke API, katalog dari database, meja dari database, keranjang, pembayaran tunai, struk, dan riwayat dengan log.
- Lapisan keamanan API: security header, batas body, rate limit login dan API, timeout HTTP server, serta rate limit memakai IP koneksi langsung.

## Struktur

```
golang_RestApi/
├── cmd/
│   ├── api/main.go              wiring: config, database, router, shutdown
│   ├── migrate/main.go          menjalankan migrasi SQL
│   └── seed/main.go             membuat akun owner, katalog, dan meja awal
├── internal/
│   ├── apperr/                  error bertipe untuk handler
│   ├── config/config.go         baca env, validasi
│   ├── database/                koneksi, pool, ping, close, runner migrasi
│   ├── dto/                     bentuk request, response, dan tipe uang
│   ├── handler/                 binding, validasi pesan, handler per resource
│   ├── middleware/              auth JWT, role, batas body, header, rate limit
│   ├── model/                   entitas database
│   ├── repository/              query database
│   ├── response/                envelope JSON sukses dan error
│   ├── routes/routes.go         pendaftaran endpoint dan pembagian akses
│   ├── security/                hash Argon2id dan token JWT
│   └── service/                 aturan bisnis
├── web/                         frontend kasir React + Vite
│   ├── src/pages/               satu file per layar
│   ├── src/components/          layout, panel pesanan, komponen kecil
│   ├── src/lib/                 klien API, tipe, format uang dan waktu
│   ├── src/store/pos.tsx        sesi, katalog, meja, keranjang, dan struk
│   └── src/styles.css           seluruh tampilan
├── migrations/                  file SQL + embed
├── docker-compose.yml
├── .env.example
└── go.mod
```

## Menjalankan

1. Siapkan `.env` dari contoh, lalu isi password dan `JWT_SECRET`:

   ```powershell
   Copy-Item .env.example .env
   ```

   `POSTGRES_PASSWORD` dan password di `DATABASE_URL` harus sama, karena satu
   `.env` dipakai oleh aplikasi dan oleh Docker Compose. Buat `JWT_SECRET`
   acak minimal 32 karakter, misalnya:

   ```powershell
   $rng = New-Object Security.Cryptography.RNGCryptoServiceProvider
   $b = New-Object byte[] 32; $rng.GetBytes($b); [Convert]::ToBase64String($b)
   ```

2. Nyalakan PostgreSQL:

   ```powershell
   docker compose up -d
   ```

3. Jalankan migrasi:

   ```powershell
   go run ./cmd/migrate
   ```

4. Buat akun owner pertama. Isi `SEED_OWNER_EMAIL` dan `SEED_OWNER_PASSWORD` di
   `.env` (minimal 8 karakter), lalu:

   ```powershell
   go run ./cmd/seed
   ```

   Perintah ini aman diulang. Kalau email sudah terdaftar, data lain dilewati;
   password owner diselaraskan dengan `SEED_OWNER_PASSWORD` bila berbeda.
   Langkah ini satu-satunya cara memulihkan akun owner, karena tidak ada
   endpoint ganti password. Seed juga mengisi kategori, 12 produk contoh, dan
   12 meja bila datanya belum ada. Status meja tidak diubah setelah dibuat.

5. Jalankan server:

   ```powershell
   go run ./cmd/api
   ```

6. Uji:

   ```powershell
   curl.exe http://127.0.0.1:8080/health
   ```

   ```json
   {"success":true,"message":"server sehat","data":{"database":"ok","time":"2026-12-12T15:34:34Z"}}
   ```

   Kalau PostgreSQL dimatikan, endpoint yang sama mengembalikan `503`:

   ```json
   {"success":false,"message":"database tidak dapat dijangkau"}
   ```

## Endpoint

Semua endpoint di bawah `/api/v1`, kecuali `/health`.

| Method | Endpoint                | Akses              |
| ------ | ----------------------- | ------------------ |
| POST   | `/auth/login`           | Public             |
| GET    | `/users`                | Owner              |
| POST   | `/users`                | Owner              |
| PATCH  | `/users/:id/status`     | Owner              |
| GET    | `/categories`           | Authenticated      |
| GET    | `/categories/:id`       | Authenticated      |
| POST   | `/categories`           | Owner/Admin        |
| PUT    | `/categories/:id`       | Owner/Admin        |
| DELETE | `/categories/:id`       | Owner/Admin        |
| GET    | `/products`             | Authenticated      |
| GET    | `/products/:id`         | Authenticated      |
| POST   | `/products`             | Owner/Admin        |
| PUT    | `/products/:id`         | Owner/Admin        |
| DELETE | `/products/:id`         | Owner/Admin        |
| GET    | `/tables`               | Authenticated      |
| PATCH  | `/tables/:id/status`    | Owner/Admin        |
| POST   | `/sales`                | Authenticated      |
| GET    | `/sales`                | Authenticated      |
| GET    | `/sales/:id`            | Authenticated      |
| GET    | `/reports/summary`      | Authenticated      |

Catatan perilaku:

- `DELETE /products/:id` menonaktifkan produk (`is_active=false`), tidak menghapus baris.
- `DELETE /categories/:id` ditolak `409` kalau masih ada produk di kategori itu.
- Nama kategori unik tanpa peduli huruf besar/kecil; SKU juga unik.
- `PATCH /tables/:id/status` hanya menerima `available`, `booked`, `maintenance`, atau `billed`. Status diisi manual dan tidak berubah otomatis saat checkout.
- Tidak ada kolom stok. `POST /sales` tidak mengecek atau mengurangi stok.
- `PATCH /users/:id/status` tidak boleh menonaktifkan akun sendiri, dan harus
  selalu tersisa minimal satu owner aktif.
- `GET /products` menerima `search`, `category_id`, `is_active`, `page`, `limit`.
- Response daftar memakai bentuk `{"items": [...], "meta": {...}}`.

Contoh ubah status meja:

```powershell
curl.exe -X PATCH http://127.0.0.1:8080/api/v1/tables/1/status `
  -H "Authorization: Bearer TOKEN_DARI_LOGIN" `
  -H "Content-Type: application/json" `
  -d '{\"status\":\"maintenance\"}'
```

### Transaksi

`POST /sales` menerima:

```json
{
  "table_label": "Meja 07",
  "paid_amount": 100000,
  "items": [
    { "product_id": 4, "quantity": 2, "note": "less sugar" },
    { "product_id": 10, "quantity": 1 }
  ]
}
```

Harga, nama, dan SKU diambil dari database saat checkout, bukan dari client.
Total dan kembalian dihitung server. Satu request menyimpan `sales`,
`sale_items`, `payments`, dan satu baris `audit_logs` dalam transaksi database.

- `GET /sales` menerima `search`, `date_from`, `date_to` (`YYYY-MM-DD`), `status`,
  `page`, dan `limit`.
- `GET /sales/:id` mengembalikan detail transaksi beserta `logs`.
- Tidak ada `DELETE /sales`. Riwayat transaksi bersifat permanen.
- `GET /reports/summary?days=7` mengembalikan total harian, total hari ini,
  produk terlaris, transaksi terbaru, dan jumlah produk aktif.

Contoh login:

```powershell
curl.exe -X POST http://127.0.0.1:8080/api/v1/auth/login `
  -H "Content-Type: application/json" `
  -d '{\"email\":\"owner@kopisenja.test\",\"password\":\"ISI_PASSWORD_DARI_ENV\"}'
```

Lalu kirim token ke endpoint lain:

```powershell
curl.exe http://127.0.0.1:8080/api/v1/products `
  -H "Authorization: Bearer TOKEN_DARI_LOGIN"
```

Kesalahan validasi memakai bentuk yang sama:

```json
{"success":false,"message":"validasi gagal","errors":[{"field":"price","message":"harga tidak boleh negatif"}]}
```

## Frontend kasir

```powershell
cd web
npm install
npm run dev
```

Buka `http://localhost:5173`. Enam layar: masuk, beranda, pesanan, meja,
pembayaran, struk. Alurnya bisa diklik penuh: masuk dengan akun kasir, pilih
produk, pilih meja, bayar tunai, lalu struk dan riwayat muncul.

Catatan isinya:

- Login memakai `POST /auth/login`. Token disimpan di `localStorage` dan
  dikirim sebagai `Authorization: Bearer` pada setiap request.
- Produk dan kategori diambil dari database. Kalau katalog gagal dimuat,
  halaman pesanan menampilkan pesan dan tombol coba lagi.
- Pembayaran memanggil `POST /sales`. Server menghitung ulang total, jadi angka
  di keranjang hanya untuk tampilan. Setelah sukses, keranjang dikosongkan.
- Halaman struk menampilkan struk terakhir dan riwayat 10 transaksi terbaru.
  Klik satu baris untuk melihat item dan log transaksi.
- Daftar meja diambil dari `GET /tables`. Owner dan admin bisa mengubah status
  tiap meja langsung dari kartu meja; kasir hanya melihat statusnya.
- Keranjang disimpan di memori React, bukan `localStorage`. Menekan F5
  mengosongkan keranjang.
- Pajak, diskon, dan metode selain tunai sengaja tidak ada, sesuai batas MVP
  di PRD.
- `npm run build` menghasilkan `web/dist`. Untuk produksi, file itu bisa
  disajikan Gin atau reverse proxy. Di dev, `/api` diteruskan ke
  `127.0.0.1:8080` lewat `vite.config.ts`.

## Alur request

```
client -> routes -> middleware -> handler -> service -> repository -> GORM -> PostgreSQL
```

Aturan yang dipegang sejak awal:

1. Handler tidak menyentuh database, hanya memanggil service.
2. Service tidak menerima `*gin.Context`, jadi bisa dites tanpa HTTP.
3. Repository yang tahu query, bukan handler.
4. Response ke client lewat `internal/response`, supaya bentuknya konsisten.
5. Detail error database dicatat di server, tidak dikirim ke client.
6. Batas ukuran body dipasang di grup `/api/v1`, sebelum handler membaca isinya.

## Keamanan

- Password disimpan sebagai Argon2id dengan salt acak. Login memakai pesan yang sama untuk email tidak terdaftar dan password salah.
- Token JWT HS256 memeriksa algoritma, issuer, waktu terbit, dan waktu kedaluwarsa. Pengguna dimuat ulang dari database pada setiap request, jadi akun nonaktif langsung ditolak.
- Login dibatasi 10 percobaan per menit per IP; seluruh `/api/v1` dibatasi 240 request per menit per IP. Kelebihan mengembalikan `429` dan header `Retry-After`.
- Respons API memakai `Content-Security-Policy: default-src 'none'`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, dan `Cache-Control: no-store`. HSTS hanya aktif saat `APP_ENV=production`.
- Body request dibatasi 1 MB; server memakai `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, dan `MaxHeaderBytes`.
- Tidak ada CORS terbuka. Frontend memakai origin yang sama atau proxy Vite.
- API hanya memercayai alamat koneksi langsung (`SetTrustedProxies(nil)`), supaya `X-Forwarded-For` tidak bisa dipalsukan untuk melewati rate limit. Kalau API diletakkan di balik reverse proxy, daftarkan alamat proxy itu di `cmd/api/main.go`; tanpa itu semua klien terlihat memakai IP proxy yang sama.
- Token frontend disimpan di `localStorage`. Ini membuat token terbaca oleh JavaScript jika ada XSS. Untuk produksi, sajikan frontend dengan CSP ketat dan pertimbangkan cookie `HttpOnly` beserta proteksi CSRF sebagai langkah berikutnya.

## Catatan Windows

- Simpan `.env` tanpa BOM. PowerShell 5.1 menambahkan BOM pada `Set-Content -Encoding utf8`,
  dan godotenv akan gagal membaca file itu. Kalau ragu, cek tiga byte pertama:
  harus `41 50 50` (teks `APP`), bukan `EF BB BF`.
- Kalau `go` menolak menulis cache karena `Access is denied`, arahkan `GOPATH`
  ke folder yang bisa ditulis, misalnya `%LOCALAPPDATA%\go`.

## Langkah berikutnya

Sesuai roadmap PRD:

1. ~~Fase 2: model, DTO, repository, service, dan CRUD kategori serta produk.~~
2. ~~Fase 3: migration dan constraint database.~~
3. ~~Fase 4: login, JWT, role, middleware otorisasi.~~
4. ~~Fase 5: stok masuk, penyesuaian, riwayat pergerakan stok.~~
   Dibatalkan atas permintaan: stok dihapus dari produk.
5. ~~Fase 6: checkout dengan transaksi database dan row locking.~~
6. ~~Fase 7: riwayat transaksi dan laporan harian.~~
7. Fase 8: test dan dokumentasi Swagger.
8. Fase 9: Docker image untuk aplikasi.
