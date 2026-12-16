package service

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	repo      *repository.AuthRepository
	jwtSecret string
}

func NewAuthService(repo *repository.AuthRepository, jwtSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret}
}

func (s *AuthService) Login(req models.LoginRequest) (*models.LoginResponse, error) {
	var userID int
	var nama string
	var userData interface{}

	switch req.Role {
	case "pegawai":
		idKaryawan, err := strconv.Atoi(req.Credential)
		if err != nil {
			return nil, errors.New("invalid credentials")
		}
		karyawan, err := s.repo.FindKaryawanByLogin(req.Identifier, idKaryawan)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errors.New("invalid credentials")
			}
			return nil, err
		}
		userID = karyawan.IDKaryawan
		nama = karyawan.Nama
		userData = karyawan

	case "pelanggan":
		pelanggan, err := s.repo.FindPelangganByLogin(req.Identifier, req.Credential)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errors.New("invalid credentials")
			}
			return nil, err
		}
		userID = pelanggan.IDPelanggan
		nama = pelanggan.Nama
		userData = pelanggan

	default:
		return nil, errors.New("invalid role")
	}

	claims := models.JWTClaims{
		UserID: userID,
		Role:   req.Role,
		Nama:   nama,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{
		Token: signedToken,
		Role:  req.Role,
		User:  userData,
	}, nil
}
