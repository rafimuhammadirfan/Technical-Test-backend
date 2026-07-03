# Technical Test Backend - Skilltest Erajaya

Projek ini adalah REST API berbasis **Go (Golang)** yang dirancang untuk menangani operasi CRUD produk dan transaksi pembelian (*purchase*) dengan beban concurrency tinggi secara efisien. 

Sistem ini menerapkan arsitektur **Fast-Path Memory Caching** menggunakan **Redis** untuk pengecekan dan pengurangan stok yang cepat di memori, dikombinasikan dengan **ActiveMQ (STOMP Protocol)** sebagai Message Broker untuk memperbarui database secara asinkron guna menghindari bottleneck IO pada database utama (**PostgreSQL**).

---

## ⚡ Fitur Utama

- **CRUD Produk Lengkap**: Kelola produk dengan validasi SKU dan ID yang unik.
- **Sinkronisasi Otomatis**: Saat server dinyalakan, sisa stok dari database PostgreSQL otomatis diselaraskan ke dalam Redis.
- **Transaksi Beban Tinggi & Aman (Race-Condition Free)**: Pengurangan stok atomis menggunakan Redis `DecrBy` untuk mencegah masalah *overselling* (stok habis tapi masih terjual).
- **Pemrosesan Asinkron**: Proses order pembelian dikirim ke antrean pesan ActiveMQ dan langsung memberikan respon `202 Accepted` ke pengguna.
- **Rollback Otomatis**: Kembalikan reservasi stok di Redis secara otomatis apabila terjadi kegagalan sistem saat menerbitkan pesan antrean atau saat eksekusi query ke database PostgreSQL.
- **Stress Test**: Naskah stress test terintegrasi menggunakan `k6`.

---

## 🏗️ Struktur Arsitektur & Folder

Alur data dan interaksi komponen dapat diakses secara detail pada dokumentasi diagram alur:
* **[project_flow.md](file:///C:/Users/rafim/.gemini/antigravity/brain/3d7049de-c6f8-4533-8a18-1972d05e279b/project_flow.md)** (Dapat dibuka pada viewer agent)

### Struktur Direktori Projek:
```text
├── internal/
│   ├── config/       # Pemuatan file .env dan inisialisasi koneksi (Redis & ActiveMQ)
│   ├── db/           # Inisialisasi koneksi pool PostgreSQL
│   ├── handler/      # HTTP handlers (Gin Controller)
│   ├── logger/       # Utilitas pencatatan log (Logger)
│   ├── messaging/    # ActiveMQ client (Publisher & Consumer background worker)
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

Jalankan skrip SQL berikut di database PostgreSQL Anda untuk membuat tabel yang dibutuhkan:

```sql
CREATE TABLE products (
    id VARCHAR(255) PRIMARY KEY,
    sku VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    qty INT NOT NULL DEFAULT 0,
    price NUMERIC(15, 2) NOT NULL DEFAULT 0.00
);

-- Tambahkan indeks pada kolom SKU untuk mempercepat pencarian data
CREATE INDEX idx_products_sku ON products (sku);
```

---

## 🔧 Konfigurasi Environment (`.env`)

Buat berkas bernama `.env` di direktori utama projek ini dan sesuaikan nilainya:

```ini
# Server Port
APP_PORT=8080

# Database Configuration (PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=Skilltest_erajaya
DB_SSL_MODE=disable

# Redis Cache Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=redis123
REDIS_DB=0

# ActiveMQ Configuration (STOMP Protocol)
ACTIVEMQ_HOST=localhost
ACTIVEMQ_PORT=61616
ACTIVEMQ_USER=artemis
ACTIVEMQ_PASSWORD=artemis
ACTIVEMQ_QUEUE=queue.purchase
```

*Catatan: Port default konektor STOMP ActiveMQ biasanya adalah `61613`, sedangkan port untuk Artemis default console/core adalah `61616`. Sesuaikan port `ACTIVEMQ_PORT` sesuai setup instance Anda.*

---

## 🚀 Cara Menjalankan Aplikasi

1. Unduh dan pasang dependensi Go:
   ```bash
   go mod tidy
   ```

2. Jalankan aplikasi:
   ```bash
   go run main.go
   ```

3. Server akan berjalan di alamat `http://localhost:8080` (sesuai konfigurasi `.env`).

---

## 📡 Spesifikasi API Endpoints

Semua endpoint API diawali dengan prefiks `/products`.

| Method | Endpoint | Deskripsi | Status Respon |
| :--- | :--- | :--- | :--- |
| **POST** | `/products/` | Menambahkan produk baru | `201 Created` |
| **GET** | `/products/` | Mendapatkan semua daftar produk | `200 OK` |
| **GET** | `/products/:sku` | Mendapatkan info detail produk berdasarkan SKU | `200 OK` |
| **PUT** | `/products/:sku` | Memperbarui info produk berdasarkan SKU | `200 OK` |
| **DELETE** | `/products/:sku` | Menghapus produk berdasarkan SKU | `200 OK` |
| **POST** | `/products/:sku/purchase` | Membeli produk (Asinkron) | `202 Accepted` |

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
  "id": "prod-001",
  "sku": "a111",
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
*Respon Sukses:*
```json
{
  "message": "Order sedang diproses"
}
```

---

## 📊 Pengujian Beban (Stress Test)

Anda dapat menguji kekuatan API terhadap race condition menggunakan **k6** dengan berkas `stress_test.js` yang disediakan:

1. Pastikan produk dengan SKU `a111` sudah terdaftar di database dengan stok yang cukup.
2. Jalankan perintah stress test berikut:
   ```bash
   k6 run stress_test.js
   ```

Naskah pengujian tersebut akan menjalankan simulasi **100 virtual users (VUs)** secara bersamaan yang melakukan request berulang kali untuk membuktikan keandalan pengurangan stok tanpa kegagalan race condition.
