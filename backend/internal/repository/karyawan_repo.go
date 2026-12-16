package repository

import (
	"database/sql"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type KaryawanRepository struct {
	db *sql.DB
}

func NewKaryawanRepository(db *sql.DB) *KaryawanRepository {
	return &KaryawanRepository{db: db}
}

func (r *KaryawanRepository) GetAll(page, limit int) ([]models.Karyawan, int64, error) {
	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM karyawan`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	rows, err := r.db.Query(
		`SELECT id_karyawan, nama, jabatan FROM karyawan ORDER BY id_karyawan DESC LIMIT ? OFFSET ?`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Karyawan, 0)
	for rows.Next() {
		var k models.Karyawan
		if err := rows.Scan(&k.IDKaryawan, &k.Nama, &k.Jabatan); err != nil {
			return nil, 0, err
		}
		list = append(list, k)
	}
	return list, total, rows.Err()
}

func (r *KaryawanRepository) GetByID(id int) (*models.Karyawan, error) {
	var k models.Karyawan
	err := r.db.QueryRow(
		`SELECT id_karyawan, nama, jabatan FROM karyawan WHERE id_karyawan = ?`, id,
	).Scan(&k.IDKaryawan, &k.Nama, &k.Jabatan)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *KaryawanRepository) Create(req models.CreateKaryawanRequest) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO karyawan (nama, jabatan) VALUES (?, ?)`,
		req.Nama, req.Jabatan,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *KaryawanRepository) Update(id int, req models.UpdateKaryawanRequest) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE karyawan SET nama = ?, jabatan = ? WHERE id_karyawan = ?`,
		req.Nama, req.Jabatan, id,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *KaryawanRepository) Delete(id int) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM karyawan WHERE id_karyawan = ?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
