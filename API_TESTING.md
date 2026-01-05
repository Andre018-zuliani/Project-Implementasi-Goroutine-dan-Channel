# API Testing Guide - Postman Collection

## Setup Database

Jalankan SQL di file `migrations/create_users_table.sql` untuk membuat tabel users dan data sample.

```sql
-- Atau jalankan langsung:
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

## Running the Application

```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

---

## API Endpoints

### 1. Login API

**Endpoint:** `POST http://localhost:8080/login`

**Headers:**

```
Content-Type: application/json
```

**Request Body:**

```json
{
  "username": "admin",
  "password": "admin123"
}
```

**Response Success (200):**

```json
{
  "success": true,
  "message": "Login successful",
  "user": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com"
  }
}
```

**Response Failed (401):**

```json
{
  "success": false,
  "message": "Invalid username or password"
}
```

---

### 2. Dashboard API (Concurrent)

**Endpoint:** `GET http://localhost:8080/dashboard`

**Query Parameters:**

- `limit` (optional, default: 10): Number of cars to fetch
- `type` (optional, default: "concurrent"): Execution type ("concurrent" or "serial")

**Example:**

```
GET http://localhost:8080/dashboard?limit=5&type=concurrent
```

**Response:**

```json
{
  "success": true,
  "data": {
    "TotalCars": 1000,
    "Stats": {
      "Min": 100000,
      "Max": 500000000,
      "Avg": 25000000
    },
    "Cars": [
      {
        "ID": 1000,
        "Brand": "Toyota",
        "Model": "Camry",
        "Year": 2023,
        "Price": 350000000,
        "Mileage": 5000,
        "Color": "Silver",
        "Condition": "New",
        "FirstName": "John",
        "LastName": "Doe",
        "Address": "123 Main St",
        "Country": "Indonesia"
      }
    ]
  },
  "type": "concurrent"
}
```

---

### 3. Dashboard API (Serial)

**Endpoint:** `GET http://localhost:8080/dashboard?type=serial&limit=10`

**Response:**

```json
{
    "success": true,
    "data": {
        "TotalCars": 1000,
        "Stats": {
            "Min": 100000,
            "Max": 500000000,
            "Avg": 25000000
        },
        "Cars": [...]
    },
    "type": "serial"
}
```

---

## Middleware - Duration Logging

Semua request akan otomatis di-log dengan informasi:

- Timestamp
- HTTP Method
- URL Path
- Status Code
- **Duration/Durasi Eksekusi**

**Contoh Console Output:**

```
[2026-01-05 14:30:25] POST /login - Status: 200 - Duration: 45.2ms
[2026-01-05 14:30:30] GET /dashboard - Status: 200 - Duration: 123.5ms
[2026-01-05 14:30:35] GET /dashboard - Status: 200 - Duration: 89.3ms
```

---

## Perbandingan Concurrent vs Serial

### Test Concurrent (dengan Goroutine & Channel)

```
GET http://localhost:8080/dashboard?type=concurrent&limit=10
Duration: ~80-120ms
```

### Test Serial (tanpa Goroutine)

```
GET http://localhost:8080/dashboard?type=serial&limit=10
Duration: ~200-300ms
```

**Concurrent lebih cepat** karena 3 query database (GetLatestCars, GetTotalCars, GetPriceStats) berjalan bersamaan menggunakan goroutine dan channel.

---

## Postman Collection

Import collection berikut ke Postman:

```json
{
  "info": {
    "name": "Goroutine & Channel API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Login",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n    \"username\": \"admin\",\n    \"password\": \"admin123\"\n}"
        },
        "url": {
          "raw": "http://localhost:8080/login",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["login"]
        }
      }
    },
    {
      "name": "Dashboard - Concurrent",
      "request": {
        "method": "GET",
        "url": {
          "raw": "http://localhost:8080/dashboard?type=concurrent&limit=10",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["dashboard"],
          "query": [
            {
              "key": "type",
              "value": "concurrent"
            },
            {
              "key": "limit",
              "value": "10"
            }
          ]
        }
      }
    },
    {
      "name": "Dashboard - Serial",
      "request": {
        "method": "GET",
        "url": {
          "raw": "http://localhost:8080/dashboard?type=serial&limit=10",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["dashboard"],
          "query": [
            {
              "key": "type",
              "value": "serial"
            },
            {
              "key": "limit",
              "value": "10"
            }
          ]
        }
      }
    }
  ]
}
```

---

## Implementasi Goroutine & Channel

### Lokasi Kode

File: `internal/usecase/car.go`

**DashboardConcurrent()** menggunakan:

- **Goroutine:** 3 function berjalan parallel
- **Channel:** Untuk komunikasi hasil dari goroutine
- **Select statement:** Untuk menunggu hasil dari channel

```go
// 3 query jalan bareng dengan goroutine
go func() {
    cars, err := s.Repo.RepositoryCar.GetLatestCars(ctx, limit)
    carsCh <- dto.ResultCars{Data: cars, Err: err}
}()
go func() {
    total, err := s.Repo.RepositoryCar.GetTotalCars(ctx)
    totalCh <- dto.ResultTotal{Data: total, Err: err}
}()
go func() {
    stats, err := s.Repo.RepositoryCar.GetPriceStats(ctx)
    statsCh <- dto.ResultStats{Data: stats, Err: err}
}()

// Menggunakan select untuk menerima hasil
for i := 0; i < 3; i++ {
    select {
    case <-ctx.Done():
        return dto.DashboardResponse{}, ctx.Err()
    case r := <-carsCh:
        // handle cars result
    case r := <-totalCh:
        // handle total result
    case r := <-statsCh:
        // handle stats result
    }
}
```

---

## Testing Checklist

- [ ] Test Login dengan credentials yang benar
- [ ] Test Login dengan credentials yang salah
- [ ] Test Dashboard dengan type=concurrent
- [ ] Test Dashboard dengan type=serial
- [ ] Compare durasi eksekusi antara concurrent vs serial
- [ ] Lihat log di console untuk durasi eksekusi
- [ ] Test dengan limit yang berbeda (5, 10, 20, 50)

---

## Expected Results

1. **Login berfungsi** - dapat login dengan username & password
2. **Dashboard API bisa di-test di Postman** - response JSON lengkap
3. **Middleware logging durasi** - setiap request di-log dengan durasi eksekusinya
4. **Goroutine & Channel bekerja** - Dashboard concurrent lebih cepat dari serial
