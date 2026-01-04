package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/project-app-inventory-restapi-golang/dto"
	"github.com/project-app-inventory-restapi-golang/model"
	"github.com/project-app-inventory-restapi-golang/service"
	"github.com/project-app-inventory-restapi-golang/utils"
	"go.uber.org/zap"
)

type StockHandler struct {
	Service service.Service
	Logger  *zap.Logger
	Config  utils.Configuration
}

func NewStockHandler(service service.Service, log *zap.Logger, config utils.Configuration) StockHandler {
	return StockHandler{
		Service: service,
		Logger:  log,
		Config:  config,
	}
}

func (h *StockHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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
	var movementType string
	movementType = r.URL.Query().Get("type")

	// Format query param
	var query dto.StockQuery
	query.Page = page
	query.Limit = limit
	query.All = all
	query.Type = movementType

	// Execute get stock movements
	result, pagination, err := h.Service.StockService.GetAll(query)
	if err != nil {
		h.Logger.Error("Error handling get stock movement: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get stock movement failed", err.Error())
		return
	}

	utils.ResponseWithPagination(w, http.StatusOK, "get stock movement success", result, pagination)
}

func (h *StockHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Retrieve id
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Error("Error convert string to int: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Execute get stock movements
	result, err := h.Service.StockService.GetByID(id)
	if err != nil && err.Error() == utils.ErrNotFound("stock movement").Error() {
		h.Logger.Error("Error stock movement not found: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusNotFound, "stock movement not found", err.Error())
		return
	}
	if err != nil {
		h.Logger.Error("Error handling get stock movement by id: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "get stock movement failed", err.Error())
		return
	}
	utils.ResponseSuccess(w, http.StatusOK, "get stock movement success", result)
}

func (h *StockHandler) Restock(w http.ResponseWriter, r *http.Request) {
	var req dto.StockRequest

	// Retrieve user id for recorded_by
	user := r.Context().Value("user").(model.User)
	req.RecordedBy = user.ID

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to stock query: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create restock
	err = h.Service.StockService.Restock(req)
	if err != nil {
		h.Logger.Error("Error handling restock: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "restock failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "restock success", nil)
}

func (h *StockHandler) Adjustment(w http.ResponseWriter, r *http.Request) {
	var req dto.StockRequest

	// Retrieve user id for recorded_by
	user := r.Context().Value("user").(model.User)
	req.RecordedBy = user.ID

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to stock query: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create adjustment
	err = h.Service.StockService.Adjustment(req)
	if err != nil {
		h.Logger.Error("Error handling adjustment: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "adjustment failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "adjustment success", nil)
}

func (h *StockHandler) Return(w http.ResponseWriter, r *http.Request) {
	var req dto.StockRequest

	// Retrieve user id for recorded_by
	user := r.Context().Value("user").(model.User)
	req.RecordedBy = user.ID

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Error("Error decode request body to stock query: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "error data", err.Error())
		return
	}

	// Validation
	messages, err := utils.ValidateErrors(req)
	if err != nil {
		utils.ResponseFailed(w, http.StatusBadRequest, err.Error(), messages)
		return
	}

	// Execute create return
	err = h.Service.StockService.Return(req)
	if err != nil {
		h.Logger.Error("Error handling return: ", zap.Error(err))
		utils.ResponseFailed(w, http.StatusBadRequest, "return failed", err.Error())
		return
	}

	utils.ResponseSuccess(w, http.StatusCreated, "return success", nil)
}