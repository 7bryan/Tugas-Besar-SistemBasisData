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

type KendaraanHandler struct {
	service *service.KendaraanService
}

func NewKendaraanHandler(service *service.KendaraanService) *KendaraanHandler {
	return &KendaraanHandler{service: service}
}

func (h *KendaraanHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	merk := c.Query("merk")
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetAll(status, merk, search, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch kendaraan", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Kendaraan retrieved", data, meta)
}

func (h *KendaraanHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid kendaraan ID", nil)
		return
	}

	data, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Kendaraan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch kendaraan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Kendaraan retrieved", data)
}

func (h *KendaraanHandler) GetTersedia(c *gin.Context) {
	tglSewa := c.Query("tgl_sewa")
	tglKembali := c.Query("tgl_kembali")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, meta, err := h.service.GetTersedia(tglSewa, tglKembali, page, limit)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to fetch available kendaraan", err.Error())
		return
	}
	response.SuccessPaginated(c, http.StatusOK, "Available kendaraan retrieved", data, meta)
}

func (h *KendaraanHandler) Create(c *gin.Context) {
	var req models.CreateKendaraanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create kendaraan", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Kendaraan created", data)
}

func (h *KendaraanHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid kendaraan ID", nil)
		return
	}

	var req models.UpdateKendaraanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Kendaraan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update kendaraan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Kendaraan updated", data)
}

func (h *KendaraanHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid kendaraan ID", nil)
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "Kendaraan not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete kendaraan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Kendaraan deleted", nil)
}
