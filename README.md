# Tugas Besar Sistem Basis Data

[![CI](https://github.com/7bryan/snip/actions/workflows/ci.yml/badge.svg)](https://github.com/7bryan/Tugas-Besar-SistemBasisData/actions/workflows/ci.yml)

## Project Structure

```text
Tugas-Besar-SistemBasisData/
├── frontend/
│ ├── index.html
│ ├── css/
│ └── js/
├── backend/
├── cmd/
│ └── api/
│ └── main.go # Entry point: loads config, connects DB, starts Gin server
├── internal/
│ ├── config/
│ │ ├── config.go # Loads .env (DB_HOST, DB_PORT=3307, JWT_SECRET, etc.)
│ │ └── database.go # MySQL connection pool setup (database/sql or GORM)
│ ├── models/
│ │ ├── auth.go # LoginRequest, LoginResponse, JWTClaims
│ │ ├── karyawan.go # Karyawan struct & request/response DTOs
│ │ ├── kendaraan.go # Kendaraan struct & filter DTOs
│ │ ├── pelanggan.go # Pelanggan struct & pagination DTOs
│ │ ├── rental.go # Rental struct, RentalDetail (joined), StatusUpdateDTO
│ │ └── pembayaran.go # Pembayaran struct & filter DTOs
│ ├── repository/
│ │ ├── auth_repo.go # Queries karyawan/user credentials
│ │ ├── karyawan_repo.go # CRUD SQL queries for karyawan
│ │ ├── kendaraan_repo.go # CRUD, filters, & date-overlap query for /tersedia
│ │ ├── pelanggan_repo.go # CRUD, search, pagination, & /pelanggan/:id/rental
│ │ ├── rental_repo.go # CRUD, multi-table JOIN for /:id, status PATCH
│ │ └── pembayaran_repo.go # CRUD, filters, & /rental/:id/pembayaran
│ ├── service/
│ │ ├── auth_service.go # Password verification & JWT token generation
│ │ ├── karyawan_service.go # Business rules for karyawan
│ │ ├── kendaraan_service.go # Availability date validation & CRUD logic
│ │ ├── pelanggan_service.go # NIK uniqueness validation & pagination math
│ │ ├── rental_service.go # Calculates total_biaya, updates kendaraan status on rental/selesai/batal
│ │ └── pembayaran_service.go # Validates payment amount against rental total_biaya
│ ├── handler/
│ │ ├── auth_handler.go # POST /auth/login, POST /auth/logout
│ │ ├── karyawan_handler.go # /karyawan endpoints
│ │ ├── kendaraan_handler.go # /kendaraan endpoints
│ │ ├── pelanggan_handler.go # /pelanggan endpoints
│ │ ├── rental_handler.go # /rental endpoints
│ │ └── pembayaran_handler.go # /pembayaran & /rental/:id/pembayaran endpoints
│ ├── middleware/
│ │ ├── auth_middleware.go # Validates Bearer JWT token on protected routes
│ │ └── cors_middleware.go # Handles CORS headers for your frontend
│ └── router/
│ └── router.go # Registers all Gin route groups & attaches handlers/middleware
├── pkg/
│ └── response/
│ └── response.go # Standardized JSON response helpers (Success, Error, Paginated)
├── .env # Local environment variables (gitignored)
│ ├── go.mod
│ ├── go.sum
│ ├── Dockerfile # Resep build image Go untuk docker-compose
│ └── .env.example # Contoh environment variables (kunci AES, DB user/pass)
├── database/
│ ├── schema.sql # Phase 1: CREATE TABLE, PK, FK, Index
│ ├── rbac_security.sql # Phase 6: CREATE ROLE, GRANT, REVOKE, View, Audit Trigger
│ └── seed_sample.sql # dump kecil 1.000 baris untuk dikumpulkan
├── scripts/ # Otomatian script
│ ├── generate_data.py # Phase 2: Skrip Python + Faker untuk 1 juta baris
│ ├── requirements.txt # Library Python (faker, mysql-connector-python)
│ └── backup.sh # Phase 5: Skrip backup otomatis + rotasi
├── jmeter/ # Phase 4: File uji beban Apache JMeter
│ ├── stress_test.jmx # Rencana uji (.jmx)
│ └── test_data.csv # Data dinamis dari tabel besar untuk CSV Data Set Config
├── docs/ #
│ └── erd_dan_arsitektur.png # Gambar ERD & diagram arsitektur
├── .gitignore #
├── docker-compose.yml # MySQL 8.x + Backend + Frontend
└── README.md
```

## Run the Application

Make sure that there are no old container `mysql-rental` on port `3307`, then run:

```bash
docker-compose up -d --build
```

## Generate data

```bash
cd scripts
python -m venv venv
# Windows PowerShell:
.\venv\Scripts\Activate.ps1
# Linux/macOS:
# source venv/bin/activate

pip install -r requirements.txt
python seed_master_tables.py
python generate_data.py
```
