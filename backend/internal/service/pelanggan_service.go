package service

import (
	"database/sql"
	"errors"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
)

type PelangganService struct {
	repo *repository.PelangganRepository
}

func NewPelangganService(repo *repository.PelangganRepository) *PelangganService {
	return &PelangganService{repo: repo}
}

func (s *PelangganService) GetAll(search string, page, limit int) ([]models.Pelanggan, response.Pagination, error) {
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetAll(search, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *PelangganService) GetByID(id int) (*models.Pelanggan, error) {
	data, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}

func (s *PelangganService) GetRentals(idPelanggan, page, limit int) ([]models.Rental, response.Pagination, error) {
	if _, err := s.GetByID(idPelanggan); err != nil {
		return nil, response.Pagination{}, err
	}
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetRentalsByPelangganID(idPelanggan, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *PelangganService) Create(req models.CreatePelangganRequest) (*models.Pelanggan, error) {
	id, err := s.repo.Create(req)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(int(id))
}

func (s *PelangganService) Update(id int, req models.UpdatePelangganRequest) (*models.Pelanggan, error) {
	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	if _, err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *PelangganService) Delete(id int) error {
	affected, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
