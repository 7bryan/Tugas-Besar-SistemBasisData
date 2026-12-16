package models

type Rental struct {
	IDRental    int     `json:"id_rental"`
	IDPelanggan int     `json:"id_pelanggan"`
	IDKendaraan int     `json:"id_kendaraan"`
	IDKaryawan  int     `json:"id_karyawan"`
	TglSewa     string  `json:"tgl_sewa"`    // YYYY-MM-DD
	TglKembali  string  `json:"tgl_kembali"` // YYYY-MM-DD
	TotalBiaya  float64 `json:"total_biaya"`
	Status      string  `json:"status"` // "Berjalan", "Selesai", "Batal"
}

type RentalDetail struct {
	Rental
	Pelanggan  Pelanggan    `json:"pelanggan"`
	Kendaraan  Kendaraan    `json:"kendaraan"`
	Karyawan   Karyawan     `json:"karyawan"`
	Pembayaran []Pembayaran `json:"pembayaran"`
}

type CreateRentalRequest struct {
	IDPelanggan int     `json:"id_pelanggan" binding:"required"`
	IDKendaraan int     `json:"id_kendaraan" binding:"required"`
	IDKaryawan  int     `json:"id_karyawan" binding:"required"`
	TglSewa     string  `json:"tgl_sewa" binding:"required"`    // YYYY-MM-DD
	TglKembali  string  `json:"tgl_kembali" binding:"required"` // YYYY-MM-DD
	TotalBiaya  float64 `json:"total_biaya" binding:"omitempty,gte=0"`
}

type UpdateRentalRequest struct {
	IDPelanggan int     `json:"id_pelanggan" binding:"required"`
	IDKendaraan int     `json:"id_kendaraan" binding:"required"`
	IDKaryawan  int     `json:"id_karyawan" binding:"required"`
	TglSewa     string  `json:"tgl_sewa" binding:"required"`
	TglKembali  string  `json:"tgl_kembali" binding:"required"`
	TotalBiaya  float64 `json:"total_biaya" binding:"required,gte=0"`
	Status      string  `json:"status" binding:"required,oneof=Berjalan Selesai Batal"`
}

type UpdateRentalStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=Selesai Batal selesai batal"`
}
