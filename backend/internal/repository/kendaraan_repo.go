package repository

import (
	"database/sql"
	"strings"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
)

type KendaraanRepository struct {
	db *sql.DB
}

func NewKendaraanRepository(db *sql.DB) *KendaraanRepository {
	return &KendaraanRepository{db: db}
}

func (r *KendaraanRepository) GetAll(status, merk, search string, page, limit int) ([]models.Kendaraan, int64, error) {
	var conditions []string
	var args []interface{}

	if status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, status)
	}
	if merk != "" {
		conditions = append(conditions, "merk LIKE ?")
		args = append(args, "%"+merk+"%")
	}
	if search != "" {
		conditions = append(conditions, "(plat_nomor LIKE ? OR merk LIKE ? OR model LIKE ?)")
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM kendaraan"+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `SELECT id_kendaraan, plat_nomor, merk, model, harga_per_hari, status FROM kendaraan` +
		whereClause + ` ORDER BY id_kendaraan DESC LIMIT ? OFFSET ?`
	queryArgs := append(args, limit, offset)

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Kendaraan, 0)
	for rows.Next() {
		var k models.Kendaraan
		if err := rows.Scan(&k.IDKendaraan, &k.PlatNomor, &k.Merk, &k.Model, &k.HargaPerHari, &k.Status); err != nil {
			return nil, 0, err
		}
		list = append(list, k)
	}
	return list, total, rows.Err()
}

func (r *KendaraanRepository) GetByID(id int) (*models.Kendaraan, error) {
	var k models.Kendaraan
	err := r.db.QueryRow(
		`SELECT id_kendaraan, plat_nomor, merk, model, harga_per_hari, status FROM kendaraan WHERE id_kendaraan = ?`, id,
	).Scan(&k.IDKendaraan, &k.PlatNomor, &k.Merk, &k.Model, &k.HargaPerHari, &k.Status)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

// GetTersedia finds vehicles with status = 'Tersedia' that have NO overlapping active ('Berjalan') rentals in [tglSewa, tglKembali]
func (r *KendaraanRepository) GetTersedia(tglSewa, tglKembali string, page, limit int) ([]models.Kendaraan, int64, error) {
	baseWhere := `
		WHERE k.status = 'Tersedia'
		  AND NOT EXISTS (
		      SELECT 1 FROM rental r
		      WHERE r.id_kendaraan = k.id_kendaraan
		        AND r.status = 'Berjalan'
		        AND r.tgl_sewa <= ?
		        AND r.tgl_kembali >= ?
		  )`

	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM kendaraan k `+baseWhere, tglKembali, tglSewa).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT k.id_kendaraan, k.plat_nomor, k.merk, k.model, k.harga_per_hari, k.status
		FROM kendaraan k ` + baseWhere + `
		ORDER BY k.id_kendaraan ASC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, tglKembali, tglSewa, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]models.Kendaraan, 0)
	for rows.Next() {
		var k models.Kendaraan
		if err := rows.Scan(&k.IDKendaraan, &k.PlatNomor, &k.Merk, &k.Model, &k.HargaPerHari, &k.Status); err != nil {
			return nil, 0, err
		}
		list = append(list, k)
	}
	return list, total, rows.Err()
}

func (r *KendaraanRepository) Create(req models.CreateKendaraanRequest) (int64, error) {
	status := req.Status
	if status == "" {
		status = "Tersedia"
	}
	res, err := r.db.Exec(
		`INSERT INTO kendaraan (plat_nomor, merk, model, harga_per_hari, status) VALUES (?, ?, ?, ?, ?)`,
		req.PlatNomor, req.Merk, req.Model, req.HargaPerHari, status,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *KendaraanRepository) Update(id int, req models.UpdateKendaraanRequest) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE kendaraan SET plat_nomor = ?, merk = ?, model = ?, harga_per_hari = ?, status = ? WHERE id_kendaraan = ?`,
		req.PlatNomor, req.Merk, req.Model, req.HargaPerHari, req.Status, id,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *KendaraanRepository) Delete(id int) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM kendaraan WHERE id_kendaraan = ?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
