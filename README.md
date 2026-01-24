# Diro Pilates API

REST API untuk sistem reservasi studio pilates Diro.

## Tech Stack

- **Bahasa:** Go 1.25
- **Database:** PostgreSQL
- **ORM:** GORM
- **Hot Reload:** Air

## Struktur Proyek

```
diro-pilates-api/
├── cmd/
│   └── main.go          # Entry point aplikasi
├── internal/
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Model database
│   ├── routes/          # Definisi API routes
│   └── seeders/         # Data seeder
└── pkg/
    ├── database/        # Koneksi database
    └── utils/           # Utility helpers
```

## Cara Menjalankan

### 1. Persiapan Environment

Salin file `.env.example` ke `.env` dan sesuaikan konfigurasi database:

```bash
cp .env.example .env
```

Edit file `.env`:

```
DATABASE_DSN="host=localhost user=your_username password=your_password dbname=diro_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"
```

### 2. Menjalankan Aplikasi

**Development (dengan hot reload):**

```bash
air
```

**Tanpa hot reload:**

```bash
go run cmd/main.go
```

Server akan berjalan di `http://localhost:8080`
