package repository

import (
	"database/sql"
	"strings"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type RentalRepository struct {
	db *sql.DB
}

func NewRentalRepository(db *sql.DB) *RentalRepository {
	return &RentalRepository{db: db}
}

func (r *RentalRepository) GetAll(status, tglSewa string, idPelanggan, page, limit int) ([]models.Rental, int64, error) {
	var conditions []string
	var args []interface{}

	if status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, status)
	}
	if tglSewa != "" {
		conditions = append(conditions, "tgl_sewa = ?")
		args = append(args, tglSewa)
	}
	if idPelanggan > 0 {
		conditions = append(conditions, "id_pelanggan = ?")
		args = append(args, idPelanggan)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM rental"+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT id_rental, id_pelanggan, id_kendaraan, id_karyawan,
		       DATE_FORMAT(tgl_sewa, '%Y-%m-%d'),
		       DATE_FORMAT(tgl_kembali, '%Y-%m-%d'),
		       total_biaya, status
		FROM rental` + whereClause + ` ORDER BY id_rental DESC LIMIT ? OFFSET ?`
	queryArgs := append(args, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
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

// GetDetailByID joins rental with pelanggan, kendaraan, karyawan, and pembayaran
func (r *RentalRepository) GetDetailByID(id int) (*models.RentalDetail, error) {
	var detail models.RentalDetail
	query := `
		SELECT
			r.id_rental, r.id_pelanggan, r.id_kendaraan, r.id_karyawan,
			DATE_FORMAT(r.tgl_sewa, '%Y-%m-%d'),
			DATE_FORMAT(r.tgl_kembali, '%Y-%m-%d'),
			r.total_biaya, r.status,
			p.id_pelanggan, p.nama, p.nik, p.no_hp, p.alamat,
			k.id_kendaraan, k.plat_nomor, k.merk, k.model, k.harga_per_hari, k.status,
			kar.id_karyawan, kar.nama, kar.jabatan
		FROM rental r
		INNER JOIN pelanggan p ON r.id_pelanggan = p.id_pelanggan
		INNER JOIN kendaraan k ON r.id_kendaraan = k.id_kendaraan
		INNER JOIN karyawan kar ON r.id_karyawan = kar.id_karyawan
		WHERE r.id_rental = ?`

	err := r.db.QueryRow(query, id).Scan(
		&detail.IDRental, &detail.IDPelanggan, &detail.IDKendaraan, &detail.IDKaryawan,
		&detail.TglSewa, &detail.TglKembali, &detail.TotalBiaya, &detail.Status,
		&detail.Pelanggan.IDPelanggan, &detail.Pelanggan.Nama, &detail.Pelanggan.NIK, &detail.Pelanggan.NoHP, &detail.Pelanggan.Alamat,
		&detail.Kendaraan.IDKendaraan, &detail.Kendaraan.PlatNomor, &detail.Kendaraan.Merk, &detail.Kendaraan.Model, &detail.Kendaraan.HargaPerHari, &detail.Kendaraan.Status,
		&detail.Karyawan.IDKaryawan, &detail.Karyawan.Nama, &detail.Karyawan.Jabatan,
	)
	if err != nil {
		return nil, err
	}

	payRows, err := r.db.Query(`
		SELECT id_pembayaran, id_rental, DATE_FORMAT(tgl_bayar, '%Y-%m-%d'), metode, jumlah
		FROM pembayaran
		WHERE id_rental = ?
		ORDER BY id_pembayaran ASC`, id)
	if err != nil {
		return nil, err
	}
	defer payRows.Close()

	detail.Pembayaran = make([]models.Pembayaran, 0)
	for payRows.Next() {
		var pb models.Pembayaran
		if err := payRows.Scan(&pb.IDPembayaran, &pb.IDRental, &pb.TglBayar, &pb.Metode, &pb.Jumlah); err != nil {
			return nil, err
		}
		detail.Pembayaran = append(detail.Pembayaran, pb)
	}

	return &detail, payRows.Err()
}

// CreateWithVehicleStatus inserts a rental and marks the vehicle as 'Disewa' in one transaction
func (r *RentalRepository) CreateWithVehicleStatus(req models.CreateRentalRequest, totalBiaya float64) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO rental (id_pelanggan, id_kendaraan, id_karyawan, tgl_sewa, tgl_kembali, total_biaya, status)
		 VALUES (?, ?, ?, ?, ?, ?, 'Berjalan')`,
		req.IDPelanggan, req.IDKendaraan, req.IDKaryawan, req.TglSewa, req.TglKembali, totalBiaya,
	)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(`UPDATE kendaraan SET status = 'Disewa' WHERE id_kendaraan = ?`, req.IDKendaraan); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *RentalRepository) Update(id int, req models.UpdateRentalRequest) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE rental
		 SET id_pelanggan = ?, id_kendaraan = ?, id_karyawan = ?, tgl_sewa = ?, tgl_kembali = ?, total_biaya = ?, status = ?
		 WHERE id_rental = ?`,
		req.IDPelanggan, req.IDKendaraan, req.IDKaryawan, req.TglSewa, req.TglKembali, req.TotalBiaya, req.Status, id,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// UpdateStatus updates rental.status ('Selesai' or 'Batal') and sets kendaraan.status back to 'Tersedia'
func (r *RentalRepository) UpdateStatus(id int, status string) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var idKendaraan int
	if err := tx.QueryRow(`SELECT id_kendaraan FROM rental WHERE id_rental = ?`, id).Scan(&idKendaraan); err != nil {
		return 0, err
	}

	res, err := tx.Exec(`UPDATE rental SET status = ? WHERE id_rental = ?`, status, id)
	if err != nil {
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	if status == "Selesai" || status == "Batal" {
		if _, err := tx.Exec(`UPDATE kendaraan SET status = 'Tersedia' WHERE id_kendaraan = ?`, idKendaraan); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}

func (r *RentalRepository) Delete(id int) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var idKendaraan int
	var status string
	if err := tx.QueryRow(`SELECT id_kendaraan, status FROM rental WHERE id_rental = ?`, id).Scan(&idKendaraan, &status); err != nil {
		return 0, err
	}

	res, err := tx.Exec(`DELETE FROM rental WHERE id_rental = ?`, id)
	if err != nil {
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	if status == "Berjalan" {
		if _, err := tx.Exec(`UPDATE kendaraan SET status = 'Tersedia' WHERE id_kendaraan = ?`, idKendaraan); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}
