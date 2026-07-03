# Technical Test Backend - Skilltest Erajaya

Projek ini adalah REST API berbasis **Go (Golang)** yang dirancang khusus untuk menangani operasi CRUD produk dan transaksi pembelian (*purchase*) dengan tingkat concurrency tinggi secara efisien dan aman (*race-condition free*).

Sistem ini menerapkan arsitektur **Fast-Path Memory Caching** menggunakan **Redis** untuk pemeriksaan dan pengurangan stok yang cepat di memori, dikombinasikan dengan **ActiveMQ (STOMP Protocol)** sebagai Message Broker untuk memperbarui database secara asinkron guna menghindari bottleneck I/O pada database utama (**PostgreSQL**).

---

##  Arsitektur & Alur Data

Sebagai ganti diagram visual, berikut adalah penjelasan terstruktur mengenai komponen sistem dan bagaimana data mengalir di dalam aplikasi.

### 1. Komponen & Arsitektur Sistem
Aplikasi ini terbagi menjadi beberapa komponen utama yang saling berinteraksi:
*   **Client / Stress Test Client**: Mengirimkan request HTTP REST API ke server (misalnya permintaan CRUD produk atau transaksi pembelian).
*   **Gin Web Router (Aplikasi Go)**: Menerima request HTTP, menjalankan middleware pelacakan (*Request Tracing*), dan mengarahkan request ke handler yang sesuai.
*   **Handler & Service Layer**: Memproses logika bisnis. Handler membaca payload request, sedangkan Service mengoordinasikan interaksi antara repository PostgreSQL, Redis, dan pengiriman pesan ke ActiveMQ.
*   **Redis Cache (Fast-Path Memory)**: Menyimpan data stok produk secara *in-memory* dengan struktur kunci `stock:<sku>`. Berperan sebagai garda depan validasi stok yang super cepat.
*   **ActiveMQ Broker**: Berfungsi sebagai perantara pesan (*Message Broker*) menggunakan protokol STOMP. Antrean ini menampung antrean transaksi pembelian agar database tidak overload.
*   **Background MQ Consumer**: Goroutine latar belakang yang berjalan terus-menerus untuk mendengarkan antrean dari ActiveMQ dan memproses pembaruan data stok ke PostgreSQL secara asinkron.
*   **PostgreSQL Database**: Database relasional utama yang menyimpan data produk dan jumlah stok fisik secara permanen (*persistent storage*).

---

### 2. Alur Transaksi Pembelian (Purchase Flow)
Proses pembelian produk dibagi menjadi dua tahap utama untuk mengoptimalkan kecepatan respon dan menjaga integritas data:

#### Tahap 1: Pemrosesan Cepat (Synchronous - Memori & Antrean)
Tahap ini dilakukan secara sinkron saat client mengirimkan request HTTP. Tahap ini berfokus pada kecepatan respon dengan hanya berinteraksi dengan memori (Redis) dan antrean (ActiveMQ):
1.  **Request Masuk**: Client mengirim request `POST /products/:sku/purchase` dengan jumlah pembelian (`qty`).
2.  **Pemeriksaan Awal (Redis Get)**: Sistem memeriksa stok terkini di Redis. Jika stok Redis kurang dari `qty`, server langsung mengembalikan respon `400 Bad Request` dengan pesan `"stock habis"`.
3.  **Pengurangan Stok Atomis (Redis DecrBy)**: Jika stok di Redis mencukupi, sistem langsung mengurangi stok secara atomis menggunakan perintah `DecrBy`.
4.  **Validasi Balapan Concurrency**:
    *   Jika hasil pengurangan menghasilkan nilai negatif (`newStock < 0`), berarti telah terjadi balapan transaksi (*race condition*) di mana stok sebenarnya sudah habis namun terlewat saat pemeriksaan awal. Sistem mendeteksi ini, mengembalikan stok Redis menggunakan `IncrBy` (rollback), dan membalas dengan respon `400 Bad Request`.
    *   Jika hasil pengurangan bernilai positif atau nol (`newStock >= 0`), stok berhasil diamankan.
5.  **Pengiriman ke Antrean**:
    *   Sistem mempublikasikan pesan pembelian ke antrean ActiveMQ.
    *   **Jika gagal mengirim pesan**: Sistem secara otomatis mengembalikan stok Redis (`RestoreStock`) untuk mencegah kebocoran stok, lalu mengembalikan respon `500 Internal Server Error`.
    *   **Jika sukses mengirim pesan**: Server langsung mengirimkan respon sukses **`202 Accepted`** dengan pesan `"Order sedang diproses"`. Client tidak perlu menunggu database PostgreSQL selesai menulis data.

#### Tahap 2: Sinkronisasi Database (Asynchronous - Worker Latar Belakang)
Tahap ini berjalan di latar belakang secara asinkron tanpa memblokir respon HTTP pengguna:
1.  **Konsumsi Pesan**: Background Consumer mengambil pesan pembelian dari antrean ActiveMQ.
2.  **Pembaruan PostgreSQL**: Consumer menjalankan query pembaruan stok fisik di database PostgreSQL:
    `UPDATE products SET qty = qty - $1 WHERE sku = $2 AND qty >= $1`.
3.  **Mekanisme Penyelesaian**:
    *   **Jika Pembaruan Database Sukses**: Consumer mengirimkan sinyal `ACK` ke ActiveMQ untuk menghapus pesan dari antrean. Transaksi selesai.
    *   **Jika Pembaruan Database Gagal** (misalnya database mati atau data tidak sinkron): Consumer menangkap error tersebut, lalu mengirimkan perintah ke Redis untuk mengembalikan stok yang sebelumnya dikurangi (`RestoreStock`) agar status di memori tetap sinkron dengan database, kemudian mengirimkan `ACK` agar antrean tidak mengalami kebuntuan log.

---

## 🧠 Keputusan Desain & Kontrol Logika (Logic Control Decisions)

Beberapa keputusan arsitektural dan logika kontrol yang diimplementasikan dalam projek ini meliputi:

### 1. Pencegahan Race Condition dengan Operasi Atomis Redis
Pada tingkat beban request yang tinggi, pengecekan stok biasa (`if stock >= qty`) dapat mengalami *race condition* jika beberapa thread/proses membaca nilai stok yang sama secara bersamaan sebelum nilai tersebut diperbarui (menyebabkan stok habis tetapi tetap terjual/ *overselling*).
- **Penyelesaian**: menggunakan fungsi `DecrBy` dari Redis yang merupakan **operasi atomis tunggal**.
- **Logika Kontrol**: 
  1. Pertama, lakukan pengecekan cepat menggunakan `GetStock` untuk menghindari pemanggilan `DecrBy` jika stok sudah pasti habis.
  2. Panggil `DecrBy(qty)` untuk memotong stok. Redis menjamin nilai ini dikurangi secara aman.
  3. Cek hasil pengurangan (`newStock`). Jika `newStock < 0`, hal ini menunjukkan terjadinya balapan transaksi di mana stok sebenarnya tidak mencukupi. Sistem akan mendeteksi kondisi ini secara instan, memicu pengembalian stok melalui `IncrBy(qty)` (`RestoreStock`), dan mengembalikan error `"stock habis"` kepada pengguna.

### 2. Pemrosesan Asinkron Melalui ActiveMQ (STOMP Protocol)
Menulis langsung ke PostgreSQL dalam request thread HTTP sangat lambat karena adanya latensi I/O disk dan penguncian baris database (*row locking*).
- **Penyelesaian**: Menggunakan **ActiveMQ** dengan protokol STOMP sebagai broker pesan.
- **Logika Kontrol**: Begitu stok Redis berhasil dikurangi, pesan transaksi dikirim ke ActiveMQ dan API langsung merespons dengan HTTP Status **`202 Accepted`** kepada client. Proses penulisan ke database PostgreSQL diserahkan sepenuhnya secara asinkron kepada background worker.

### 3. Mekanisme Rollback Dua Tahap untuk Konsistensi Akhir (Eventual Consistency)
Sistem asinkron berpotensi mengalami inkonsistensi jika salah satu komponen di tengah alur mengalami kegagalan. Projek ini menerapkan mekanisme *double-rollback*:
- **Gagal Kirim MQ**: Jika stok di Redis berhasil dipotong tetapi sistem gagal mengirim pesan ke ActiveMQ (misalnya jaringan terputus), stok di Redis segera di-rollback (`RestoreStock`) sehingga stok tidak bocor/hilang.
- **Gagal Pembaruan Database**: Background worker mengonsumsi pesan dan mengeksekusi query:
  `UPDATE products SET qty = qty - $1 WHERE sku = $2 AND qty >= $1`.
  Jika pembaruan database gagal (misalnya karena database mati atau terjadi ketidaksinkronan data fisik), worker akan menangkap error tersebut dan secara otomatis memicu rollback stok di Redis (`RestoreStock`) guna menyelaraskan kembali status memori dengan database.

### 4. Sinkronisasi Stok Otomatis Saat Startup
Untuk memastikan Redis selalu membawa data terbaru dari PostgreSQL (terutama jika database diperbarui saat server mati atau Redis kehilangan persistensinya):
- **Logika Kontrol**: Pada startup aplikasi, fungsi `SyncStockToRedis` berjalan di awal sebelum web server menerima koneksi apa pun. Fungsi ini membaca stok seluruh produk dari PostgreSQL dan memperbarui entri Redis (`stock:<sku>`) dengan nilai terkini.

### 5. Pelacakan End-to-End dengan Trace ID
Mengidentifikasi bug dalam arsitektur asinkron (di mana log terbagi antara thread handler HTTP dan background worker) sangat menantang.
- **Penyelesaian**: Menggunakan Middleware Context Tracing.
- **Logika Kontrol**: Middleware Gin menghasilkan `trace_id` acak untuk setiap request masuk. Trace ID dimasukkan ke dalam Go `context.Context` dan dicatat di log HTTP. Saat mempublikasikan pesan ke ActiveMQ, Trace ID dimasukkan ke dalam payload JSON pesan. Ketika consumer membaca pesan, ia memulihkan Trace ID tersebut dan menggunakannya kembali di context log background worker. Hal ini memungkinkan pelacakan alur satu request yang sama dari API hingga ke penulisan database melalui satu Trace ID unik.

---

## 📁 Struktur Direktori Projek

```text
├── internal/
│   ├── config/       # Pemuatan file .env dan inisialisasi koneksi (Redis & ActiveMQ)
│   ├── db/           # Inisialisasi koneksi pool PostgreSQL (menggunakan pgxpool)
│   ├── handler/      # HTTP handlers (Gin Controller)
│   ├── logger/       # Utilitas pencatatan log (slog) dan Trace ID
│   ├── messaging/    # ActiveMQ client (Publisher & Consumer background worker)
│   ├── middleware/   # Middleware untuk request tracing (TraceID)
│   ├── model/        # Definisi struktur data model & struct request/response
│   ├── repository/   # Komunikasi data langsung ke Postgres dan Redis
│   ├── router/       # Inisialisasi router Gin dan pemetaan endpoint API
│   └── service/      # Logika bisnis utama (Product & Purchase logic)
├── logs/             # Lokasi berkas catatan log sistem
├── .env              # Konfigurasi Environment Variables
├── go.mod            # Manajemen dependensi Golang
├── main.go           # File entri utama aplikasi
└── stress_test.js    # Naskah stress test menggunakan k6
```

---

## ⚙️ Persyaratan Sistem (Prerequisites)

Sebelum menjalankan aplikasi, pastikan Anda telah memasang:
1. **Go** (versi 1.20+)
2. **PostgreSQL**
3. **Redis Server**
4. **Apache ActiveMQ** atau **ActiveMQ Artemis** (pastikan protokol **STOMP** aktif)
5. **k6** (opsional, untuk pengujian performa)

---

## 📁 Inisialisasi Database

Jalankan skrip SQL berikut di database PostgreSQL Anda untuk membuat tabel dan indeks yang diperlukan:

```sql
CREATE TABLE products (
    id VARCHAR(255) PRIMARY KEY,
    sku VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    qty INT NOT NULL DEFAULT 0,
    price NUMERIC(15, 2) NOT NULL DEFAULT 0.00
);

CREATE INDEX idx_products_sku ON products (sku);
```

---

## 🔧 Konfigurasi Environment (`.env`)

Salin berkas `.env.example` menjadi `.env` di direktori utama projek ini dan sesuaikan nilainya dengan konfigurasi infrastruktur Anda:


```



## 🚀 Cara Menjalankan Aplikasi

1. Unduh dan pasang dependensi Go:
   ```bash
   go mod tidy
   ```

2. Jalankan aplikasi:
   ```bash
   go run main.go
   ```

3. Server akan berjalan di alamat `http://localhost:8080` (atau sesuai konfigurasi `APP_PORT` di `.env`). Pada saat startup, server akan otomatis menyelaraskan data stok ke Redis dan menjalankan background consumer ActiveMQ.

---

## 📡 Spesifikasi API Endpoints

Semua endpoint API diawali dengan prefiks `/products`.

| Method | Endpoint | Deskripsi | Status Respon Sukses |
| :--- | :--- | :--- | :--- |
| **POST** | `/products/` | Menambahkan produk baru (stok disinkronkan ke Redis) | `201 Created` |
| **GET** | `/products/` | Mendapatkan semua daftar produk | `200 OK` |
| **GET** | `/products/:sku` | Mendapatkan info detail produk berdasarkan SKU | `200 OK` |
| **PUT** | `/products/:sku` | Memperbarui info produk (stok diperbarui di Redis) | `200 OK` |
| **DELETE** | `/products/:sku` | Menghapus produk (stok dihapus dari Redis) | `200 OK` |
| **POST** | `/products/:sku/purchase` | Membeli produk secara asinkron | `202 Accepted` |

### Payload Contoh Request:

#### 1. Buat Produk (`POST /products/`)
```json
{
  "id": "prod-001",
  "sku": "a111",
  "name": "Samsung Galaxy S24 Ultra",
  "qty": 1000,
  "price": 18999000.00
}
```

#### 2. Perbarui Produk (`PUT /products/:sku`)
```json
{
  "name": "Samsung Galaxy S24 Ultra Edition",
  "qty": 950,
  "price": 18500000.00
}
```

#### 3. Beli Produk (`POST /products/:sku/purchase`)
```json
{
  "qty": 1
}
```
*Respon Sukses (`202 Accepted`):*
```json
{
  "message": "Order berhasil diproses"
}
```
*Respon Gagal (Stok habis - `400 Bad Request`):*
```json
{
  "message": "stock habis"
}
```

---

## 📊 Pengujian Beban (Stress Test)

Anda dapat menguji kekuatan API terhadap race condition menggunakan **k6** dengan berkas `stress_test.js` yang disediakan:

1. Pastikan produk dengan SKU yang diinginkan sudah terdaftar di database dengan stok yang cukup (misal: 500 qty).
2. Jalankan perintah stress test berikut:
   ```bash
   k6 run stress_test.js
   ```

Naskah pengujian ini akan mensimulasikan **100 virtual users (VUs)** secara bersamaan yang melakukan request berulang kali (total 1000 request) untuk memverifikasi keandalan pengurangan stok dan memastikan tidak terjadi *overselling* (stok di database/Redis tidak boleh bernilai negatif dan harus terpotong secara akurat).
