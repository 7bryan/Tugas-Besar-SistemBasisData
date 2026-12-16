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

type RentalHandler struct {
	service *service.RentalService
}

func NewRentalHandler(service *service.RentalService) *RentalHandler {
	return &RentalHandler{service: service}
}

func (h *RentalHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	tglSewa := c.Query("tgl_sewa")
	idPelanggan, _ := strconv.Atoi(c.DefaultQuery("id_pelanggan", "0"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetAll(status, tglSewa, idPelanggan, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch rental", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Rental retrieved", data, meta)
}

func (h *RentalHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid rental ID", nil)
		return
	}

	data, err := h.service.GetDetailByID(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Rental not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch rental detail", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Rental detail retrieved", data)
}

func (h *RentalHandler) Create(c *gin.Context) {
	var req models.CreateRentalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to create rental", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Rental created", data)
}

func (h *RentalHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid rental ID", nil)
		return
	}

	var req models.UpdateRentalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Rental not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update rental", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Rental updated", data)
}

func (h *RentalHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid rental ID", nil)
		return
	}

	var req models.UpdateRentalStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.UpdateStatus(id, req.Status)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Rental not found", nil)
			return
		}
		response.Error(c, http.StatusBadRequest, "Failed to update rental status", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Rental status updated", data)
}

func (h *RentalHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid rental ID", nil)
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Rental not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete rental", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Rental deleted", nil)
}
