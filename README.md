# Rumah Kost Management System

Backend API untuk manajemen kost (kamar, penghuni, tagihan, pembayaran).

## Tech Stack
- **Go** (Gin framework)
- **GORM** (ORM)
- **PostgreSQL**
- **Viper** (config)
- **Next.js** (frontend - terpisah)

## Cara Menjalankan

1. Clone repository
2. Salin `.env.example` menjadi `.env` dan sesuaikan
3. Jalankan `go run cmd/api/main.go`

## API Endpoints

| Method | Endpoint | Deskripsi |
|--------|----------|------------|
| GET    | /rooms   | Daftar kamar |
| POST   | /rooms   | Tambah kamar |
| ...    | ...      | ... |

## Lisensi
MIT
