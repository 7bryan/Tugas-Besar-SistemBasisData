# Rental Kendaraan API Documentation

- **Base URL:** `http://localhost:8080`
- **Content-Type:** `application/json`
- **Authentication:** All endpoints except `/auth/*` require a JWT Bearer token in the header:
  ```http
  Authorization: Bearer <token>
  ```

---

## Standard Response Format

### Success Response
```json
{
  "success": true,
  "message": "Kendaraan retrieved",
  "data": [ ... ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total_rows": 3000,
    "total_pages": 150
  }
}
```
*(Note: `meta` is returned on all paginated `GET` list endpoints. Default `page=1`, `limit=20`, max `limit=100`.)*

### Error Response
```json
{
  "success": false,
  "message": "Error summary",
  "error": "Detailed validation or database message"
}
```

---

## 1. Authentication (`/auth`)

### `POST /auth/login`
Authenticates either a `pegawai` or `pelanggan` against existing database records and returns a 24-hour JWT token.

- **For `pegawai`:** `identifier` = `nama`, `credential` = `id_karyawan` (as a string)
- **For `pelanggan`:** `identifier` = `nama` or `no_hp`, `credential` = `nik` (16-digit string)

**Request Body (`pegawai` example):**
```json
{
  "role": "pegawai",
  "identifier": "Lili Simanjuntak",
  "credential": "1"
}
```

**Request Body (`pelanggan` example):**
```json
{
  "role": "pelanggan",
  "identifier": "Siti Aminah",
  "credential": "3578012345678901"
}
```

**Response (`200 OK`):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "role": "pegawai",
    "user": {
      "id_karyawan": 1,
      "nama": "Lili Simanjuntak",
      "jabatan": "Manajer"
    }
  }
}
```

### `POST /auth/logout`
Stateless logout endpoint (`200 OK`). The frontend should clear the stored JWT token from `localStorage` or state.

---

## 2. Pelanggan (`/pelanggan`)

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/pelanggan` | `?search=&page=1&limit=20` | List pelanggan (searches `nama`, `nik`, `no_hp`) |
| `GET` | `/pelanggan/:id` | - | Get pelanggan detail by ID |
| `GET` | `/pelanggan/:id/rental` | `?page=1&limit=20` | Get rental history for a specific pelanggan |
| `POST` | `/pelanggan` | JSON body | Create a new pelanggan |
| `PUT` | `/pelanggan/:id` | JSON body | Update an existing pelanggan |
| `DELETE` | `/pelanggan/:id` | - | Delete a pelanggan |

**POST / PUT Request Body:**
```json
{
  "nama": "Andi Wijaya",
  "nik": "3578012345678901",
  "no_hp": "081234567890",
  "alamat": "Jl. Ketintang No. 10, Surabaya"
}
```
*(Note: `nik` must be exactly 16 characters; `alamat` is optional.)*

---

## 3. Kendaraan (`/kendaraan`)

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/kendaraan` | `?status=&merk=&search=&page=1&limit=20` | List kendaraan (`status`: `Tersedia` or `Disewa`) |
| `GET` | `/kendaraan/tersedia` | `?tgl_sewa=YYYY-MM-DD&tgl_kembali=YYYY-MM-DD&page=1&limit=20` | List vehicles available within the requested date range |
| `GET` | `/kendaraan/:id` | - | Get kendaraan detail by ID |
| `POST` | `/kendaraan` | JSON body | Create a new kendaraan |
| `PUT` | `/kendaraan/:id` | JSON body | Update an existing kendaraan |
| `DELETE` | `/kendaraan/:id` | - | Delete a kendaraan |

**POST / PUT Request Body:**
```json
{
  "plat_nomor": "L 1234 AB",
  "merk": "Toyota",
  "model": "Avanza G",
  "harga_per_hari": 350000,
  "status": "Tersedia"
}
```

---

## 4. Karyawan (`/karyawan`)

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/karyawan` | `?page=1&limit=20` | List karyawan |
| `GET` | `/karyawan/:id` | - | Get karyawan detail by ID |
| `POST` | `/karyawan` | JSON body | Create a new karyawan |
| `PUT` | `/karyawan/:id` | JSON body | Update an existing karyawan |
| `DELETE` | `/karyawan/:id` | - | Delete a karyawan |

**POST / PUT Request Body:**
```json
{
  "nama": "Rina Kusuma",
  "jabatan": "Admin Rental"
}
```

---

## 5. Rental (`/rental`)

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/rental` | `?status=&tgl_sewa=&id_pelanggan=&page=1&limit=20` | List rentals (`status`: `Berjalan`, `Selesai`, `Batal`) |
| `GET` | `/rental/:id` | - | Full rental detail (joined with `pelanggan`, `kendaraan`, `karyawan`, and `pembayaran`) |
| `POST` | `/rental` | JSON body | Create a new rental (auto-calculates `total_biaya` if `0`/omitted & marks vehicle as `Disewa`) |
| `PUT` | `/rental/:id` | JSON body | Update full rental record |
| `PATCH` | `/rental/:id/status` | JSON body | Update status (`selesai` or `batal`) & automatically sets vehicle back to `Tersedia` |
| `DELETE` | `/rental/:id` | - | Delete rental (restores vehicle status to `Tersedia` if rental was `Berjalan`) |

**POST Request Body:**
```json
{
  "id_pelanggan": 1,
  "id_kendaraan": 5,
  "id_karyawan": 1,
  "tgl_sewa": "2026-12-20",
  "tgl_kembali": "2026-12-22"
}
```

**PUT Request Body:**
```json
{
  "id_pelanggan": 1,
  "id_kendaraan": 5,
  "id_karyawan": 1,
  "tgl_sewa": "2026-12-20",
  "tgl_kembali": "2026-12-23",
  "total_biaya": 1400000,
  "status": "Berjalan"
}
```

**PATCH `/rental/:id/status` Request Body:**
```json
{
  "status": "selesai"
}
```

---

## 6. Pembayaran (`/pembayaran`)

| Method | Endpoint | Query / Body | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/pembayaran` | `?metode=&tgl_bayar=&page=1&limit=20` | List payments (`metode`: `Tunai`, `Transfer`, `Kartu Kredit`, `E-Wallet`) |
| `GET` | `/rental/:id/pembayaran` | - | Get all payments associated with a specific rental |
| `POST` | `/pembayaran` | JSON body | Record a new payment |
| `PUT` | `/pembayaran/:id` | JSON body | Update an existing payment |
| `DELETE` | `/pembayaran/:id` | - | Delete a payment |

**POST Request Body:**
```json
{
  "id_rental": 1,
  "tgl_bayar": "2026-12-20",
  "metode": "Transfer",
  "jumlah": 1050000
}
```

**PUT Request Body:**
```json
{
  "tgl_bayar": "2026-12-21",
  "metode": "Tunai",
  "jumlah": 1050000
}
```