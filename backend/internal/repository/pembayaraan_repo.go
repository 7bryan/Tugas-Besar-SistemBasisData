package repository

import (
	"database/sql"
	"strings"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type PembayaranRepository struct {
	db *sql.DB
}

func NewPembayaranRepository(db *sql.DB) *PembayaranRepository {
	return &PembayaranRepository{db: db}
}

func (r *PembayaranRepository) GetAll(metode, tglBayar string, page, limit int) ([]models.Pembayaran, int64, error) {
	var conditions []string
	var args []interface{}

	if metode != "" {
		conditions = append(conditions, "metode = ?")
		args = append(args, metode)
	}
	if tglBayar != "" {
		conditions = append(conditions, "tgl_bayar = ?")
		args = append(args, tglBayar)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM pembayaran"+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT id_pembayaran, id_rental, DATE_FORMAT(tgl_bayar, '%Y-%m-%d'), metode, jumlah
		FROM pembayaran` + whereClause + ` ORDER BY id_pembayaran DESC LIMIT ? OFFSET ?`
	queryArgs := append(args, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Pembayaran, 0)
	for rows.Next() {
		var pb models.Pembayaran
		if err := rows.Scan(&pb.IDPembayaran, &pb.IDRental, &pb.TglBayar, &pb.Metode, &pb.Jumlah); err != nil {
			return nil, 0, err
		}
		list = append(list, pb)
	}
	return list, total, rows.Err()
}

func (r *PembayaranRepository) GetByRentalID(idRental int) ([]models.Pembayaran, error) {
	rows, err := r.db.Query(`
		SELECT id_pembayaran, id_rental, DATE_FORMAT(tgl_bayar, '%Y-%m-%d'), metode, jumlah
		FROM pembayaran
		WHERE id_rental = ?
		ORDER BY id_pembayaran ASC`, idRental)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Pembayaran, 0)
	for rows.Next() {
		var pb models.Pembayaran
		if err := rows.Scan(&pb.IDPembayaran, &pb.IDRental, &pb.TglBayar, &pb.Metode, &pb.Jumlah); err != nil {
			return nil, err
		}
		list = append(list, pb)
	}
	return list, rows.Err()
}

func (r *PembayaranRepository) GetByID(id int) (*models.Pembayaran, error) {
	var pb models.Pembayaran
	err := r.db.QueryRow(`
		SELECT id_pembayaran, id_rental, DATE_FORMAT(tgl_bayar, '%Y-%m-%d'), metode, jumlah
		FROM pembayaran
		WHERE id_pembayaran = ?`, id).Scan(
		&pb.IDPembayaran, &pb.IDRental, &pb.TglBayar, &pb.Metode, &pb.Jumlah,
	)
	if err != nil {
		return nil, err
	}
	return &pb, nil
}

func (r *PembayaranRepository) Create(req models.CreatePembayaranRequest) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO pembayaran (id_rental, tgl_bayar, metode, jumlah) VALUES (?, ?, ?, ?)`,
		req.IDRental, req.TglBayar, req.Metode, req.Jumlah,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *PembayaranRepository) Update(id int, req models.UpdatePembayaranRequest) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE pembayaran SET tgl_bayar = ?, metode = ?, jumlah = ? WHERE id_pembayaran = ?`,
		req.TglBayar, req.Metode, req.Jumlah, id,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *PembayaranRepository) Delete(id int) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM pembayaran WHERE id_pembayaran = ?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
