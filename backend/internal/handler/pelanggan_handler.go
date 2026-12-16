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

type PelangganHandler struct {
	service *service.PelangganService
}

func NewPelangganHandler(service *service.PelangganService) *PelangganHandler {
	return &PelangganHandler{service: service}
}

func (h *PelangganHandler) GetAll(c *gin.Context) {
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch pelanggan", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Pelanggan retrieved", data, meta)
}

func (h *PelangganHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pelanggan ID", nil)
		return
	}

	data, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pelanggan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch pelanggan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pelanggan retrieved", data)
}

func (h *PelangganHandler) GetRentals(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pelanggan ID", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetRentals(id, page, limit)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pelanggan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch pelanggan rentals", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Pelanggan rentals retrieved", data, meta)
}

func (h *PelangganHandler) Create(c *gin.Context) {
	var req models.CreatePelangganRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create pelanggan", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Pelanggan created", data)
}

func (h *PelangganHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pelanggan ID", nil)
		return
	}

	var req models.UpdatePelangganRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pelanggan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update pelanggan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pelanggan updated", data)
}

func (h *PelangganHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid pelanggan ID", nil)
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Pelanggan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete pelanggan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Pelanggan deleted", nil)
}
