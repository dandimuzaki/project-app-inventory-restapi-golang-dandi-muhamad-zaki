package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type SalesHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewSalesHandler(service service.Service, log *zap.Logger, config utils.Configuration) SalesHandler {
	return SalesHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *SalesHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Retrieve user info
	user := r.Context().Value("user").(model.User)

	// Format query param
	var query dto.GetSalesQuery
	if user.Role == "staff" {
		query.RecordedBy = user.ID
	}

	// Execute get sales
	result, pagination, err := h.Service.SalesService.GetAll(query)
	if err != nil {
		h.Logger.Error("Error handling get sales: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get sales failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get sales success", result, pagination)
}

func (h *SalesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get sales by id
	result, err := h.Service.SalesService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("sales").Error() {
		h.Logger.Error("Error sales not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "sales not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get sales by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get sales failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get sales success", result)
}

func (h *SalesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.Sales

	// Retrieve user id for recorded_by
	user := r.Context().Value("user").(model.User)
	req.RecordedBy = user.ID

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to sales model: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create sales
	salesID, err := h.Service.SalesService.Create(req)
	if err != nil {
		h.Logger.Error("Error handling create sales: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "create sales failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, fmt.Sprintf("create sales success with ID %d", *salesID), nil)
}