package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
)

type RentalService struct {
	repo          *repository.RentalRepository
	kendaraanRepo *repository.KendaraanRepository
}

func NewRentalService(repo *repository.RentalRepository, kendaraanRepo *repository.KendaraanRepository) *RentalService {
	return &RentalService{repo: repo, kendaraanRepo: kendaraanRepo}
}

func (s *RentalService) GetAll(status, tglSewa string, idPelanggan, page, limit int) ([]models.Rental, response.Pagination, error) {
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetAll(status, tglSewa, idPelanggan, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *RentalService) GetDetailByID(id int) (*models.RentalDetail, error) {
	detail, err := s.repo.GetDetailByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return detail, err
}

func (s *RentalService) Create(req models.CreateRentalRequest) (*models.RentalDetail, error) {
	start, err := time.Parse("2006-01-02", req.TglSewa)
	if err != nil {
		return nil, errors.New("invalid tgl_sewa format, expected YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", req.TglKembali)
	if err != nil {
		return nil, errors.New("invalid tgl_kembali format, expected YYYY-MM-DD")
	}
	if end.Before(start) {
		return nil, errors.New("tgl_kembali must be on or after tgl_sewa")
	}

	kendaraan, err := s.kendaraanRepo.GetByID(req.IDKendaraan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kendaraan not found")
		}
		return nil, err
	}
	if kendaraan.Status != "Tersedia" {
		return nil, errors.New("kendaraan is currently not available (Disewa)")
	}

	totalBiaya := req.TotalBiaya
	if totalBiaya == 0 {
		days := int(end.Sub(start).Hours()/24) + 1
		if days < 1 {
			days = 1
		}
		totalBiaya = float64(days) * kendaraan.HargaPerHari
	}

	id, err := s.repo.CreateWithVehicleStatus(req, totalBiaya)
	if err != nil {
		return nil, err
	}
	return s.repo.GetDetailByID(int(id))
}

func (s *RentalService) Update(id int, req models.UpdateRentalRequest) (*models.RentalDetail, error) {
	if _, err := s.GetDetailByID(id); err != nil {
		return nil, err
	}
	if _, err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetDetailByID(id)
}

func (s *RentalService) UpdateStatus(id int, rawStatus string) (*models.RentalDetail, error) {
	normalized := strings.ToLower(strings.TrimSpace(rawStatus))
	var dbStatus string
	switch normalized {
	case "selesai":
		dbStatus = "Selesai"
	case "batal":
		dbStatus = "Batal"
	default:
		return nil, errors.New("status must be 'selesai' or 'batal'")
	}

	affected, err := s.repo.UpdateStatus(id, dbStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return s.repo.GetDetailByID(id)
}

func (s *RentalService) Delete(id int) error {
	affected, err := s.repo.Delete(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
