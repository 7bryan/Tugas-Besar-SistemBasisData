package repository

import (
	"database/sql"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type PelangganRepository struct {
	db *sql.DB
}

func NewPelangganRepository(db *sql.DB) *PelangganRepository {
	return &PelangganRepository{db: db}
}

func (r *PelangganRepository) GetAll(search string, page, limit int) ([]models.Pelanggan, int64, error) {
	whereClause := ""
	var args []interface{}

	if search != "" {
		whereClause = " WHERE nama LIKE ? OR nik LIKE ? OR no_hp LIKE ?"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern)
	}

	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM pelanggan"+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `SELECT id_pelanggan, nama, nik, no_hp, alamat FROM pelanggan` +
		whereClause + ` ORDER BY id_pelanggan DESC LIMIT ? OFFSET ?`
	queryArgs := append(args, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Pelanggan, 0)
	for rows.Next() {
		var p models.Pelanggan
		if err := rows.Scan(&p.IDPelanggan, &p.Nama, &p.NIK, &p.NoHP, &p.Alamat); err != nil {
			return nil, 0, err
		}
		list = append(list, p)
	}
	return list, total, rows.Err()
}

func (r *PelangganRepository) GetByID(id int) (*models.Pelanggan, error) {
	var p models.Pelanggan
	err := r.db.QueryRow(
		`SELECT id_pelanggan, nama, nik, no_hp, alamat FROM pelanggan WHERE id_pelanggan = ?`, id,
	).Scan(&p.IDPelanggan, &p.Nama, &p.NIK, &p.NoHP, &p.Alamat)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PelangganRepository) GetRentalsByPelangganID(idPelanggan, page, limit int) ([]models.Rental, int64, error) {
	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM rental WHERE id_pelanggan = ?`, idPelanggan).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT id_rental, id_pelanggan, id_kendaraan, id_karyawan,
		       DATE_FORMAT(tgl_sewa, '%Y-%m-%d'),
		       DATE_FORMAT(tgl_kembali, '%Y-%m-%d'),
		       total_biaya, status
		FROM rental
		WHERE id_pelanggan = ?
		ORDER BY id_rental DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, idPelanggan, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Rental, 0)
	for rows.Next() {
		var item models.Rental
		if err := rows.Scan(
			&item.IDRental, &item.IDPelanggan, &item.IDKendaraan, &item.IDKaryawan,
			&item.TglSewa, &item.TglKembali, &item.TotalBiaya, &item.Status,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (r *PelangganRepository) Create(req models.CreatePelangganRequest) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO pelanggan (nama, nik, no_hp, alamat) VALUES (?, ?, ?, ?)`,
		req.Nama, req.NIK, req.NoHP, req.Alamat,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *PelangganRepository) Update(id int, req models.UpdatePelangganRequest) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE pelanggan SET nama = ?, nik = ?, no_hp = ?, alamat = ? WHERE id_pelanggan = ?`,
		req.Nama, req.NIK, req.NoHP, req.Alamat, id,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *PelangganRepository) Delete(id int) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM pelanggan WHERE id_pelanggan = ?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
