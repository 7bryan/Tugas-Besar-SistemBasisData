package service

import (
	"database/sql"
	"errors"
	"math"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
)

var ErrNotFound = errors.New("record not found")

type KaryawanService struct {
	repo *repository.KaryawanRepository
}

func NewKaryawanService(repo *repository.KaryawanRepository) *KaryawanService {
	return &KaryawanService{repo: repo}
}

func (s *KaryawanService) GetAll(page, limit int) ([]models.Karyawan, response.Pagination, error) {
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetAll(page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *KaryawanService) GetByID(id int) (*models.Karyawan, error) {
	data, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}

func (s *KaryawanService) Create(req models.CreateKaryawanRequest) (*models.Karyawan, error) {
	id, err := s.repo.Create(req)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(int(id))
}

func (s *KaryawanService) Update(id int, req models.UpdateKaryawanRequest) (*models.Karyawan, error) {
	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	if _, err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *KaryawanService) Delete(id int) error {
	affected, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

func buildPagination(page, limit int, total int64) response.Pagination {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return response.Pagination{
		Page:       page,
		Limit:      limit,
		TotalRows:  total,
		TotalPages: totalPages,
	}
}
