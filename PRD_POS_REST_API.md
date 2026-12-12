# Product Requirements Document (PRD)

## Point of Sale (POS) REST API --- Single Store

**Versi dokumen:** 1.0\
**Status:** Draft awal / baseline pengembangan\
**Tanggal:** 12 Desember 2026

------------------------------------------------------------------------

## 1. Ringkasan Produk

Point of Sale (POS) REST API adalah backend untuk mendukung operasional
kasir pada satu toko retail. Sistem menyediakan API untuk pengelolaan
pengguna, produk, kategori, persediaan, transaksi penjualan, pembayaran
tunai, dan laporan penjualan.

Proyek dikembangkan sebagai aplikasi backend-first. Pada tahap awal, API
akan diuji menggunakan Postman. Frontend dapat dibuat secara terpisah
setelah kebutuhan backend inti terpenuhi.

### 1.1 Tujuan Produk

-   Menyediakan backend kasir yang dapat digunakan oleh beberapa
    pengguna dalam satu toko.
-   Mengelola data produk, kategori, dan persediaan secara terstruktur.
-   Memproses transaksi penjualan dengan perhitungan yang dilakukan di
    sisi backend.
-   Menjaga konsistensi data penjualan, pembayaran, dan stok.
-   Menjadi proyek pembelajaran REST API menggunakan Golang dan Gin
    dengan praktik pengembangan backend yang baik.

### 1.2 Sasaran Pengguna

  -----------------------------------------------------------------------
  Pengguna                            Tanggung jawab utama
  ----------------------------------- -----------------------------------
  Owner                               Mengelola operasional sistem,
                                      pengguna, dan melihat laporan

  Admin                               Mengelola produk, kategori, serta
                                      persediaan

  Cashier                             Melakukan transaksi penjualan dan
                                      melihat transaksi sesuai izin
  -----------------------------------------------------------------------

Nama role dan hak akses harus didefinisikan secara konsisten. Untuk
versi awal, satu pengguna memiliki satu role.

------------------------------------------------------------------------

## 2. Ruang Lingkup

### 2.1 Termasuk dalam MVP

1.  Autentikasi pengguna.
2.  Pengelolaan pengguna dan role.
3.  Pengelolaan kategori produk.
4.  Pengelolaan produk.
5.  Pencatatan stok masuk dan penyesuaian stok.
6.  Pembuatan transaksi penjualan.
7.  Pembayaran tunai.
8.  Riwayat dan detail transaksi.
9.  Laporan penjualan harian sederhana.
10. Validasi input, penanganan error, dan pengujian API.

### 2.2 Tidak Termasuk dalam MVP

Fitur berikut sengaja ditunda agar ruang lingkup proyek tetap sesuai
untuk pemula:

-   Multi-store atau multi-branch.
-   Multi-tenant.
-   Integrasi payment gateway sungguhan.
-   Pembayaran kartu, QRIS, dan e-wallet secara langsung.
-   Sinkronisasi dengan perangkat kasir atau printer struk.
-   Aplikasi mobile dan frontend web.
-   Program loyalitas pelanggan dan poin.
-   Pengelolaan supplier dan purchase order.
-   Akuntansi lengkap dan perpajakan kompleks.
-   Microservices dan distributed architecture.

Fitur di luar MVP dapat dipertimbangkan setelah alur utama berjalan
stabil.

------------------------------------------------------------------------

## 3. Teknologi dan Arsitektur

### 3.1 Technology Stack

  Komponen             Teknologi
  -------------------- ---------------------------------------------------
  Bahasa pemrograman   Go (Golang)
  HTTP framework       Gin
  Database             PostgreSQL
  ORM                  GORM
  PostgreSQL driver    PostgreSQL driver yang kompatibel dengan GORM
  Authentication       JWT
  Password hashing     Argon2id
  Validation           go-playground/validator atau validasi terstruktur
  API documentation    Swagger / Swaggo
  API testing          Postman
  Automated testing    Go testing
  Containerization     Docker
  Version control      Git dan GitHub

Versi dependensi harus ditetapkan dan dicatat di `go.mod`. Hindari
menggunakan versi tidak stabil tanpa alasan.

### 3.2 Arsitektur

Proyek menggunakan **Layered Architecture**. Alur umum request:

`Client → Gin Router/Middleware → Handler → Service → Repository → PostgreSQL`

Tanggung jawab layer:

  -----------------------------------------------------------------------
  Layer                               Tanggung jawab
  ----------------------------------- -----------------------------------
  Routes                              Mendaftarkan endpoint dan
                                      middleware

  Handler                             Membaca request, memanggil service,
                                      dan membentuk HTTP response

  Service                             Menjalankan aturan bisnis dan
                                      mengatur alur proses

  Repository                          Menjalankan operasi database

  Model                               Merepresentasikan entitas database

  DTO                                 Mendefinisikan bentuk request dan
                                      response API

  Middleware                          Menangani autentikasi, otorisasi,
                                      dan kebutuhan lintas endpoint
  -----------------------------------------------------------------------

Handler tidak boleh menampung business logic transaksi. Service tidak
seharusnya bergantung pada detail HTTP Gin. Operasi database dilakukan
melalui repository atau abstraksi yang sesuai.

### 3.3 Struktur Direktori Awal

``` text
pos-api/
├── cmd/
│   └── api/
│       └── main.go
├── config/
│   └── database.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
│   ├── dto/
│   ├── middleware/
│   └── routes/
├── migrations/
├── docs/
├── tests/
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

Struktur ini merupakan titik awal, bukan aturan untuk membuat banyak
file kosong. Folder dan file ditambahkan ketika modul terkait mulai
dikerjakan.

------------------------------------------------------------------------

## 4. Kebutuhan Fungsional

### FR-01 --- Autentikasi

-   Pengguna dapat login menggunakan email dan password.
-   Password disimpan dalam bentuk hash, bukan plaintext.
-   API menerbitkan access token JWT setelah autentikasi berhasil.
-   Endpoint yang dilindungi harus memverifikasi token.
-   Pengguna nonaktif tidak dapat login.
-   Respons login tidak boleh membocorkan apakah password atau email
    tertentu yang salah secara berlebihan.

**Di luar MVP:** mekanisme refresh token dan logout dengan pencabutan
token dapat ditambahkan setelah kebutuhan dasar selesai. Logout pada JWT
stateless perlu strategi pencabutan token jika token harus langsung
tidak berlaku.

### FR-02 --- Manajemen Pengguna dan Role

-   Owner dapat melihat dan mengelola pengguna.
-   Owner dapat menetapkan role pengguna.
-   Admin dan cashier hanya dapat melakukan tindakan sesuai izin.
-   Email pengguna harus unik.
-   Pengguna dapat dinonaktifkan tanpa menghapus histori transaksi.

### FR-03 --- Manajemen Kategori

-   Pengguna berizin dapat membuat kategori.
-   Pengguna berizin dapat melihat daftar dan detail kategori.
-   Pengguna berizin dapat memperbarui kategori.
-   Kategori yang masih digunakan produk tidak boleh dihapus secara
    sembarangan.
-   Nama kategori harus divalidasi dan memiliki aturan keunikan yang
    konsisten.

### FR-04 --- Manajemen Produk

-   Pengguna berizin dapat menambah, melihat, memperbarui, dan
    menonaktifkan produk.
-   Setiap produk memiliki SKU unik.
-   Produk memiliki nama, kategori, harga jual, dan jumlah stok.
-   Harga tidak boleh bernilai negatif.
-   Stok tidak boleh negatif.
-   Produk yang sudah digunakan dalam transaksi historis sebaiknya
    dinonaktifkan, bukan dihapus permanen.

### FR-05 --- Manajemen Persediaan

-   Pengguna berizin dapat mencatat stok masuk.
-   Sistem mencatat penyesuaian stok dengan alasan.
-   Setiap pergerakan stok mencatat produk, jumlah, jenis pergerakan,
    pengguna, waktu, dan catatan.
-   Perubahan stok dan pencatatan inventory movement harus berhasil atau
    gagal sebagai satu kesatuan.
-   Perubahan stok tidak boleh dilakukan tanpa jejak audit.

Untuk MVP, jenis pergerakan minimal adalah `IN`, `OUT`, dan
`ADJUSTMENT`. Pengurangan stok akibat penjualan harus tercatat dan
terkait dengan transaksi penjualan.

### FR-06 --- Transaksi Penjualan

-   Cashier dapat membuat transaksi penjualan.
-   Satu transaksi dapat berisi beberapa produk.
-   Client mengirimkan ID produk dan kuantitas, bukan menentukan harga
    final.
-   Backend mengambil harga produk dari database.
-   Backend memeriksa status produk dan ketersediaan stok.
-   Backend menghitung subtotal setiap item dan total transaksi.
-   Sistem menyimpan snapshot nama/SKU dan harga produk pada item
    transaksi agar histori tetap akurat ketika data produk berubah.
-   Nomor invoice harus unik.
-   Transaksi yang berhasil tidak boleh dihapus secara fisik.

### FR-07 --- Pembayaran Tunai

-   MVP mendukung pembayaran tunai.
-   Backend memvalidasi bahwa jumlah uang yang diterima mencukupi total
    transaksi.
-   Sistem menghitung uang kembalian di backend.
-   Pembayaran, transaksi, detail item, dan pengurangan stok harus
    konsisten.
-   Jika salah satu langkah gagal, seluruh perubahan dalam proses
    checkout harus di-rollback.

### FR-08 --- Riwayat Transaksi

-   Pengguna berizin dapat melihat daftar transaksi.
-   Pengguna dapat melihat detail transaksi berdasarkan ID.
-   Daftar transaksi mendukung pagination dan filter tanggal.
-   Akses data transaksi mengikuti role dan kebijakan toko.
-   Detail transaksi menampilkan item, kuantitas, harga snapshot, total,
    pembayaran, kasir, dan waktu transaksi.

### FR-09 --- Laporan Penjualan

-   Owner dan role yang diberi izin dapat melihat ringkasan penjualan
    harian.
-   Laporan minimal memuat jumlah transaksi dan total penjualan.
-   Rentang tanggal menggunakan zona waktu toko yang ditetapkan.
-   Angka laporan harus berasal dari transaksi yang memenuhi status
    final/berhasil, bukan transaksi yang gagal atau dibatalkan.

------------------------------------------------------------------------

## 5. Business Rules

Aturan berikut wajib diterapkan pada service dan dijaga oleh constraint
database jika memungkinkan.

1.  Harga produk selalu ditentukan oleh backend berdasarkan data produk.
2.  Produk tidak dapat dijual jika tidak aktif.
3.  Kuantitas item harus bilangan bulat positif.
4.  Stok tidak boleh menjadi negatif.
5.  Pembayaran tunai harus sama dengan atau lebih besar dari total
    transaksi.
6.  Uang kembalian dihitung oleh backend.
7.  Transaksi, item transaksi, pembayaran, pengurangan stok, dan
    inventory movement harus konsisten.
8.  Checkout harus menggunakan database transaction PostgreSQL.
9.  Proses checkout harus menangani permintaan bersamaan agar stok tidak
    terjual melebihi jumlah tersedia.
10. Histori transaksi harus tetap benar walaupun nama, SKU, atau harga
    produk berubah setelah transaksi.
11. Produk dan pengguna yang memiliki histori terkait tidak dihapus
    permanen tanpa kebijakan yang jelas.
12. Setiap perubahan persediaan harus memiliki catatan pergerakan stok.

### 5.1 Konsistensi Checkout

Proses checkout minimal harus melakukan langkah berikut dalam satu
database transaction:

1.  Memvalidasi payload dan daftar item.
2.  Mengambil data produk dari database.
3.  Mengunci baris produk yang relevan atau menggunakan strategi
    concurrency control yang tepat.
4.  Memastikan produk aktif dan stok mencukupi.
5.  Menghitung harga item dan total dari data database.
6.  Memvalidasi pembayaran.
7.  Membuat record penjualan.
8.  Membuat record item penjualan dengan snapshot data produk.
9.  Membuat record pembayaran.
10. Mengurangi stok dan membuat inventory movement.
11. Commit transaksi database.

Jika ada langkah yang gagal, lakukan rollback. Strategi penguncian harus
konsisten untuk mengurangi risiko deadlock. Pengujian perlu mencakup dua
checkout bersamaan yang memperebutkan stok terbatas.

------------------------------------------------------------------------

## 6. Rancangan Data Awal

MVP menggunakan delapan tabel utama berikut. Kolom final, constraint,
index, dan migration akan ditentukan saat tahap database design.

### 6.1 `roles`

  Kolom        Tujuan
  ------------ -------------------------------------------
  id           Primary key
  name         Nama role, misalnya owner, admin, cashier
  created_at   Waktu pembuatan
  updated_at   Waktu perubahan

### 6.2 `users`

  Kolom           Tujuan
  --------------- ----------------------
  id              Primary key
  role_id         Foreign key ke roles
  name            Nama pengguna
  email           Email unik
  password_hash   Hash password
  is_active       Status akun
  created_at      Waktu pembuatan
  updated_at      Waktu perubahan

### 6.3 `categories`

  Kolom         Tujuan
  ------------- --------------------
  id            Primary key
  name          Nama kategori
  description   Deskripsi opsional
  created_at    Waktu pembuatan
  updated_at    Waktu perubahan

### 6.4 `products`

  Kolom         Tujuan
  ------------- ---------------------------
  id            Primary key
  category_id   Foreign key ke categories
  name          Nama produk
  sku           SKU unik
  price         Harga jual
  stock         Stok saat ini
  is_active     Status produk
  created_at    Waktu pembuatan
  updated_at    Waktu perubahan

### 6.5 `sales`

  Kolom            Tujuan
  ---------------- ------------------------------
  id               Primary key
  user_id          Kasir yang membuat transaksi
  invoice_number   Nomor invoice unik
  total            Total transaksi
  status           Status transaksi
  created_at       Waktu transaksi

### 6.6 `sale_items`

  Kolom          Tujuan
  -------------- -----------------------
  id             Primary key
  sale_id        Foreign key ke sales
  product_id     Referensi produk
  product_name   Snapshot nama produk
  product_sku    Snapshot SKU
  quantity       Jumlah item
  unit_price     Snapshot harga satuan
  subtotal       Snapshot subtotal

### 6.7 `payments`

  Kolom            Tujuan
  ---------------- ----------------------
  id               Primary key
  sale_id          Foreign key ke sales
  payment_method   Untuk MVP: cash
  amount_paid      Uang yang diterima
  change_amount    Uang kembalian
  paid_at          Waktu pembayaran

### 6.8 `inventory_movements`

  -----------------------------------------------------------------------
  Kolom                               Tujuan
  ----------------------------------- -----------------------------------
  id                                  Primary key

  product_id                          Produk terkait

  user_id                             Pengguna yang melakukan perubahan

  sale_id                             Referensi transaksi, nullable untuk
                                      perubahan non-penjualan

  type                                IN, OUT, atau ADJUSTMENT

  quantity                            Jumlah perubahan

  notes                               Alasan atau keterangan

  created_at                          Waktu perubahan
  -----------------------------------------------------------------------

### 6.9 Catatan Desain Database

-   Gunakan `NUMERIC`/`DECIMAL` untuk nilai uang, bukan floating point.
-   Gunakan constraint `UNIQUE` untuk email, SKU, dan nomor invoice.
-   Gunakan foreign key untuk menjaga integritas relasi.
-   Tentukan kebijakan `ON DELETE` secara eksplisit.
-   Gunakan `TIMESTAMPTZ` untuk waktu dan tetapkan zona waktu
    operasional toko.
-   Pertimbangkan `CHECK` constraint untuk harga, kuantitas, dan stok.
-   Untuk nilai stok yang dapat berubah bersamaan, gunakan locking atau
    update bersyarat agar tidak terjadi overselling.
-   Kolom snapshot pada `sale_items` diperlukan untuk menjaga histori
    transaksi.

------------------------------------------------------------------------

## 7. API Requirements

Base URL lokal: `http://localhost:<PORT>/api/v1`

Endpoint awal:

  ----------------------------------------------------------------------------------------
  Method            Endpoint                   Fungsi                    Akses awal
  ----------------- -------------------------- ------------------------- -----------------
  POST              `/auth/login`              Login                     Public

  GET               `/users`                   Daftar pengguna           Owner

  POST              `/users`                   Membuat pengguna          Owner

  GET               `/categories`              Daftar kategori           Authenticated

  POST              `/categories`              Membuat kategori          Owner/Admin

  PUT               `/categories/:id`          Memperbarui kategori      Owner/Admin

  DELETE            `/categories/:id`          Menonaktifkan/menghapus   Owner/Admin
                                               kategori sesuai aturan    

  GET               `/products`                Daftar produk             Authenticated

  GET               `/products/:id`            Detail produk             Authenticated

  POST              `/products`                Membuat produk            Owner/Admin

  PUT               `/products/:id`            Memperbarui produk        Owner/Admin

  DELETE            `/products/:id`            Menonaktifkan produk      Owner/Admin

  POST              `/inventory/stock-in`      Mencatat stok masuk       Owner/Admin

  POST              `/inventory/adjustments`   Penyesuaian stok          Owner/Admin

  POST              `/sales`                   Checkout/penjualan        Cashier

  GET               `/sales`                   Daftar transaksi          Sesuai izin

  GET               `/sales/:id`               Detail transaksi          Sesuai izin

  GET               `/reports/daily`           Laporan harian            Owner/role
                                                                         berizin
  ----------------------------------------------------------------------------------------

Daftar ini adalah rancangan awal. Nama endpoint, akses, status
transaksi, dan perilaku penghapusan harus dikonfirmasi sebelum
implementasi.

### 7.1 Konvensi API

-   Gunakan JSON untuk request dan response.
-   Gunakan HTTP method sesuai semantik operasi.
-   Gunakan status code yang tepat, misalnya `200`, `201`, `400`, `401`,
    `403`, `404`, `409`, dan `500`.
-   Validasi payload di backend.
-   Gunakan pagination untuk daftar data.
-   Jangan mengirim password hash dalam response.
-   Gunakan format response dan error yang konsisten.
-   Jangan mengungkap detail internal database atau stack trace kepada
    client.

Contoh response sukses:

``` json
{
  "success": true,
  "message": "Product retrieved successfully",
  "data": {
    "id": 1,
    "name": "Mineral Water",
    "sku": "DRK-001",
    "price": "5000.00",
    "stock": 25
  }
}
```

Contoh response error:

``` json
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    {
      "field": "quantity",
      "message": "must be greater than zero"
    }
  ]
}
```

Format di atas merupakan contoh kontrak. Implementasi final harus
menggunakan satu konvensi konsisten di seluruh endpoint.

------------------------------------------------------------------------

## 8. Non-Functional Requirements

### 8.1 Security

-   Password tidak boleh disimpan dalam plaintext.
-   Gunakan Argon2id dengan parameter yang sesuai dan dapat
    dikonfigurasi.
-   JWT harus diverifikasi, memiliki masa berlaku, dan menggunakan
    secret yang aman.
-   Secret dan kredensial database disimpan melalui environment
    variable, bukan di Git.
-   Terapkan authorization di sisi backend untuk setiap endpoint yang
    dilindungi.
-   Validasi semua input dari client.
-   Gunakan query parameter yang aman melalui ORM atau parameterized
    query.
-   Batasi ukuran request dan pertimbangkan rate limiting pada endpoint
    autentikasi.
-   Jangan mencatat password, token, atau data sensitif ke log.
-   Gunakan HTTPS ketika aplikasi di-deploy ke lingkungan yang dapat
    diakses melalui jaringan publik.

### 8.2 Reliability dan Data Integrity

-   Checkout harus atomic.
-   Kegagalan satu bagian checkout harus membatalkan seluruh perubahan.
-   Stok tidak boleh negatif.
-   Nomor invoice harus unik.
-   Constraint database digunakan sebagai lapisan perlindungan tambahan.
-   Operasi yang berpotensi dijalankan ulang perlu mempertimbangkan
    idempotency, terutama jika kelak client melakukan retry checkout.

### 8.3 Maintainability

-   Terapkan pemisahan handler, service, dan repository.
-   Hindari business logic di `main.go` dan handler.
-   Gunakan konfigurasi melalui environment variable.
-   Gunakan migration yang dapat dilacak.
-   Terapkan format kode Go (`gofmt`).
-   Buat test untuk business logic penting.

### 8.4 Observability

-   Aplikasi menyediakan health endpoint.
-   Log memuat informasi operasional yang berguna tanpa membocorkan
    rahasia.
-   Error internal dicatat di server dan dikembalikan sebagai pesan aman
    kepada client.

------------------------------------------------------------------------

## 9. Kriteria Penerimaan MVP

MVP dianggap selesai jika:

1.  Aplikasi dapat dijalankan secara lokal.
2.  Aplikasi dapat terhubung ke PostgreSQL.
3.  Pengguna dapat login dan menerima JWT.
4.  Endpoint terlindungi menolak request tanpa token yang valid.
5.  Role membatasi akses sesuai kebijakan.
6.  Owner/Admin dapat mengelola kategori dan produk.
7.  Sistem dapat mencatat stok masuk dan penyesuaian stok.
8.  Cashier dapat membuat transaksi dengan beberapa produk.
9.  Backend menghitung harga dan total transaksi.
10. Sistem menolak transaksi ketika stok tidak mencukupi.
11. Sistem memvalidasi pembayaran tunai dan menghitung kembalian.
12. Checkout menyimpan transaksi, item, pembayaran, dan perubahan stok
    secara konsisten.
13. Kegagalan checkout menyebabkan rollback.
14. Riwayat transaksi dapat ditampilkan.
15. Laporan penjualan harian menampilkan data transaksi berhasil.
16. Endpoint inti memiliki pengujian.
17. Dokumentasi API tersedia.
18. Konfigurasi rahasia tidak masuk ke repository Git.

------------------------------------------------------------------------

## 10. Roadmap Pengembangan

  -----------------------------------------------------------------------
  Fase                    Fokus                   Hasil
  ----------------------- ----------------------- -----------------------
  1                       Project initialization  Go module, Gin,
                                                  konfigurasi, koneksi
                                                  PostgreSQL, health
                                                  check

  2                       Product & category      CRUD dan validasi

  3                       Database refinement     Relasi, constraint,
                                                  migration

  4                       Authentication & users  Login, JWT, role,
                                                  middleware

  5                       Inventory               Stok masuk,
                                                  penyesuaian, movement
                                                  history

  6                       Sales & checkout        Transaksi, pembayaran
                                                  tunai, atomic stock
                                                  update

  7                       History & reports       Riwayat dan laporan
                                                  harian

  8                       Testing & documentation Unit/integration test
                                                  dan Swagger

  9                       Deployment              Docker dan konfigurasi
                                                  deployment
  -----------------------------------------------------------------------

### Definition of Done untuk setiap fase

Sebuah fase dinyatakan selesai ketika:

-   Kebutuhan fase telah diimplementasikan.
-   Kode mengikuti tanggung jawab layer.
-   Validasi dan error handling tersedia.
-   Endpoint diuji menggunakan Postman atau automated test.
-   Tidak ada perubahan yang merusak fitur fase sebelumnya.
-   Perubahan dicatat dalam Git dengan commit yang jelas.
-   Dokumentasi diperbarui jika kontrak API berubah.

------------------------------------------------------------------------

## 11. Risiko dan Mitigasi

  -----------------------------------------------------------------------
  Risiko                              Mitigasi
  ----------------------------------- -----------------------------------
  Scope proyek melebar                Prioritaskan MVP dan tunda fitur
                                      non-esensial

  Business logic menumpuk di handler  Pindahkan aturan bisnis ke service

  Stok menjadi negatif                Gunakan transaction, row locking,
                                      dan constraint

  Harga transaksi berubah mengikuti   Simpan snapshot harga di sale_items
  harga produk terbaru                

  Akses endpoint tidak sesuai role    Terapkan middleware dan uji
                                      authorization

  Data checkout tidak konsisten       Gunakan transaksi database dan
                                      rollback

  Kredensial masuk ke Git             Gunakan `.env`, `.env.example`, dan
                                      `.gitignore`
  -----------------------------------------------------------------------

------------------------------------------------------------------------

## 12. Asumsi dan Keputusan yang Masih Perlu Dikonfirmasi

Dokumen ini menetapkan baseline proyek, tetapi beberapa detail bisnis
masih perlu diputuskan sebelum implementasi modul terkait:

1.  Apakah satu transaksi hanya mendukung satu metode pembayaran? MVP
    mengasumsikan satu pembayaran tunai per transaksi.
2.  Apakah transaksi dapat dibatalkan atau direfund? Belum termasuk MVP;
    jika ditambahkan, harus ada alur pembatalan dan pembalikan stok yang
    tercatat.
3.  Apakah pajak dan diskon diperlukan? Belum termasuk MVP agar
    kalkulasi awal lebih sederhana.
4.  Apakah produk memiliki barcode? Dapat ditambahkan sebagai atribut
    produk jika dibutuhkan.
5.  Zona waktu toko perlu ditetapkan. Untuk konteks Indonesia, zona
    waktu operasional harus dipilih secara eksplisit dan diterapkan
    konsisten.
6.  Kebijakan siapa yang boleh melihat seluruh riwayat transaksi perlu
    dipastikan.

Keputusan tersebut tidak menghalangi setup proyek dan pengerjaan CRUD
awal, tetapi harus diselesaikan sebelum fitur terkait dibuat.

------------------------------------------------------------------------

## 13. Langkah Implementasi Pertama

Mulai dari fase 1 dengan target kecil berikut:

-   Memeriksa instalasi Go.
-   Menyiapkan PostgreSQL melalui Docker.
-   Membuat project Go dan `go.mod`.
-   Memasang Gin dan GORM.
-   Membuat konfigurasi environment.
-   Membuat koneksi PostgreSQL.
-   Menambahkan endpoint `GET /health`.
-   Menguji endpoint dan koneksi database.

**Target fase pertama:** server Gin berjalan, PostgreSQL terhubung, dan
endpoint health check mengembalikan response JSON.

------------------------------------------------------------------------

## 14. Prinsip Pengembangan

Proyek ini dikerjakan sebagai proyek pembelajaran bertahap. Setiap
komponen harus dipahami sebelum menambahkan kompleksitas baru. Hindari
menyalin implementasi tanpa memahami alur request, tanggung jawab layer,
query database, dan aturan bisnisnya.

Fokus utama MVP adalah menghasilkan REST API POS single-store yang
konsisten, dapat diuji, aman pada kebutuhan dasarnya, dan mudah
dikembangkan lebih lanjut.