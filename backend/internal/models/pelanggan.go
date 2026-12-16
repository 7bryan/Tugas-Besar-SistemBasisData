package models

type Pelanggan struct {
	IDPelanggan int     `json:"id_pelanggan"`
	Nama        string  `json:"nama"`
	NIK         string  `json:"nik"`
	NoHP        string  `json:"no_hp"`
	Alamat      *string `json:"alamat"`
}

type CreatePelangganRequest struct {
	Nama   string  `json:"nama" binding:"required,max=100"`
	NIK    string  `json:"nik" binding:"required,len=16"`
	NoHP   string  `json:"no_hp" binding:"required,max=20"`
	Alamat *string `json:"alamat" binding:"omitempty,max=255"`
}

type UpdatePelangganRequest struct {
	Nama   string  `json:"nama" binding:"required,max=100"`
	NIK    string  `json:"nik" binding:"required,len=16"`
	NoHP   string  `json:"no_hp" binding:"required,max=20"`
	Alamat *string `json:"alamat" binding:"omitempty,max=255"`
}
