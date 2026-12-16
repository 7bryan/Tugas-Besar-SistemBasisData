package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/models"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/service"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/pkg/response"
	"github.com/gin-gonic/gin"
)

type PembayaranHandler struct {
	service *service.PembayaranService
}

func NewPembayaranHandler(service *service.PembayaranService) *PembayaranHandler {
	return &PembayaranHandler{service: service}
}

func (h *PembayaranHandler) GetAll(c *gin.Context) {
	metode := c.Query("metode")
	tglBayar := c.Query("tgl_bayar")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetAll(metode, tglBayar, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch pembayaran", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Pembayaran retrieved", data, meta)
}

func (h *PembayaranHandler) GetByRentalID(c *gin.Context) {
	idRental, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid rental ID", nil)
		return
	}

	data, err := h.service.GetByRentalID(idRental)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Rental not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch pembayaran", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pembayaran retrieved", data)
}

func (h *PembayaranHandler) Create(c *gin.Context) {
	var req models.CreatePembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to create pembayaran", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Pembayaran created", data)
}

func (h *PembayaranHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pembayaran ID", nil)
		return
	}

	var req models.UpdatePembayaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pembayaran not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update pembayaran", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pembayaran updated", data)
}

func (h *PembayaranHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pembayaran ID", nil)
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pembayaran not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete pembayaran", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pembayaran deleted", nil)
}
