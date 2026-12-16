package service

import (
	"database/sql"
	"errors"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
)

type PembayaranService struct {
	repo       *repository.PembayaranRepository
	rentalRepo *repository.RentalRepository
}

func NewPembayaranService(repo *repository.PembayaranRepository, rentalRepo *repository.RentalRepository) *PembayaranService {
	return &PembayaranService{repo: repo, rentalRepo: rentalRepo}
}

func (s *PembayaranService) GetAll(metode, tglBayar string, page, limit int) ([]models.Pembayaran, response.Pagination, error) {
	page, limit = normalizePagination(page, limit)
	data, total, err := s.repo.GetAll(metode, tglBayar, page, limit)
	if err != nil {
		return nil, response.Pagination{}, err
	}
	return data, buildPagination(page, limit, total), nil
}

func (s *PembayaranService) GetByRentalID(idRental int) ([]models.Pembayaran, error) {
	if _, err := s.rentalRepo.GetDetailByID(idRental); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.repo.GetByRentalID(idRental)
}

func (s *PembayaranService) Create(req models.CreatePembayaranRequest) (*models.Pembayaran, error) {
	if _, err := s.rentalRepo.GetDetailByID(req.IDRental); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("rental not found")
		}
		return nil, err
	}
	id, err := s.repo.Create(req)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(int(id))
}

func (s *PembayaranService) Update(id int, req models.UpdatePembayaranRequest) (*models.Pembayaran, error) {
	if _, err := s.repo.GetByID(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := s.repo.Update(id, req); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *PembayaranService) Delete(id int) error {
	affected, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
