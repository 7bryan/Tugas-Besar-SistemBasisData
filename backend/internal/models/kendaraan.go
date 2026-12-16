package models

type Kendaraan struct {
	IDKendaraan  int     `json:"id_kendaraan"`
	PlatNomor    string  `json:"plat_nomor"`
	Merk         string  `json:"merk"`
	Model        string  `json:"model"`
	HargaPerHari float64 `json:"harga_per_hari"`
	Status       string  `json:"status"` // "Tersedia" or "Disewa"
}

type CreateKendaraanRequest struct {
	PlatNomor    string  `json:"plat_nomor" binding:"required,max=12"`
	Merk         string  `json:"merk" binding:"required,max=30"`
	Model        string  `json:"model" binding:"required,max=40"`
	HargaPerHari float64 `json:"harga_per_hari" binding:"required,gt=0"`
	Status       string  `json:"status" binding:"omitempty,oneof=Tersedia Disewa"`
}

type UpdateKendaraanRequest struct {
	PlatNomor    string  `json:"plat_nomor" binding:"required,max=12"`
	Merk         string  `json:"merk" binding:"required,max=30"`
	Model        string  `json:"model" binding:"required,max=40"`
	HargaPerHari float64 `json:"harga_per_hari" binding:"required,gt=0"`
	Status       string  `json:"status" binding:"required,oneof=Tersedia Disewa"`
}
