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

type KaryawanHandler struct {
	service *service.KaryawanService
}

func NewKaryawanHandler(service *service.KaryawanService) *KaryawanHandler {
	return &KaryawanHandler{service: service}
}

func (h *KaryawanHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetAll(page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch karyawan", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Karyawan retrieved", data, meta)
}

func (h *KaryawanHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid karyawan ID", nil)
		return
	}

	data, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Karyawan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch karyawan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Karyawan retrieved", data)
}

func (h *KaryawanHandler) Create(c *gin.Context) {
	var req models.CreateKaryawanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create karyawan", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Karyawan created", data)
}

func (h *KaryawanHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid karyawan ID", nil)
		return
	}

	var req models.UpdateKaryawanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Karyawan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update karyawan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Karyawan updated", data)
}

func (h *KaryawanHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid karyawan ID", nil)
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Karyawan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete karyawan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Karyawan deleted", nil)
}
