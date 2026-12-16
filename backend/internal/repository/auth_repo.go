package repository

import (
	"database/sql"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindKaryawanByLogin(nama string, idKaryawan int) (*models.Karyawan, error) {
	var k models.Karyawan
	query := `SELECT id_karyawan, nama, jabatan FROM karyawan WHERE nama = ? AND id_karyawan = ? LIMIT 1`
	err := r.db.QueryRow(query, nama, idKaryawan).Scan(&k.IDKaryawan, &k.Nama, &k.Jabatan)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *AuthRepository) FindPelangganByLogin(identifier, nik string) (*models.Pelanggan, error) {
	var p models.Pelanggan
	query := `
		SELECT id_pelanggan, nama, nik, no_hp, alamat
		FROM pelanggan
		WHERE (nama = ? OR no_hp = ?) AND nik = ?
		LIMIT 1`
	err := r.db.QueryRow(query, identifier, identifier, nik).Scan(
		&p.IDPelanggan, &p.Nama, &p.NIK, &p.NoHP, &p.Alamat,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
