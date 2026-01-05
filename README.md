# be-golang-implem-goroutine-channel

Project implementasi Goroutine dan Channel di Golang dengan REST API yang bisa di-test di Postman.

## 📋 Fitur

✅ **Implementasi Goroutine & Channel**

- Dashboard Concurrent menggunakan goroutine untuk 3 query parallel
- Channel untuk komunikasi antar goroutine
- Context dengan timeout untuk handling error

✅ **REST API Complete**

- `POST /login` - Authentication endpoint
- `GET /dashboard` - Dashboard dengan data cars (concurrent/serial)

✅ **Middleware Logging**

- Log setiap request dengan durasi eksekusi
- Format: `[timestamp] METHOD PATH - Status: CODE - Duration: TIME`

✅ **Testing di Postman**

- Semua endpoint bisa di-test
- Response dalam format JSON
- Query parameters support

## 🚀 Quick Start

### 1. Setup Database

Jalankan SQL untuk membuat tabel users:

```bash
psql -U postgres -d your_database -f migrations/create_users_table.sql
```

### 2. Konfigurasi Environment

Edit file `.env` sesuai dengan konfigurasi database Anda.

### 3. Run Application

```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

## 📡 API Endpoints

### Login

```http
POST http://localhost:8080/login
Content-Type: application/json

{
    "username": "admin",
    "password": "admin123"
}
```

### Dashboard (Concurrent)

```http
GET http://localhost:8080/dashboard?type=concurrent&limit=10
```

### Dashboard (Serial)

```http
GET http://localhost:8080/dashboard?type=serial&limit=10
```

## 📖 Documentation

Lihat [API_TESTING.md](API_TESTING.md) untuk dokumentasi lengkap dan Postman collection.

## 🔧 Tech Stack

- **Go 1.25.3**
- **Chi Router** - HTTP router
- **PostgreSQL** - Database
- **pgx/v5** - PostgreSQL driver

## 📂 Project Structure

```
.
├── cmd/
│   └── server.go           # HTTP server
├── internal/
│   ├── adaptor/            # HTTP handlers
│   │   ├── adaptor.go      # Car handlers
│   │   └── auth.go         # Auth handlers
│   ├── data/
│   │   ├── entity/         # Data models
│   │   │   ├── car.go
│   │   │   └── user.go
│   │   └── repository/     # Database layer
│   │       ├── car.go
│   │       ├── user.go
│   │       └── repository.go
│   ├── dto/                # Data Transfer Objects
│   │   ├── auth.go
│   │   └── response.go
│   ├── middleware/         # HTTP middlewares
│   │   └── logger.go       # Duration logging
│   ├── usecase/            # Business logic
│   │   ├── auth.go
│   │   └── car.go          # Goroutine & Channel here!
│   └── wire/               # Dependency injection
│       └── wire.go
├── pkg/
│   ├── database/           # Database config
│   └── utils/              # Utilities
├── migrations/             # SQL migrations
│   └── create_users_table.sql
├── main.go
├── API_TESTING.md          # Testing guide
└── README.md
```

## 💡 Implementasi Goroutine & Channel

### Concurrent Execution

File: [internal/usecase/car.go](internal/usecase/car.go)

```go
// 3 goroutine jalan bersamaan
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

// Terima hasil lewat channel menggunakan select
for i := 0; i < 3; i++ {
    select {
    case r := <-carsCh:
        // handle result
    case r := <-totalCh:
        // handle result
    case r := <-statsCh:
        // handle result
    }
}
```

### Perbandingan Performance

| Type       | Duration   | Description                          |
| ---------- | ---------- | ------------------------------------ |
| Concurrent | ~80-120ms  | 3 query parallel dengan goroutine    |
| Serial     | ~200-300ms | 3 query sequential (tanpa goroutine) |

**Concurrent 2-3x lebih cepat!** 🚀

## 🧪 Testing

1. Import Postman collection dari [API_TESTING.md](API_TESTING.md)
2. Test endpoint Login
3. Test Dashboard dengan `type=concurrent` dan `type=serial`
4. Bandingkan durasi eksekusi di console log
5. Lihat perbedaan performance antara concurrent vs serial

## 📝 Sample Users

| Username | Password    | Email             |
| -------- | ----------- | ----------------- |
| admin    | admin123    | admin@example.com |
| user1    | password123 | user1@example.com |
| user2    | password456 | user2@example.com |

## 🎯 Learning Points

1. **Goroutine** - Lightweight threads untuk concurrent execution
2. **Channel** - Komunikasi antar goroutine yang aman
3. **Select** - Multiplexing channel operations
4. **Context** - Timeout dan cancellation handling
5. **Middleware** - Request/response logging
6. **Clean Architecture** - Separation of concerns

## 📊 Middleware Logging Output

```
[2026-01-05 14:30:25] POST /login - Status: 200 - Duration: 45.2ms
[2026-01-05 14:30:30] GET /dashboard - Status: 200 - Duration: 89.3ms
```

Setiap request akan menampilkan:

- ⏰ Timestamp
- 🔧 HTTP Method
- 🛣️ Path
- ✅ Status Code
- ⚡ **Duration (Durasi Eksekusi)**

## 📌 Notes

- Password disimpan plain text untuk keperluan demo (di production gunakan bcrypt)
- Concurrent execution menggunakan goroutine & channel untuk performance
- Middleware logger menampilkan durasi eksekusi setiap request
- Sudah siap untuk di-test di Postman

## 👨‍💻 Author

Lumoshive Academy - Session 23
