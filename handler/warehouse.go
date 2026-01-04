package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type WarehouseHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewWarehouseHandler(service service.Service, log *zap.Logger, config utils.Configuration) WarehouseHandler {
	return WarehouseHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *WarehouseHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Retrieve query
	var page int = 1
	var err error
	var limit int
	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil {
			h.Logger.Error("Error convert string to int: ", zap.Error(err))
			utils.ResponseFailed(w, http.StatusBadRequest, "invalid query param", err.Error())
			return
		}
	}
	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			h.Logger.Error("Error convert string to int: ", zap.Error(err))
			utils.ResponseFailed(w, http.StatusBadRequest, "invalid query param", err.Error())
			return
		}
	} else {
		limit = h.Config.Limit
	}
	var all bool
	allStr := r.URL.Query().Get("all")
	if allStr != "" {
		all = utils.StrToBool(allStr)
	}

	// Execute get warehouses
	result, pagination, err := h.Service.WarehouseService.GetAll(page, limit, all)
	if err != nil {
		h.Logger.Error("Error handling get warehouses: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get warehouses failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get warehouses success", result, pagination)
}

func (h *WarehouseHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get warehouses
	result, err := h.Service.WarehouseService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("warehouse").Error() {
		h.Logger.Error("Error warehouse not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "warehouse not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get warehouse by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get warehouse failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get warehouse success", result)
}

func (h *WarehouseHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.WarehouseRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto warehouse request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create warehouse
	result, err := h.Service.WarehouseService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create warehouse: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create warehouse failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "create warehouse success", result)
}

func (h *WarehouseHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	var req dto.WarehouseRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to dto warehouse request: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute update warehouse
	err = h.Service.WarehouseService.Update(id, req)
	if err != nil && err.Error() == utils.ErrNotFound("warehouse").Error() {
		h.Logger.Error("Error warehouse not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "warehouse not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling update warehouse: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "update warehouse failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "update warehouse success", nil)
}

func (h *WarehouseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute delete warehouse
	err = h.Service.WarehouseService.Delete(id)
	if err != nil && err.Error() == utils.ErrNotFound("warehouse").Error() {
		h.Logger.Error("Error warehouse not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "warehouse not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling delete warehouse: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "delete warehouse failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusOK, "delete warehouse success", nil)
}