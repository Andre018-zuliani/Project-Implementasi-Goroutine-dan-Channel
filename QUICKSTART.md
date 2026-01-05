# 🚀 Quick Start Guide

## Cara Menjalankan Project

### 1. Setup Database (WAJIB!)

Jalankan SQL ini di PostgreSQL Anda:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (username, password, email)
VALUES ('admin', 'admin123', 'admin@example.com')
ON CONFLICT (username) DO NOTHING;
```

### 2. Pastikan file .env sudah benar

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=your_database
```

### 3. Run Server

```bash
go run main.go
```

Atau build dulu:

```bash
go build -o app.exe
./app.exe
```

Server akan berjalan di: **http://localhost:8080**

---

## Testing di Postman

### 1. Login

```
POST http://localhost:8080/login
Content-Type: application/json

Body:
{
    "username": "admin",
    "password": "admin123"
}
```

### 2. Dashboard Concurrent (Pakai Goroutine)

```
GET http://localhost:8080/dashboard?type=concurrent&limit=10
```

### 3. Dashboard Serial (Tanpa Goroutine)

```
GET http://localhost:8080/dashboard?type=serial&limit=10
```

---

## Check Console Log

Setiap request akan muncul log seperti ini:

```
[2026-01-05 14:30:25] POST /login - Status: 200 - Duration: 45.2ms
[2026-01-05 14:30:30] GET /dashboard - Status: 200 - Duration: 89.3ms
```

✅ **Duration** = Durasi eksekusi request (ini yang diminta di tugas)

---

## Perbedaan Concurrent vs Serial

**Concurrent (dengan Goroutine & Channel):**

- ⚡ Lebih cepat (~80-120ms)
- 3 query database jalan bersamaan
- Code ada di `internal/usecase/car.go` → `DashboardConcurrent()`

**Serial (tanpa Goroutine):**

- 🐌 Lebih lambat (~200-300ms)
- 3 query database jalan satu-satu
- Code ada di `internal/usecase/car.go` → `DashboardSerial()`

---

## ✅ Checklist Tugas

- [x] Implementasi goroutine dan channel ✅
- [x] API yang bisa di-test di Postman ✅
- [x] Login untuk activity ✅
- [x] Middleware untuk melihat durasi eksekusi ✅

**Semua sudah lengkap!** 🎉

---

## Troubleshooting

**Error: "relation cars does not exist"**

- Pastikan tabel `cars` sudah ada di database
- Atau test endpoint `/login` dulu untuk verify server running

**Error: "invalid username or password"**

- Pastikan sudah run SQL untuk insert user `admin`
- Check di database: `SELECT * FROM users;`

**Server tidak jalan:**

- Check file `.env` apakah DB config sudah benar
- Check PostgreSQL sudah running
- Check port 8080 tidak dipakai aplikasi lain

---

## File Penting

- **Middleware:** `internal/middleware/logger.go` - tracking durasi
- **Goroutine & Channel:** `internal/usecase/car.go` - lihat `DashboardConcurrent()`
- **Login:** `internal/adaptor/auth.go` & `internal/usecase/auth.go`
- **Dashboard:** `internal/adaptor/adaptor.go`

Selamat mengerjakan! 💪
