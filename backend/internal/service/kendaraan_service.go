package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
)

type KendaraanService struct {
	repo *repository.KendaraanRepository
}

func NewKendaraanService(repo *repository.KendaraanRepository) *KendaraanService {
	return &KendaraanService{repo: repo}
}

func (s *KendaraanService) GetAll(status, merk, search string, page, limit int) ([]models.Kendaraan, response.Pagination, error) {
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetAll(status, merk, search, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *KendaraanService) GetByID(id int) (*models.Kendaraan, error) {
	data, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}

func (s *KendaraanService) GetTersedia(tglSewa, tglKembali string, page, limit int) ([]models.Kendaraan, response.Pagination, error) {
	if tglSewa == "" || tglKembali == "" {
		return nil, response.Pagination{}, errors.New("tgl_sewa and tgl_kembali are required (YYYY-MM-DD)")
	}
	start, err := time.Parse("2006-01-02", tglSewa)
	if err != nil {
		return nil, response.Pagination{}, errors.New("invalid tgl_sewa format, expected YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", tglKembali)
	if err != nil {
		return nil, response.Pagination{}, errors.New("invalid tgl_kembali format, expected YYYY-MM-DD")
	}
	if end.Before(start) {
		return nil, response.Pagination{}, errors.New("tgl_kembali must be on or after tgl_sewa")
	}

	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetTersedia(tglSewa, tglKembali, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *KendaraanService) Create(req models.CreateKendaraanRequest) (*models.Kendaraan, error) {
	id, err := s.repo.Create(req)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(int(id))
}

func (s *KendaraanService) Update(id int, req models.UpdateKendaraanRequest) (*models.Kendaraan, error) {
	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	if _, err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *KendaraanService) Delete(id int) error {
	affected, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
