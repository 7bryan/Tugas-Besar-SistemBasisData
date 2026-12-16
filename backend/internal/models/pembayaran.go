package models

type Pembayaran struct {
	IDPembayaran int     `json:"id_pembayaran"`
	IDRental     int     `json:"id_rental"`
	TglBayar     string  `json:"tgl_bayar"` // YYYY-MM-DD
	Metode       string  `json:"metode"`    // "Tunai", "Transfer", "Kartu Kredit", "E-Wallet"
	Jumlah       float64 `json:"jumlah"`
}

type CreatePembayaranRequest struct {
	IDRental int     `json:"id_rental" binding:"required"`
	TglBayar string  `json:"tgl_bayar" binding:"required"` // YYYY-MM-DD
	Metode   string  `json:"metode" binding:"required"`
	Jumlah   float64 `json:"jumlah" binding:"required,gt=0"`
}

type UpdatePembayaranRequest struct {
	TglBayar string  `json:"tgl_bayar" binding:"required"`
	Metode   string  `json:"metode" binding:"required"`
	Jumlah   float64 `json:"jumlah" binding:"required,gt=0"`
}
