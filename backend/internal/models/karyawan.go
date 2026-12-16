package models

type Karyawan struct {
	IDKaryawan int    `json:"id_karyawan"`
	Nama       string `json:"nama"`
	Jabatan    string `json:"jabatan"`
}

type CreateKaryawanRequest struct {
	Nama    string `json:"nama" binding:"required,max=100"`
	Jabatan string `json:"jabatan" binding:"required,max=30"`
}

type UpdateKaryawanRequest struct {
	Nama    string `json:"nama" binding:"required,max=100"`
	Jabatan string `json:"jabatan" binding:"required,max=30"`
}
