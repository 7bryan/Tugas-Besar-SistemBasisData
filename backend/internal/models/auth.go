package models

import "github.com/golang-jwt/jwt/v5"

type LoginRequest struct {
	Role       string `json:"role" binding:"required,oneof=pegawai pelanggan"`
	Identifier string `json:"identifier" binding:"required"` // nama (pegawai/pelanggan) or no_hp (pelanggan)
	Credential string `json:"credential" binding:"required"` // id_karyawan (pegawai) or nik (pelanggan)
}

type LoginResponse struct {
	Token string      `json:"token"`
	Role  string      `json:"role"`
	User  interface{} `json:"user"`
}

type JWTClaims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"` // "pegawai" or "pelanggan"
	Nama   string `json:"nama"`
	jwt.RegisteredClaims
}
